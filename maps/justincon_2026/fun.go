package main

import (
	"fmt"
	"math"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The fun pack: things to play with all over town. A flak gun in the park to shoot at the plane (a mounted gun
// can't ride the plane: GoldSrc can't attach one entity to another), a sled hill at the west end of the street,
// a zip line from the blue house's roof into the park, icy corners on the loop road, Christmas lights on every
// house (shoot the fuse box to kill them), TVs and light switches in every house, shop windows that set off an
// alarm when broken, a jukebox in Taco Tower, a back room behind Rewind Video, a secret arcade cabinet in the
// hall (use it three times) that sends you to a secret level, and ambient sounds round the town.

// Animated and toggling textures (+0.. frames play at 10 a second; a button or func_wall switches to the +A..
// set when used).
const (
	texLSwitch    = "LSWITCH" // +0 up (on), +A down (off)
	texJuke       = "JUKEBOX" // +0 idle, +A..+D playing (bubbling lights)
	texArcade     = "ARCADE"  // +0..+3 attract mode, +A coin in
	texFuse       = "FUSEBOX"
	texSledTop    = "SLEDSIGN"
	texRungs      = "LADDERRUNGS"
	texCurtain    = "CURTAIN"
	texLegends    = "LEGENDTAPES"
	texSecret     = "SECRETSIGN"
	texGun        = "GUNMETAL"
	texSandbag    = "OUT_SNBAG" // dirt footsteps (Half-Life's materials.txt)
	texZipSign    = "ZIPSIGN"
	texArcMarquee = "ARCMARQUEE"
)

// tvChannels are the houses' TV shows (+0..+9 frames each, +A off), one per house in turn.
var tvChannels = []string{"NEWS", "TOON", "WTHR", "GAME", "SNOW"}

func anim(i int, name string) string { return fmt.Sprintf("+%d%s", i, name) }

// fun builds the pack (after the houses, shops and hall it adds to).
func (g *gen) fun() {
	g.flakGun()
	g.sledHill()
	g.zipLine()
	g.icyCorners()
	g.fuseBox()
	g.jukebox()
	g.backRoom()
	g.arcade()
	g.secretLevel()
	g.ambience()
}

// ---------------------------------------------------------------- park: the flak gun

// flakGun is a func_tank on a sandbag emplacement at the west of the park, under the plane's loop: stand behind
// it and use it to aim (it turns all the way round and points up to 70 degrees).
func (g *gen) flakGun() {
	const px, py, pz = -800.0, 0.0, 58.0
	g.w = append(g.w, g.box(px-40, py-36, 0, px+28, py+36, 16, texSandbag),
		g.cyl(px, py, 10, 16, pz-10, texGun))
	g.bent("func_tank", []string{
		g.box(px-14, py-14, pz-10, px+14, py+14, pz+10, texGun),
		g.box(px+14, py-3, pz-3, px+72, py+3, pz+3, texGun), // the barrel, along +x
		g.box(px+72, py-5, pz-5, px+80, py+5, pz+5, texGun), // its muzzle
		g.box(px-4, py-4, pz-4, px+4, py+4, pz+4, "ORIGIN"),
	}, "targetname", "flak", "yawrate", 120, "yawrange", 180, "yawtolerance", 15, "pitchrate", 90, "pitchrange", 70,
		"pitchtolerance", 5, "barrel", 80, "barrelz", 0, "firerate", 8, "bullet", 3, "bullet_damage", 12, "spread", 1,
		"persistence", 1, "spawnflags", 32, "angles", "0 0 0")
	g.bent("func_tankcontrols", []string{g.box(px-40, py-30, 16, px-16, py+30, 90, "AAATRIGGER")}, "target", "flak")
}

// ---------------------------------------------------------------- west street: the sled hill

// sledHill is at the far west end of the street: a ladder up a snow tower, a steep icy face (too steep to stand
// on, so you slide), a slick run-out and a kicker that throws you down the street.
func (g *gen) sledHill() {
	const y0, y1 = -114.0, -26.0 // the south half of the street: the north half stays a walkway
	const tx0, tx1, top = -2980.0, -2930.0, 256.0
	const foot, kick0, kick1, kickH = -2750.0, -2560.0, -2500.0, 36.0
	sign := func(face string) mapkit.Tex { return g.FitBox(texSledTop, face, tx0, y0, tx1, y1, top-90, top-10) }
	g.w = append(g.w,
		g.box(tx0, y0, 0, tx1, y1, top, texRoofsnow, mapkit.Sides{
			W: g.FitBox(texRungs, "w", tx0, (y0+y1)/2-24, tx1, (y0+y1)/2+24, 0, top), N: sign("n"), S: sign("s"),
		}),
		g.Hull([]mapkit.V3{{tx1, y0, top}, {tx1, y1, top}, {tx1, y0, 0}, {tx1, y1, 0}, {foot, y0, 0}, {foot, y1, 0}}, texIce, ""),
		g.Hull([]mapkit.V3{{kick0, y0, 0}, {kick0, y1, 0}, {kick1, y0, 0}, {kick1, y1, 0}, {kick1, y0, kickH}, {kick1, y1, kickH}}, texIce, ""),
	)
	g.decor = append(g.decor, g.box(foot, y0, 1, kick0, y1, 2, texIce)) // the icy run-out
	g.bent("func_friction", []string{g.box(foot, y0, 0, kick1, y1, 40, "AAATRIGGER")}, "modifier", 5)
	g.bent("func_friction", []string{g.box(kick1, y0-64, 0, kick1+500, y1+64, 40, "AAATRIGGER")}, "modifier", 100) // where the kicker lands you
	g.bent("func_ladder", []string{g.box(tx0-10, (y0+y1)/2-20, 0, tx0, (y0+y1)/2+20, top+8, "AAATRIGGER")})
}

// ---------------------------------------------------------------- the zip line

// zipLine runs from a post on the blue house's roof (where the stage teleport lands) down over the road into the
// park. Jump into it and it carries you (a trigger_push along the cable, in near-zero gravity) to the post by the
// boarding pad, where you let go into the park's low gravity and float down.
func (g *gen) zipLine() {
	a, b := mapkit.V3{384, 846, 222}, mapkit.V3{220, 300, 182}
	g.decor = append(g.decor, g.box(380, 846, roof, 388, 854, a[2]+8, texMetal),
		g.sign(texZipSign, 372, 844, roof+50, 396, 846, roof+70, "s"),
		g.Beam(a, b, 1.5, texTire))
	g.w = append(g.w, g.box(b[0]-4, b[1]-4, 0, b[0]+4, b[1]+4, b[2]+8, texMetal))
	d := b.Sub(a)
	s, e := a.Add(d.Mul(0.03)), a.Add(d.Mul(0.93)) // on just past the roof edge, off just before the far post
	side := mapkit.V3{-d[1], d[0], 0}.Unit().Mul(20)
	var pts []mapkit.V3
	for _, p := range []mapkit.V3{s, e} {
		for _, sd := range []float64{-1, 1} {
			for _, dz := range []float64{-72, 8} {
				pts = append(pts, p.Add(side.Mul(sd)).Add(mapkit.V3{0, 0, dz}))
			}
		}
	}
	yaw := math.Atan2(d[1], d[0]) * 180 / math.Pi
	pitch := math.Atan2(-d[2], math.Hypot(d[0], d[1])) * 180 / math.Pi // positive pitch points down
	g.bent("trigger_push", []string{g.Hull(pts, "AAATRIGGER", "")}, "speed", 440, "angles", fmt.Sprintf("%.1f %.1f 0", pitch, yaw))
	g.bent("trigger_gravity", []string{g.Hull(pts, "AAATRIGGER", "")}, "gravity", 0.05)
}

// ---------------------------------------------------------------- the loop road: icy corners

// icyCorners: black ice on the loop road's four corners (a slick sheen, 15% friction).
func (g *gen) icyCorners() {
	var exits []string // normal-friction strips, one entity for all corners
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x0, x1 := min(sx*park[2], sx*road[2]), max(sx*park[2], sx*road[2])
			y0, y1 := min(sy*park[3], sy*road[3]), max(sy*park[3], sy*road[3])
			g.decor = append(g.decor, g.box(x0, y0, 1, x1, y1, 1.5, texIce))
			g.bent("func_friction", []string{g.box(x0, y0, 0, x1, y1, 40, "AAATRIGGER")}, "modifier", 15)
			// players leave a corner along the road, over its two edges that face the park: put normal friction there
			ix, iy := sx*park[2], sy*park[3]
			exits = append(exits,
				g.box(min(ix, ix-sx*64), y0, max(ix, ix-sx*64), y1, 0, 40, "AAATRIGGER"),
				g.box(x0, min(iy, iy-sy*64), x1, max(iy, iy-sy*64), 0, 40, "AAATRIGGER"))
		}
	}
	g.bent("func_friction", exits, "modifier", 100)
}

