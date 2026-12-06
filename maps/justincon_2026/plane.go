package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"halflifemaps/maps/justincon_2026/layout"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The jump plane: a twin-engine transport flying a loop over the town, above the falling snow (snowTop). It is a
// func_tracktrain following an oval of path_tracks, turning with it; its propellers spin (an animated texture).
// Spawn points and weapon pickups can't ride a moving entity, so the plane's weapons are placed on its floor at
// the start of its loop (they ride along until taken; a respawned one appears there and drops into the park), and
// some players spawn in the sky under the loop (skyDrops) and float down, or steer into the passing plane.
// Below the loop gravity is low (planeGlide): jumpers float down and land unhurt.

// The cabin's inside: floor, ceiling and walls; the fuselage runs along x over the park.
const (
	plX0, plX1 = -300.0, 300.0
	plY        = 56.0 // half the inside width
	plZ0, plZ1 = 820.0, 924.0
	plDoorX0   = -120.0 // the jump doors, one each side
	plDoorX1   = -40.0
)

// The loop: an oval over the park and the road round it. The plane is built over the park's middle and moved to
// the loop's south end, where the train starts, flying east.
const (
	trackA, trackB = 800.0, 480.0 // the oval's half-lengths along x and y
	planeAlt       = 872.0        // the train's origin (the cabin's middle) flies at this height
	planeY         = -trackB      // the plane's start (and where its geometry is built): y offset from the park
	planeSpeed     = 140.0
)

func (g *gen) jumpPlane() {
	w0, d0, gl0 := len(g.w), len(g.decor), len(g.glass)
	g.planeCabin()
	g.planeOutside()
	g.planeInside()
	parts := append(append([]string{}, g.w[w0:]...), g.decor[d0:]...)
	g.w, g.decor, g.glass = g.w[:w0], g.decor[:d0], g.glass[:gl0] // the portholes stay open: no glass on a train
	parts = append(parts, g.box(-8, -8, planeAlt-8, 8, 8, planeAlt+8, "ORIGIN"))
	for i, b := range parts {
		parts[i] = turnBrush(b, planeY)
	}
	g.bent("func_tracktrain", parts, "targetname", "plane", "target", "plane_p0", "speed", planeSpeed+40,
		"startspeed", planeSpeed, "wheels", 240, "height", 0, "spawnflags", 3, "volume", 0, "bank", 0)
	g.planeTrack()
	g.boarding()
	g.planeCargo()
	g.planeGlide()
	g.skyDrops()
}

// planeTrack is the oval of path_tracks, from the south end (the plane's start) round counter-clockwise.
func (g *gen) planeTrack() {
	const n = 24
	for k := range n {
		a := -math.Pi/2 + 2*math.Pi*float64(k)/n
		kv := []any{"targetname", fmt.Sprintf("plane_p%d", k), "target", fmt.Sprintf("plane_p%d", (k+1)%n)}
		if k == boardK-1 || k == boardK+1 { // the boarding window opens and closes as the plane passes these
			kv = append(kv, "message", "board_relay")
		}
		g.point("path_track", trackA*math.Cos(a), trackB*math.Sin(a), planeAlt, kv...)
	}
}

// Boarding: a pad in the park, north of the rink, under the top of the plane's loop. Teleport destinations
// can't move, so the pad teleports to a fixed point in the sky (boardK's path_track, at cabin height) and works
// only while the plane's cabin is round it: the train opens the window when it passes the path_track before and
// closes it at the one after (the path_tracks' "message"; the cabin covers the point the whole time, about 3 s
// a lap). A trigger_relay toggles a multisource, the teleport's master, and a green light over the pad's sign.
// The plane starts at the bottom of the loop, so its first toggle each round is the one that opens the window.
const (
	boardK         = 12         // the path_track at the top of the loop: (0, trackB)
	boardX, boardY = 0.0, 330.0 // the pad's centre, between the rink (to y 192) and the park's edge
)

