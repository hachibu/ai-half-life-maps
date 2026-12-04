package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The jump plane: a twin-engine transport hanging over the park, above the falling snow (snowTop). Players spawn
// in its cabin among the weapons and jump out of the open doors on either side. Deathmatch fall damage is a flat
// 10 points (mp_falldamage 0, the default), so the drop is a way in, not a death. Nothing reaches it from below.

// The cabin's inside: floor, ceiling and walls; the fuselage runs along x over the park.
const (
	plX0, plX1 = -300.0, 300.0
	plY        = 56.0 // half the inside width
	plZ0, plZ1 = 820.0, 924.0
	plDoorX0   = -120.0 // the jump doors, one each side
	plDoorX1   = -40.0
)

func (g *gen) jumpPlane() {
	g.planeCabin()
	g.planeOutside()
	g.planeInside()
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
		g.decor = append(g.decor, g.box(162, ey-60, plZ1-17, 166, ey+60, plZ1-11, texTire), g.box(162, ey-3, plZ1-74, 166, ey+3, plZ1+46, texTire))
	}
	// red and green wingtip lights, a light under the belly so the plane shows against the night sky
	g.light(85, -600, plZ1+10, [3]int{255, 40, 40}, 60)
	g.light(85, 600, plZ1+10, [3]int{40, 255, 60}, 60)
	g.light(0, 0, plZ0-60, [3]int{200, 210, 230}, 160)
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
	g.light(-80, 0, plZ1-14, [3]int{255, 90, 70}, 120) // red jump light
	g.light(150, 0, plZ1-14, [3]int{220, 225, 235}, 110)
	g.light(-220, 0, plZ1-14, [3]int{220, 225, 235}, 90)
	for i, x := range []float64{-260, -200, -10, 50, 110, 170, 230} {
		g.weapon(x, float64(i%2*2-1)*14, plZ0+2)
	}
	for _, x := range []float64{-150, 20, 140} {
		g.ammo(x, 0, plZ0+2)
	}
	for _, x := range []float64{-240, 80, 200, 260} {
		g.spawn(x, 0, plZ0)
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
	im.Text(32, 16, "JUMP!", col{20, 20, 20}, tx.Bold(16), "mm")
	return im
}

// planeTextures registers the plane's textures.
func planeTextures(add func(string, tx.Draw)) {
	add(texPlaneSkin, planeSkin)
	add(texPlaneWall, planeWall)
	add(texPlaneFloor, planeFloor)
	add(texPlaneSeat, noiseTex(32, 32, 1, 0.2, 0.8, col{70, 80, 60}, col{95, 105, 80}))
	add(texJumpSign, jumpSign)
	add(texJumpLight, tx.Solid(16, 16, col{255, 40, 30}))
}