// ---------------------------------------------------------------- houses: lights, switches, TVs

// xmasLights hangs a string of blinking bulbs (a studio model, xlightmodel.go) under house h's front gutter, with
// a few coloured lights to throw their glow on the snow. All are named xlights: the fuse box switches them off.
func (g *gen) xmasLights(k houseKit) {
	x, y := layout.L2W(k.h, 0, -253)
	axis := "x"
	if k.h.Rot == 1 {
		axis = "y"
	}
	g.point("env_sprite", mapkit.Round(x), mapkit.Round(y), roof-16, "targetname", "xlights", "model", "models/justincon_2026/xlights_"+axis+".mdl",
		"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	for i, c := range bulbCols[:3] {
		lx, ly := layout.L2W(k.h, float64(i-1)*190, -262)
		g.point("light", mapkit.Round(lx), mapkit.Round(ly), roof-30, "_light", fmt.Sprintf("%d %d %d 70", int(c[0]), int(c[1]), int(c[2])), "targetname", "xlights")
	}
}

// fuseBox is on the lamp post north of the park: shoot it and every house's Christmas lights go out.
func (g *gen) fuseBox() {
	g.bent("func_breakable", []string{g.Sign(texFuse, 4, 712, 60, 16, 728, 86, "e", texMetal)},
		"material", 2, "health", 15, "target", "xlights")
}