func (g *gen) boarding() {
	const r = 32.0
	// the pad's top: its 64 px texture laid exactly over the pad, the arrow pointing north to the sign (a top
	// face's texture runs along x and down -y)
	padTop := mapkit.T(texBoardPad).WithScale(1, 1).WithOU(-(boardX - r)).WithOV(boardY + r)
	g.decor = append(g.decor,
		g.box(boardX-r, boardY-r, 0, boardX+r, boardY+r, 2, texTelepad, mapkit.Sides{Top: padTop}),
		g.box(boardX-3, boardY+r+2, 0, boardX+3, boardY+r+8, 92, texMetal),
		g.sign(texBoardSign, boardX-44, boardY+r+2, 92, boardX+44, boardY+r+4, 132, "s"),
	)
	g.point("env_sprite", boardX, boardY+r, 142, "targetname", "board", "model", "sprites/justincon_2026_board.spr",
		"rendermode", 5, "renderamt", 255, "scale", 0.5)
	g.point("trigger_relay", boardX, boardY, 40, "targetname", "board_relay", "target", "board", "triggerstate", 2)
	g.point("multisource", boardX, boardY, 48, "targetname", "board")
	g.bent("trigger_teleport", []string{g.box(boardX-r+4, boardY-r+4, 2, boardX+r-4, boardY+r-4, 72, "AAATRIGGER")},
		"target", "board_dest", "master", "board")
	// the game stands a teleported player on the destination plus 36 (the hull's half height), so the destination sits
	// 2 above the cabin floor and the player's head clears the ceiling 104 up
	a := -math.Pi/2 + 2*math.Pi*boardK/24
	g.point("info_teleport_destination", trackA*math.Cos(a), trackB*math.Sin(a), plZ0+2, "targetname", "board_dest", "angles", "0 180 0")
	g.light(boardX, boardY, 60, [3]int{120, 255, 140}, 70)
}

// planeCargo is lots of weapons and ammo on the cabin floor at the plane's start, and its lights (lighting is
// baked where the plane starts).
func (g *gen) planeCargo() {
	y := planeY
	for i, x := range []float64{-270, -230, -190, -150, -10, 20, 50, 80, 110, 140, 170, 200, 230, 260} {
		g.weapon(x, y+float64(i%2*2-1)*16, plZ0+8)
	}
	for _, x := range []float64{-250, -170, 0, 65, 125, 185, 245} {
		g.ammo(x, y, plZ0+8)
	}
	g.light(80, y, plZ1-14, [3]int{255, 90, 70}, 120) // red jump light (by the doors, which the turn puts at x 40..120)
	g.light(150, y, plZ1-14, [3]int{220, 225, 235}, 110)
	g.light(-220, y, plZ1-14, [3]int{220, 225, 235}, 90)
	g.light(85, y-600, plZ1+10, [3]int{255, 40, 40}, 60) // wingtips
	g.light(85, y+600, plZ1+10, [3]int{40, 255, 60}, 60)
	g.light(0, y, plZ0-60, [3]int{200, 210, 230}, 160)
}

// skyDrops are spawns high over the park, inside the low gravity: you appear in the sky and float down (or steer
// into the plane as it passes).
func (g *gen) skyDrops() {
	for _, p := range [][2]float64{{-550, -300}, {550, -300}, {-550, 300}, {550, 300}, {0, -380}, {0, 380}} {
		g.point("info_player_deathmatch", p[0], p[1], 720, "angles", "0 0 0")
	}
}

// turnBrush turns a brush half a turn about the vertical axis through the origin (x and y change sign, in its
// planes and in its texture axes) and then moves it dy along y, like shiftBrush; texture offsets are corrected so
// the textures fitted for the old pose (Fit above) keep their fit. GoldSrc's func_tracktrain points
// its model WEST along the track (the engine adds 180 degrees to the train's yaw), so the plane, drawn nose to +x,
// would fly tail first; jumpPlane turns it to put the nose at -x, which the engine then sends forward.
func turnBrush(b string, dy float64) string {
	b = brushPoint.ReplaceAllStringFunc(b, func(m string) string {
		var x, y, z float64
		if _, err := fmt.Sscanf(m, "( %f %f %f )", &x, &y, &z); err != nil {
			return m
		}
		return fmt.Sprintf("( %f %f %f )", -x, -y+dy, z)
	})
	return texAxis.ReplaceAllStringFunc(b, func(m string) string {
		var x, y, z, o float64
		if _, err := fmt.Sscanf(m, "[ %f %f %f %f ]", &x, &y, &z, &o); err != nil {
			return m
		}
		return fmt.Sprintf("[ %f %f %f %s ]", -x, -y, z, strconv.FormatFloat(o+2*y*dy, 'f', -1, 64))
	})
}