// houseFun adds house h's light switch (by the front door: it toggles the house's lights, named lights_<house>)
// and makes its TV a button that switches it off and on (each house shows one of the channels).
func (g *gen) houseFun(k houseKit, tvChannel int) {
	k.s(anim(0, texLSwitch), 56, -208, 50, 62, -206, 62, "n", &g.scratch, texTrim)
	g.bent("func_button", g.takeScratch(), "target", "lights_"+k.h.Name, "spawnflags", 1+32, "wait", -1, "sounds", 0)
	k.s(anim(0, "TV_"+tvChannels[tvChannel%len(tvChannels)]), 30, -140, 36, 40, -80, 76, "w", &g.scratch, "TVBLACK")
	g.bent("func_button", g.takeScratch(), "spawnflags", 1+32, "wait", -1, "sounds", 0)
}

// takeScratch returns the brushes collected in g.scratch and empties it.
func (g *gen) takeScratch() []string {
	b := g.scratch
	g.scratch = nil
	return b
}

// lightNamed is a light the given switch can turn off and on.
func (g *gen) lightNamed(x, y, z float64, rgb [3]int, i int, name string) {
	g.point("light", mapkit.Round(x), mapkit.Round(y), mapkit.Round(z), "_light", fmt.Sprintf("%d %d %d %d", rgb[0], rgb[1], rgb[2], i), "targetname", name)
}

// ---------------------------------------------------------------- shops: alarms, jukebox, the back room

// shopPane is a shop window: breakable glass that rings the shop's alarm bell when it breaks.
type shopPane struct{ brush, shop string }

func (g *gen) shopWindow(shop, brush string) {
	g.shopGlass = append(g.shopGlass, shopPane{brush, shop})
}

// shopAlarms makes the shop windows and an alarm bell in each shop (a one-shot ring each time a pane breaks).
func (g *gen) shopAlarms() {
	for _, p := range g.shopGlass {
		g.bent("func_breakable", []string{p.brush}, "rendermode", 2, "renderamt", 80, "material", 0, "health", 20, "target", "alarm_"+p.shop)
	}
	for _, s := range []struct {
		shop string
		x, y float64
	}{{"comics", -2352, 300}, {"rewind", -1992, 300}, {"taco", -2400, -500}} {
		g.point("ambient_generic", s.x, s.y, 100, "targetname", "alarm_"+s.shop, "message", "justincon_2026/alarmbell.wav",
			"health", 10, "spawnflags", 4+16+32, "pitch", 100, "pitchstart", 100)
	}
}

// jukebox stands by Taco Tower's counter: use it to start and stop the music (its lights bubble while it plays).
func (g *gen) jukebox() {
	const x0, x1, y0, y1 = -2544.0, -2522.0, -492.0, -460.0
	g.bent("func_button", []string{g.Sign(anim(0, texJuke), x0, y0, 0, x1, y1, 64, "e", texPurple)},
		"target", "juke_music", "spawnflags", 1+32, "wait", -1, "sounds", 0)
	g.point("ambient_generic", x1, (y0+y1)/2, 40, "targetname", "juke_music", "message", "justincon_2026/jukebox.wav",
		"health", 7, "spawnflags", 4+16, "pitch", 100, "pitchstart", 100)
}

// The back room: behind a curtain in Rewind Video's back wall, a little room north of the store (it used to be east of
// it, where Old Ember Bar-B-Q's wall now stands). A door in its north wall leads out to the yard, so the store, the back
// room and the yard make a way through.
const (
	brX0, brX1 = rvX0, rvX1
	brY0, brY1 = rvY1, rvY1 + 144
	brDoorH    = 76.0
)

// backRoom: a red-lit room with a sofa, a TV, and a wall of tapes of the JustinCon legends (the LAN players).
func (g *gen) backRoom() {
	const t = 16.0
	in := mapkit.T(texRewindWall)
	g.w = append(g.w,
		// the walls: Rewind's back wall is its south wall; the north wall has a door out to the yard
		g.box(brX0, brY0, 0, brX0+t, brY1, rvH, texBlock, mapkit.Sides{E: in}),
		g.box(brX1-t, brY0, 0, brX1, brY1, rvH, texBlock, mapkit.Sides{W: g.FitBox(texLegends, "w", brX1-t, brY0, brX1, brY1, 0, rvH)}),
		g.box(brX0+t, brY0, 0, brX1-t, brY1-t, 2, texVideoCarpet),
		g.box(brX0, brY0, rvH, brX1, brY1, rvH+14, texTrim, mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texCeiltile)}),
		g.box(brX0+t, brY0+48, 0, brX0+t+36, brY0+108, 18, texCouch), // the sofa, against the west wall
	)
	g.w = append(g.w, g.wallX(brX0+t, brX1-t, brY1-t, brY1, 0, rvH, texBlock, [][4]float64{{rvBackX0, rvBackX1, 0, 96}}, mapkit.Sides{S: in})...)
	g.decor = append(g.decor, // the yard door's frame, outside
		g.box(rvBackX0-4, brY1, 0, rvBackX0, brY1+4, 100, texBlock),
		g.box(rvBackX1, brY1, 0, rvBackX1+4, brY1+4, 100, texBlock),
		g.box(rvBackX0-4, brY1, 96, rvBackX1+4, brY1+4, 100, texBlock))
	g.bent("func_illusionary", []string{g.Sign(texCurtain, rvBackX0, rvY1-10, 0, rvBackX1, rvY1-8, brDoorH, "s", texCurtain)})
	g.light((brX0+brX1)/2, (brY0+brY1)/2, rvH-20, [3]int{255, 90, 110}, 90)
}

// ---------------------------------------------------------------- the hall: the arcade cabinet and the secret level

const (
	arcX0, arcX1 = ix1 - 36, ix1
	arcY0, arcY1 = 220.0, 262.0
	// the secret level: a room far under the town (below the sky shell and every floor), walled in sky; nothing above it, so it is never seen from the street.
	slX, slY, slZ0, slZ1 = 1500.0, 1200.0, -1300.0, -1192.0
	slR                  = 176.0
)