var texAxis = regexp.MustCompile(`\[ -?[0-9.]+ -?[0-9.]+ -?[0-9.]+ -?[0-9.]+ \]`)

var brushPoint = regexp.MustCompile(`\( -?[0-9.]+ -?[0-9.]+ -?[0-9.]+ \)`)

// The drop: under the plane a column of low gravity (trigger_gravity sets a player's gravity until another one
// changes it; respawning resets it). At glideGravity a jumper floats down for about six seconds and lands at about
// 540 units a second, under the game's 580 for any fall damage, even with realistic damage (mp_falldamage 1).
// The column starts above anyone standing or jumping in the park. Normal-gravity layers on the ground everywhere
// and on every roof put back anyone who drifts out of it before landing.
const (
	glideGravity = 0.08
	glideZ0      = 130.0
)

func (g *gen) planeGlide() {
	// under the whole loop (the rows of houses start at y 808 with their eaves), up to just under the plane
	g.bent("trigger_gravity", []string{g.box(-1100, -780, glideZ0, 1100, 780, plZ0-20, "AAATRIGGER")}, "gravity", glideGravity)
	reset := []string{g.box(xw, ys, -600, xe, yn, 30, "AAATRIGGER")} // the ground, the tunnels, the hall
	for _, h := range layout.Houses {                                // roofs (and the upper floors' rooms)
		f := layout.Footprint(h)
		reset = append(reset, g.box(f[0]-eave, f[1]-eave, roof-2, f[2]+eave, f[3]+eave, roof+30, "AAATRIGGER"))
	}
	for _, r := range append(append([][4]float64{}, layout.Garages...), bridges()...) {
		reset = append(reset, g.box(r[0], r[1], roof-2, r[2], r[3], roof+30, "AAATRIGGER"))
	}
	for _, r := range [][4]float64{{shopX0, shopY0, shopX1, shopY1}, {rvX0, rvY0, rvX1, rvY1}, {ttX0, ttY0, ttX1, ttY1}} {
		reset = append(reset, g.box(r[0], r[1], 120, r[2], r[3], 180, "AAATRIGGER")) // the shops' roofs
	}
	g.bent("trigger_gravity", reset, "gravity", 1)
}

// planeCabin is the floor, roof and side walls with portholes and the two doors.
func (g *gen) planeCabin() {
	const t = 10.0
	g.w = append(g.w,
		g.box(plX0, -plY-t, plZ0-t, plX1, plY+t, plZ0, texPlaneFloor, mapkit.Sides{Bottom: mapkit.T(texPlaneSkin)}),
		g.box(plX0, -plY-t, plZ1, plX1, plY+t, plZ1+t, texPlaneSkin, mapkit.Sides{Bottom: mapkit.T(texPlaneWall)}),
	)
	for _, sy := range []float64{-1, 1} {
		y0, y1 := sy*plY, sy*(plY+t)
		lo, hi := min(y0, y1), max(y0, y1)
		inner := "n"
		if sy > 0 {
			inner = "s"
		}
		in := mapkit.SetSide(mapkit.Sides{}, inner, mapkit.T(texPlaneWall))
		cur := plX0
		openings := [][4]float64{{plDoorX0, plDoorX1, plZ0, plZ0 + 92}}
		for x := plX0 + 40; x < plX1-30; x += 60 { // portholes
			if x+24 > plDoorX0-10 && x < plDoorX1+10 {
				continue
			}
			openings = append(openings, [4]float64{x, x + 24, plZ0 + 50, plZ0 + 74})
		}
		for _, o := range sortedOpenings(openings) {
			if o[0] > cur {
				g.w = append(g.w, g.box(cur, lo, plZ0, o[0], hi, plZ1, texPlaneSkin, in))
			}
			if o[2] > plZ0 {
				g.w = append(g.w, g.box(o[0], lo, plZ0, o[1], hi, o[2], texPlaneSkin, in))
				g.glass = append(g.glass, g.box(o[0], lo+3, o[2], o[1], hi-3, o[3], "GLASS"))
			}
			g.w = append(g.w, g.box(o[0], lo, o[3], o[1], hi, plZ1, texPlaneSkin, in))
			cur = o[1]
		}
		g.w = append(g.w, g.box(cur, lo, plZ0, plX1, hi, plZ1, texPlaneSkin, in))
	}
	// a bulkhead closes each end (the cockpit forward, the tail aft)
	g.w = append(g.w,
		g.box(plX1, -plY-10, plZ0-10, plX1+10, plY+10, plZ1+10, texPlaneSkin, mapkit.Sides{W: mapkit.T(texPlaneWall)}),
		g.box(plX0-10, -plY-10, plZ0-10, plX0, plY+10, plZ1+10, texPlaneSkin, mapkit.Sides{E: mapkit.T(texPlaneWall)}))
}