// arcade is a cabinet against the hall's east wall. Use it three times and it sends you to the secret level
// (a game_counter opens its teleport for a moment).
func (g *gen) arcade() {
	g.w = append(g.w, g.box(arcX0, arcY0, hf, arcX1, arcY1, hf+40, texDesk),
		g.box(arcX0+10, arcY0, hf+40, arcX1, arcY1, hf+86, texDesk))
	g.decor = append(g.decor, g.sign(texArcMarquee, arcX0+10, arcY0, hf+86, arcX0+12, arcY1, hf+98, "w"))
	g.bent("func_button", []string{g.Sign(anim(0, texArcade), arcX0+8, arcY0+4, hf+46, arcX0+10, arcY1-4, hf+80, "w", texDesk)},
		"target", "arcade_ctr", "spawnflags", 1, "wait", 0.5, "sounds", 0)
	g.point("game_counter", arcX0-20, (arcY0+arcY1)/2, hf+60, "targetname", "arcade_ctr", "target", "arcade_go", "health", 3, "spawnflags", 2)
	g.point("multi_manager", arcX0-20, (arcY0+arcY1)/2, hf+70, "targetname", "arcade_go", "arcade_ms", 0, "arcade_ms#1", 1.5, "arcade_msg", 0)
	g.point("multisource", arcX0-20, (arcY0+arcY1)/2, hf+80, "targetname", "arcade_ms")
	g.point("game_text", arcX0-20, (arcY0+arcY1)/2, hf+90, "targetname", "arcade_msg", "message", "SECRET LEVEL!",
		"x", -1, "y", 0.4, "effect", 0, "color", "120 255 160", "color2", "255 255 255", "fadein", 0.05, "fadeout", 0.5, "holdtime", 2, "channel", 4)
	g.bent("trigger_teleport", []string{g.box(arcX0-44, arcY0-4, hf, arcX0, arcY1+4, hf+72, "AAATRIGGER")}, "target", "secret_in", "master", "arcade_ms")
	g.point("info_teleport_destination", slX-slR+60, slY, slZ0, "targetname", "secret_in", "angles", "0 0 0")
	g.point("info_teleport_destination", arcX0-120, (arcY0+arcY1)/2, hf+37, "targetname", "secret_out", "angles", "0 0 0")
}

// secretLevel is a neon room with the big guns, and a pad back to the hall.
func (g *gen) secretLevel() {
	const t = 16.0
	x0, x1, y0, y1 := slX-slR, slX+slR, slY-slR, slY+slR
	g.w = append(g.w,
		g.box(x0-t, y0-t, slZ0-t, x1+t, y1+t, slZ0, "sky", mapkit.Sides{Top: mapkit.T(texArcadecarpet)}),
		g.box(x0-t, y0-t, slZ1, x1+t, y1+t, slZ1+t, "sky", mapkit.Sides{Bottom: mapkit.T(texHallceil)}),
		g.box(x0-t, y0, slZ0, x0, y1, slZ1, "sky", mapkit.Sides{E: mapkit.T(texHallwall)}),
		g.box(x1, y0, slZ0, x1+t, y1, slZ1, "sky", mapkit.Sides{W: g.FitBox(texSecret, "w", x1, y0+60, x1+t, y1-60, slZ0+50, slZ1-10)}),
		g.box(x0-t, y0-t, slZ0, x1+t, y0, slZ1, "sky", mapkit.Sides{N: mapkit.T(texHallwall)}),
		g.box(x0-t, y1, slZ0, x1+t, y1+t, slZ1, "sky", mapkit.Sides{S: mapkit.T(texHallwall)}),
	)
	for i, w := range []string{"weapon_rpg", "weapon_gauss", "weapon_egon", "weapon_crossbow"} {
		a := math.Pi/4 + float64(i)*math.Pi/2
		g.point(w, slX+90*math.Cos(a), slY+90*math.Sin(a), slZ0+8)
	}
	for i, a := range []string{"ammo_rpgclip", "ammo_gaussclip", "ammo_crossbow"} {
		g.point(a, slX+40-float64(i)*40, slY, slZ0+8)
	}
	g.decor = append(g.decor, g.box(x1-70, slY-30, slZ0, x1-10, slY+30, slZ0+1, texTelepad))
	g.bent("trigger_teleport", []string{g.box(x1-66, slY-26, slZ0+1, x1-14, slY+26, slZ0+60, "AAATRIGGER")}, "target", "secret_out")
	g.light(slX, slY, slZ1-20, [3]int{255, 80, 220}, 200)
	g.light(slX, slY, slZ0+30, [3]int{80, 220, 255}, 120)
}

// ---------------------------------------------------------------- ambient sounds

// ambience: a dog barking behind the south row, church bells far off to the north, the drive-thru speaker
// crackling.
func (g *gen) ambience() {
	g.point("ambient_generic", -768, -1380, 40, "message", "justincon_2026/dog.wav", "health", 7, "spawnflags", 4, "pitch", 100, "pitchstart", 100)
	g.point("ambient_generic", 0, 1460, 300, "message", "justincon_2026/bells.wav", "health", 4, "spawnflags", 1, "pitch", 100, "pitchstart", 100)
	g.point("ambient_generic", -2134, -641, 44, "message", "justincon_2026/drivethru.wav", "health", 6, "spawnflags", 2, "pitch", 100, "pitchstart", 100)
}

// houseIndex is h's place in layout.Houses (which TV channel it shows).
func houseIndex(h layout.House) int {
	for i, o := range layout.Houses {
		if o.Name == h.Name {
			return i
		}
	}
	return 0
}

// ================================================================ textures

func funTextures(add func(string, tx.Draw)) {
	for i := range 4 {
		add(anim(i, texArcade), arcadeFrame(i))
	}
	add("+A"+texArcade, arcadeCoin)
	add(anim(0, texLSwitch), lswitch(true)) // an animated set needs two frames: the same twice
	add(anim(1, texLSwitch), lswitch(true))
	add("+A"+texLSwitch, lswitch(false))
	add(anim(0, texJuke), jukeFrame(-1))
	add(anim(1, texJuke), jukeFrame(-1))
	for i, c := range "ABCD" {
		add("+"+string(c)+texJuke, jukeFrame(i))
	}
	for ci, ch := range tvChannels {
		for f := range 10 {
			add(anim(f, "TV_"+ch), tvFrame(ci, f))
		}
		add("+ATV_"+ch, tx.Solid(64, 48, col{8, 8, 10}))
	}
	add(texFuse, fuseBoxTex)
	add(texSledTop, sledSign)
	add(texRungs, rungs)
	add(texCurtain, curtain)
	add(texLegends, legendTapes)
	add(texSecret, secretSign)
	add(texArcMarquee, smallSign("SNOW INVADERS", col{20, 10, 40}, col{120, 255, 160}, 8))
	add(texGun, noiseTex(32, 32, 1, 0.2, 0.8, col{40, 46, 40}, col{70, 80, 70}))
	add(texSandbag, sandbag)
	add(texZipSign, smallSign("ZIP LINE", col{240, 200, 30}, col{20, 20, 20}, 10))
}

var bulbCols = []col{{255, 50, 50}, {60, 255, 80}, {60, 120, 255}, {255, 210, 40}}

func arcadeFrame(f int) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(64, 64, col{5, 5, 20})
		for y := 0.0; y < 64; y += 8 { // a scrolling starfield
			x := math.Mod(y*7+float64(f)*6, 64)
			im.Set(int(x), int(y)+f%2, col{255, 255, 255})
		}
		im.Text(32, 16, "SNOW", col{255, 80, 200}, tx.Bold(12), "mm")
		im.Text(32, 28, "INVADERS", col{80, 220, 255}, tx.Bold(9), "mm")
		for i := range 3 { // invaders marching
			x := 10 + float64(i)*18 + float64(f%2)*4
			im.Rect(x, 38, x+8, 43, col{120, 255, 120})
		}
		if f < 2 {
			im.Text(32, 56, "INSERT COIN", col{255, 255, 255}, tx.Mono(7), "mm")
		}
		return im
	}
}