// planeOutside is the nose and cockpit glass, the tail and fin, the wings, the engines with their propellers.
func (g *gen) planeOutside() {
	const w = plY + 10
	zc := (plZ0 + plZ1) / 2
	// nose: tapers forward to a rounded point, cockpit windows on top
	g.decor = append(g.decor, g.Hull([]mapkit.V3{
		{plX1 + 10, -w, plZ0 - 10},
		{plX1 + 10, w, plZ0 - 10},
		{plX1 + 10, -w, plZ1 + 10},
		{plX1 + 10, w, plZ1 + 10},
		{plX1 + 130, -20, zc - 20},
		{plX1 + 130, 20, zc - 20},
		{plX1 + 130, -20, zc + 4},
		{plX1 + 130, 20, zc + 4},
	}, texPlaneSkin, ""))
	g.decor = append(g.decor, g.Hull([]mapkit.V3{
		{plX1 + 12, -46, plZ1 + 10},
		{plX1 + 12, 46, plZ1 + 10},
		{plX1 + 70, -36, zc + 30},
		{plX1 + 70, 36, zc + 30},
		{plX1 + 12, -46, plZ1 + 2},
		{plX1 + 12, 46, plZ1 + 2},
		{plX1 + 70, -36, zc + 22},
		{plX1 + 70, 36, zc + 22},
	}, texCarglass, ""))
	// tail: tapers aft and sweeps up, with a fin and tailplanes
	g.decor = append(g.decor, g.Hull([]mapkit.V3{
		{plX0 - 10, -w, plZ0 - 10},
		{plX0 - 10, w, plZ0 - 10},
		{plX0 - 10, -w, plZ1 + 10},
		{plX0 - 10, w, plZ1 + 10},
		{plX0 - 240, -14, plZ1 - 6},
		{plX0 - 240, 14, plZ1 - 6},
		{plX0 - 240, -14, plZ1 + 10},
		{plX0 - 240, 14, plZ1 + 10},
	}, texPlaneSkin, ""))
	g.decor = append(g.decor, g.Hull([]mapkit.V3{
		{plX0 - 140, -4, plZ1 + 6},
		{plX0 - 140, 4, plZ1 + 6},
		{plX0 - 240, -4, plZ1 + 6},
		{plX0 - 240, 4, plZ1 + 6},
		{plX0 - 210, -3, plZ1 + 140},
		{plX0 - 210, 3, plZ1 + 140},
		{plX0 - 250, -3, plZ1 + 140},
		{plX0 - 250, 3, plZ1 + 140},
	}, texPlaneSkin, ""))
	for _, sy := range []float64{-1, 1} {
		g.decor = append(g.decor, g.Hull([]mapkit.V3{
			{plX0 - 160, sy * 14, plZ1},
			{plX0 - 230, sy * 14, plZ1},
			{plX0 - 205, sy * 170, plZ1 + 2},
			{plX0 - 240, sy * 170, plZ1 + 2},
			{plX0 - 160, sy * 14, plZ1 + 6},
			{plX0 - 230, sy * 14, plZ1 + 6},
			{plX0 - 205, sy * 170, plZ1 + 6},
			{plX0 - 240, sy * 170, plZ1 + 6},
		}, texPlaneSkin, ""))
		// wing: high on the fuselage, swept a little, slightly tapered
		g.decor = append(g.decor, g.Hull([]mapkit.V3{
			{150, sy * w, plZ1 - 4},
			{0, sy * w, plZ1 - 4},
			{120, sy * 600, plZ1 + 6},
			{50, sy * 600, plZ1 + 6},
			{150, sy * w, plZ1 + 12},
			{0, sy * w, plZ1 + 12},
			{120, sy * 600, plZ1 + 14},
			{50, sy * 600, plZ1 + 14},
		}, texPlaneSkin, ""))
		// engine nacelle under the wing and a propeller disc in front
		ey := sy * 230
		var nac []mapkit.V3
		for k := range 8 {
			a := 2 * math.Pi * float64(k) / 8
			for _, x := range []float64{-40, 160} {
				r := 22.0
				if x < 0 {
					r = 14
				}
				nac = append(nac, mapkit.V3{x, ey + r*math.Cos(a), plZ1 - 14 + r*math.Sin(a)})
			}
		}
		g.decor = append(g.decor, g.Hull(nac, texPlaneSkin, ""))
		var disc []mapkit.V3 // the spinning propeller: a disc with an animated texture (+0PROP .. +3PROP)
		for k := range 12 {
			a := 2 * math.Pi * float64(k) / 12
			for _, x := range []float64{162, 165} {
				disc = append(disc, mapkit.V3{x, ey + 60*math.Cos(a), plZ1 - 14 + 60*math.Sin(a)})
			}
		}
		// the texture is fitted to the disc's front and back faces (one propeller per disc, not a tiled grid), where
		// the disc will be once jumpPlane moves the plane to planeY (moving a brush leaves its texture offsets)
		y0, y1, z0, z1 := ey+planeY-60, ey+planeY+60, plZ1-74, plZ1+46
		var faces []mapkit.Face
		for _, pl := range mapkit.HullPlanes(disc) {
			t := mapkit.T(texProp)
			switch {
			case pl.N[0] > 0.9:
				t = g.Fit(texProp, y0, y1, z0, z1)
			case pl.N[0] < -0.9:
				t = g.Fit(texProp, -y1, -y0, z0, z1)
			}
			faces = append(faces, mapkit.Face{N: pl.N, D: pl.D, Tex: t})
		}
		g.decor = append(g.decor, g.Brush(faces))
	}
}