func arcadeCoin() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{5, 5, 20})
	im.Text(32, 26, "CREDIT", col{255, 220, 60}, tx.Bold(11), "mm")
	im.Text(32, 42, "+1", col{255, 255, 255}, tx.Bold(14), "mm")
	return im
}

func lswitch(on bool) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(16, 32, col{235, 232, 220})
		im.RoundedRect(5, 8, 11, 24, 2, col{200, 196, 184})
		y := 9.0
		if !on {
			y = 17
		}
		im.Rect(6, y, 10, y+6, col{250, 248, 240})
		return im
	}
}

// jukeFrame is the jukebox front: a chrome arch with coloured tubes, a record window and the song buttons; f
// (0..3) cycles the tubes' colours while it plays (f -1: idle, dim).
func jukeFrame(f int) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(64, 128, col{60, 30, 80})
		im.Chord(4, 4, 60, 60, 180, 360, col{200, 200, 210})
		for i := range 4 {
			c := bulbCols[(i+max(f, 0))%4]
			if f < 0 {
				c = shade(c, 0.35)
			}
			r := 26 - float64(i)*5
			im.Arc(32-r, 32-r, 32+r, 32+r, 180, 360, c, 3)
		}
		im.Rect(14, 36, 50, 66, col{20, 20, 26}) // the record window
		im.Ellipse(20, 40, 44, 64, col{10, 10, 10})
		im.Ellipse(29, 49, 35, 55, col{220, 40, 40})
		for i := range 8 {
			im.Rect(8+float64(i%4)*13, 74+float64(i/4)*10, 16+float64(i%4)*13, 80+float64(i/4)*10, col{240, 236, 220})
		}
		im.Rect(10, 98, 54, 124, col{160, 160, 170}) // the grille
		for y := 100.0; y < 124; y += 4 {
			im.Line([]float64{12, y, 52, y}, col{90, 90, 100}, 1)
		}
		return im
	}
}

// tvFrame is frame f of channel c (64 x 48).
func tvFrame(c, f int) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(64, 48, col{10, 20, 60})
		switch tvChannels[c] {
		case "NEWS":
			im.Text(32, 14, "WINTER STORM", col{255, 255, 255}, tx.Bold(8), "mm")
			im.Rect(0, 36, 63, 47, col{180, 20, 30})
			msg := "STAY INSIDE. PLAY LAN. STAY INSIDE. PLAY LAN. "
			im.Text(64-float64(f*13%160), 42, msg, col{255, 255, 255}, tx.Bold(6), "lm")
		case "TOON":
			im = paint.NewCanvas(64, 48, col{120, 200, 255})
			im.Rect(0, 38, 63, 47, col{90, 180, 70})
			x := 6 + float64(f)*5
			y := 38 - 22*math.Abs(math.Sin(float64(f)*math.Pi/5))
			im.Ellipse(x-5, y-10, x+5, y, col{255, 100, 40})
			im.Ellipse(x-2, y-8, x, y-6, col{255, 255, 255})
		case "WTHR":
			im = paint.NewCanvas(64, 48, col{40, 110, 60})
			im.Polygon([]float64{8, 10, 40, 6, 56, 20, 50, 40, 20, 42, 6, 28}, col{70, 150, 80})
			cx := 10 + float64(f)*4
			im.Ellipse(cx-10, 10, cx+10, 30, col{230, 230, 255})
			im.Text(48, 8, "-12", col{255, 255, 255}, tx.Bold(8), "mm")
		case "GAME":
			im = paint.NewCanvas(64, 48, col{60, 20, 90})
			for i := range 8 {
				c := col{255, 220, 60}
				if (i+f)%2 == 0 {
					c = col{255, 80, 200}
				}
				im.Ellipse(float64(i*8), 2, float64(i*8+4), 6, c)
			}
			im.Text(32, 26, "SPIN!", col{255, 255, 255}, tx.Bold(12), "mm")
			im.Text(32, 40, "$1,000", col{255, 220, 60}, tx.Bold(8), "mm")
		default: // static
			r := tx.Seeded(fmt.Sprint("static", f))
			for y := range 48 {
				for x := range 64 {
					v := float64(r.IntN(220))
					im.Set(x, y, col{v, v, v})
				}
			}
		}
		return im
	}
}

func fuseBoxTex() *paint.Canvas {
	im := paint.NewCanvas(32, 64, col{120, 124, 128})
	im.RectOutline(1, 1, 30, 62, col{70, 72, 76}, 2)
	im.Polygon([]float64{18, 8, 8, 34, 15, 34, 12, 56, 24, 26, 17, 26}, col{250, 210, 30})
	im.Text(16, 60, "FUSES", col{30, 30, 30}, tx.Bold(5), "mm")
	return im
}

func sledSign() *paint.Canvas {
	im := paint.NewCanvas(128, 64, col{30, 90, 170})
	im.RectOutline(2, 2, 125, 61, col{255, 255, 255}, 3)
	im.Text(64, 24, "SLED HILL", col{255, 255, 255}, tx.Bold(18), "mm")
	im.Text(64, 46, "CLIMB  •  SLIDE  •  FLY", col{255, 230, 80}, tx.Bold(9), "mm")
	return im
}

func rungs() *paint.Canvas {
	im := paint.NewCanvas(64, 256, col{235, 240, 248})
	im.Rect(8, 0, 14, 255, col{110, 75, 45})
	im.Rect(50, 0, 56, 255, col{110, 75, 45})
	for y := 6.0; y < 256; y += 16 {
		im.Rect(8, y, 56, y+4, col{130, 90, 55})
	}
	return im
}

// curtain is the back room's bead curtain, with the shop's joke sign.
func curtain() *paint.Canvas {
	r := tx.Seeded(texCurtain)
	im := paint.NewCanvas(64, 128, col{60, 10, 20})
	for x := 2.0; x < 64; x += 4 {
		for y := 0.0; y < 128; y += 4 {
			im.Ellipse(x-1, y, x+1, y+2, pick(r, []col{{200, 40, 60}, {240, 200, 60}, {120, 20, 40}}))
		}
	}
	im.Rect(8, 20, 56, 44, col{20, 20, 24})
	im.Text(32, 28, "BACK ROOM", col{255, 215, 40}, tx.Bold(8), "mm")
	im.Text(32, 38, "LEGENDS ONLY", col{255, 255, 255}, tx.Bold(6), "mm")
	return im
}

// legendTapes is the back room's wall: a shelf of tapes starring the JustinCon regulars, under a banner.
func legendTapes() *paint.Canvas {
	r := tx.Seeded(texLegends)
	im := paint.NewCanvas(256, 256, col{242, 214, 110})
	im.Rect(0, 0, 255, 36, col{150, 15, 20})
	im.Text(128, 18, "JUSTINCON LEGENDS", col{255, 215, 40}, tx.Bold(20), "mm")
	titles := []string{" THE MOVIE", " II", ": REWOUND", " RETURNS", ": LAN NIGHT", " FOREVER"}
	for i, h := range handles {
		x := 6 + float64(i%4)*62
		y := 48 + float64(i/4)*66
		bg := pick(r, vhsBgs)
		im.Rect(x, y, x+56, y+58, bg)
		im.Rect(x+2, y+4, x+54, y+20, col{250, 250, 245})
		im.Text(x+28, y+12, h, col{20, 20, 25}, tx.Bold(8), "mm")
		im.Text(x+28, y+30, titles[i%len(titles)], col{255, 255, 255}, tx.Bold(6), "mm")
		im.Ellipse(x+18, y+36, x+38, y+54, col{235, 195, 160})
		im.Rect(x, y+58, x+56, y+62, col{120, 120, 128})
	}
	return im
}

func secretSign() *paint.Canvas {
	im := paint.NewCanvas(128, 32, col{10, 5, 30})
	im.Text(64, 16, "SECRET LEVEL", col{255, 80, 220}, tx.Bold(16), "mm")
	return im
}

func sandbag() *paint.Canvas {
	im := paint.NewCanvas(64, 32, col{150, 140, 110})
	for y := 0.0; y < 32; y += 8 {
		off := math.Mod(y, 16)
		for x := -off; x < 64; x += 16 {
			im.RoundedRect(x+1, y+1, x+15, y+7, 3, col{175, 162, 125})
		}
	}
	return im
}