// planeInside: benches along both walls, cargo straps, weapons and ammo down the middle, a JUMP sign and the red
// and green jump lights by the doors, spawns.
func (g *gen) planeInside() {
	for _, sy := range []float64{-1, 1} {
		y0, y1 := sy*(plY-22), sy*plY
		for _, run := range [][2]float64{{plX0 + 10, plDoorX0 - 12}, {plDoorX1 + 12, plX1 - 10}} {
			g.w = append(g.w, g.box(run[0], min(y0, y1), plZ0, run[1], max(y0, y1), plZ0+18, texPlaneSeat))
		}
		g.decor = append(g.decor, g.box(plX0+10, min(sy*(plY-2), y1), plZ0+60, plX1-10, max(sy*(plY-2), y1), plZ0+63, texTire)) // cargo strap
		face := "n"
		if sy > 0 {
			face = "s"
		}
		g.decor = append(g.decor, g.sign(texJumpSign, plDoorX1+4, min(sy*(plY-1), y1), plZ0+70, plDoorX1+44, max(sy*(plY-1), y1), plZ0+90, face))
		g.decor = append(g.decor, g.box(plDoorX0-14, min(sy*(plY-2), y1), plZ0+94, plDoorX0-6, max(sy*(plY-2), y1), plZ0+100, texJumpLight))
	}
}

// ---- textures

func planeSkin() *paint.Canvas {
	im := paint.Colorize(tx.Noise(64, 64, 2).Mul(0.15).Plus(0.85), col{120, 130, 120}, col{150, 160, 148}).Canvas()
	for _, x := range []float64{0, 32} {
		im.Line([]float64{x, 0, x, 63}, col{95, 104, 96}, 1)
	}
	for y := 4.0; y < 64; y += 8 {
		for _, x := range []float64{3, 29, 35, 61} {
			im.Set(int(x), int(y), col{90, 98, 90})
		}
	}
	return im
}

func planeWall() *paint.Canvas {
	im := paint.Colorize(tx.Noise(64, 64, 2).Mul(0.12).Plus(0.88), col{90, 100, 90}, col{115, 125, 112}).Canvas()
	for x := 0.0; x < 64; x += 16 {
		im.Rect(x, 0, x+2, 63, col{70, 78, 70}) // ribs
	}
	return im
}

func planeFloor() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{70, 72, 70})
	for y := 0.0; y < 64; y += 8 {
		for x := 0.0; x < 64; x += 8 {
			im.Ellipse(x+2, y+2, x+5, y+5, col{95, 98, 95}) // anti-slip studs
		}
	}
	return im
}

func jumpSign() *paint.Canvas {
	im := paint.NewCanvas(64, 32, col{230, 200, 30})
	im.RectOutline(1, 1, 62, 30, col{20, 20, 20}, 2)
	im.Text(32, 12, "JUMP!", col{20, 20, 20}, tx.Bold(14), "mm")
	im.Text(32, 25, "FLOAT DOWN", col{20, 20, 20}, tx.Bold(7), "mm")
	return im
}

// boardPad is the boarding pad's top: a green ring and an arrow up.
func boardPad() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{40, 44, 50})
	im.Ellipse(2, 2, 62, 62, col{60, 200, 100})
	im.Ellipse(8, 8, 56, 56, col{30, 60, 40})
	im.Polygon([]float64{32, 12, 48, 32, 38, 32, 38, 52, 26, 52, 26, 32, 16, 32}, col{140, 255, 170})
	return im
}

// boardSign tells players how to board.
func boardSign() *paint.Canvas {
	im := paint.NewCanvas(128, 64, col{20, 40, 30})
	im.RectOutline(2, 2, 125, 61, col{120, 255, 150}, 3)
	im.Text(64, 18, "PLANE BOARDING", col{255, 255, 255}, tx.Bold(13), "mm")
	im.Text(64, 36, "WAIT ON THE PAD", col{160, 255, 180}, tx.Bold(9), "mm")
	im.Text(64, 50, "GO WHEN THE LIGHT IS ON", col{160, 255, 180}, tx.Bold(7), "mm")
	return im
}

// propFrame is one frame of a spinning propeller as the eye sees it: a pale motion-blur disc, three blades
// smeared into soft dark wedges (darkest at their leading edge), a faint tip ring and the hub. Frame i turns the
// blades by 30 degrees (a quarter of the 120 between blades), so the loop is seamless and reads as a fast spin.
func propFrame(i int) tx.Draw {
	return func() *paint.Canvas {
		const n, c = 64, 31.5
		im := paint.NewCanvas(n, n, col{50, 54, 60})
		a0 := float64(i) * 30 * math.Pi / 180
		for y := range n {
			for x := range n {
				dx, dy := float64(x)-c, float64(y)-c
				r := math.Hypot(dx, dy)
				if r > c {
					continue
				}
				v := 112.0 - 25*r/c // the blur disc, a little darker out to the tips
				for k := range 3 {
					d := math.Mod(a0+float64(k)*2*math.Pi/3-math.Atan2(dy, dx)+4*math.Pi, 2*math.Pi) // behind the blade
					if d < 0.9 {                                                                     // the smear trails behind each blade
						v -= 75 * (1 - d/0.9) * min(1, r/8)
					}
				}
				if r > c-3 {
					v -= 25 // the tip ring
				}
				im.Set(x, y, col{v, v + 3, v + 8})
			}
		}
		im.Ellipse(c-6, c-6, c+6, c+6, col{45, 45, 50})
		im.Ellipse(c-2.5, c-2.5, c+2.5, c+2.5, col{150, 150, 158})
		return im
	}
}

// planeTextures registers the plane's textures.
func planeTextures(add func(string, tx.Draw)) {
	for i := range 4 {
		add(fmt.Sprintf("+%dPROP", i), propFrame(i))
	}
	add("ORIGIN", tx.Solid(16, 16, col{255, 128, 0}))
	add(texBoardPad, boardPad)
	add(texBoardSign, boardSign)
	add(texPlaneSkin, planeSkin)
	add(texPlaneWall, planeWall)
	add(texPlaneFloor, planeFloor)
	add(texPlaneSeat, noiseTex(32, 32, 1, 0.2, 0.8, col{70, 80, 60}, col{95, 105, 80}))
	add(texJumpSign, jumpSign)
	add(texJumpLight, tx.Solid(16, 16, col{255, 40, 30}))
}
