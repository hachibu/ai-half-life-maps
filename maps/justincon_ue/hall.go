package main

import (
	"math"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
)

// pods are the LAN hall's eight four-seat pods.
var pods = [][2]float64{{-480, 144}, {-160, 144}, {160, 144}, {480, 144}, {-480, -112}, {-160, -112}, {160, -112}, {480, -112}}

// ------------------------------------------------------------------ outdoors: rink, snowman, trees, lamps, cars, fences

func (g *gen) cyl(cx, cy, r, z0, z1 float64, tex string) string {
	const n = 10
	var pts []mapkit.V3
	for k := range n {
		a := 2 * math.Pi * float64(k) / n
		for _, z := range []float64{z0, z1} {
			pts = append(pts, mapkit.V3{cx + r*math.Cos(a), cy + r*math.Sin(a), z})
		}
	}
	return g.Hull(pts, tex, "")
}

func (g *gen) tree(x, y, s float64) { g.treeAt(&g.w, x, y, 0, s, "PINE", texBark, 8) }

// treeAt adds a pine standing at height z to dest, its needles and trunk in the given textures.
func (g *gen) treeAt(dest *[]string, x, y, z, s float64, needles, bark string, sides int) {
	bot := z
	if z != 0 { // on a slope: sink the trunk so it never floats
		bot = z - 24
	}
	*dest = append(*dest, g.box(x-8, y-8, bot, x+8, y+8, z+40*s, bark))
	for _, t := range [][3]float64{{36, 70, 190}, {120, 52, 260}, {190, 34, 320}} {
		var pts []mapkit.V3
		for k := range sides {
			a := 2 * math.Pi * float64(k) / float64(sides)
			pts = append(pts, mapkit.V3{x + t[1]*s*math.Cos(a), y + t[1]*s*math.Sin(a), z + t[0]*s})
		}
		*dest = append(*dest, g.Hull(append(pts, mapkit.V3{x, y, z + t[2]*s}), needles, ""))
	}
}

// xmasTree is a pine hung with baubles and lights (in its texture) with a star on top, lit.
func (g *gen) xmasTree(x, y, s float64) {
	g.treeAt(&g.w, x, y, 0, s, texPineXmas, texBark, 8)
	top := 320 * s
	var star []mapkit.V3
	for k := range 10 {
		a := 2*math.Pi*float64(k)/10 + math.Pi/2
		r := 16.0
		if k%2 == 1 {
			r = 7
		}
		for _, dy := range []float64{-2, 2} {
			star = append(star, mapkit.V3{x + r*math.Cos(a), y + dy, top + 12 + r*math.Sin(a)})
		}
	}
	g.decor = append(g.decor, g.Hull(star, texStar, ""))
	g.light(x, y, top+10, [3]int{255, 220, 120}, 60)
	g.light(x+20, y-20, 120*s, [3]int{255, 120, 90}, 50)
}

// Rink friction persists on a multiplayer client until another volume touches it.
func (g *gen) rinkFloor() {
	const x, y = 384.0, 192.0
	const rim, top = 256.0, 384.0
	// the ice, round the thin patch (rinkhole.go)
	g.w = append(g.w, g.box(-x, -y, 0, rhX0, y, 2, texIce), g.box(rhX1, -y, 0, x, y, 2, texIce),
		g.box(rhX0, -y, 0, rhX1, rhY0, 2, texIce), g.box(rhX0, rhY1, 0, rhX1, y, 2, texIce))
	friction := func(x0, y0, z0, x1, y1, z1 float64, percent int) {
		g.bent("func_friction", []string{g.box(x0, y0, z0, x1, y1, z1, "AAATRIGGER")}, "modifier", percent)
	}
	// Each player hull extends 16 units horizontally. Inset the ice and offset its
	// four dry neighbours so the transition falls at the boards for both hulls.
	const halfPlayer = 16.0
	friction(-x+halfPlayer, -y+halfPlayer, 2, x-halfPlayer, y-halfPlayer, 12, 10)
	friction(-x-rim, -y-rim, 0, -x-halfPlayer, y+rim, top, 100)
	friction(x+halfPlayer, -y-rim, 0, x+rim, y+rim, top, 100)
	friction(-x-halfPlayer, -y-rim, 0, x+halfPlayer, -y-halfPlayer, top, 100)
	friction(-x-halfPlayer, y+halfPlayer, 0, x+halfPlayer, y+rim, top, 100)
	// A crouch jump or blast straight up must restore traction too. Use individual
	// brush entities to keep the reset bounds out of the playable ice.
	friction(-x-rim, -y-rim, 96, x+rim, y+rim, top, 100)
}

func (g *gen) outdoors() {
	g.rinkFloor()
	for _, b := range [][4]float64{
		{-392, -200, -32, -192},
		{32, -200, 392, -192},
		{-392, 192, -32, 200},
		{32, 192, 392, 200},
		{-392, -192, -384, ldY0},
		{-392, ldY1, -384, 192},
		{384, -192, 392, -eastGateHalf},
		{384, eastGateHalf, 392, 192},
	} {
		g.w = append(g.w, g.box(b[0], b[1], 0, b[2], b[3], 28, texRinkboard))
	}
	g.buildFeatures() // snowmen, street furniture, ... (feature.go)
	for _, t := range [][3]float64{{-700, -300, 1}, {680, 300, 0.9}} {
		g.xmasTree(t[0], t[1], t[2]) // two of the park's corner pines are decorated
	}
	for _, t := range [][3]float64{
		{-560, 0, 0.8},
		{560, 40, 0.85},
		{-1700, 1350, 1.2},
		{-2400, 800, 1.3}, // (was in the lot behind Rewind Video: the shops reach back to y 552 now)
		{-2950, -620, 1.2},
	} {
		g.tree(t[0], t[1], t[2])
	}
	for _, p := range [][2]float64{
		{-768, 720},
		{0, 720},
		{768, 720},
		{-768, -720},
		{0, -720},
		{768, -720},
		{1168, 360},
		{1168, -360},
		{-1600, 150},
		{-2200, -150},
		{-2800, 150},
		{-1146, 430}, // beside the Old Ember side door (emberbbq.go)
	} {
		x, y := p[0], p[1]
		g.w = append(g.w, g.box(x-4, y-4, 0, x+4, y+4, 196, texMetal))
		g.decor = append(g.decor, g.box(x-12, y-12, 188, x+12, y+12, 198, texMetal, mapkit.Sides{Bottom: mapkit.T(texLamp)}))
		g.light(x, y, 176, [3]int{255, 200, 130}, 300)
	}
	for _, p := range [][2]float64{{-420, -260}, {420, 260}, {-420, 260}, {420, -260}} {
		g.light(p[0], p[1], 160, [3]int{220, 230, 255}, 160)
	}
	for _, c := range []struct {
		x, y   float64
		paint  string
		alongX bool
	}{
		{-480, 650, texCarred, true},
		{-1080, 200, texCarsilver, false},
		{-2000, -80, texCarblue, true},
		{1080, -150, texCarred, false},
	} {
		g.car(c.x, c.y, c.paint, c.alongX)
	}
	g.minivan(560, -650, texCarblue, true) // a 1990s blue minivan
	g.w = append(g.w, g.box(xw+32, yn-40, 0, xe-32, yn-32, 96, texWoodfence), g.box(xw+32, ys+32, 0, xe-32, ys+40, 96, texWoodfence),
		g.box(xe-40, ys+40, 0, xe-32, yn-40, 96, texWoodfence),
		g.box(-3072, 760, 0, -1840, 768, 72, texWoodfence), g.box(-3072, -408, 0, -2672, -400, 72, texWoodfence), g.box(-2128, -408, 0, -1840, -400, 72, texWoodfence), // gap: Taco Tower's lot

		g.box(-3040, -128, 0, -3024, 128, 40, texRinkboard),
		g.box(-3020, -6, 0, -3014, 6, 70, texMetal), g.sign("DEADEND", -3014, -40, 70, -3010, 40, 110, "e"),
		g.box(-1180, 160, 0, -1174, 166, 110, texMetal))
}

// tunnelDressing lights the approaches to the arcade and band room. The blue house has its own reveal stair.
func (g *gen) tunnelDressing() {
	for _, p := range [][2]float64{
		{-1120, 724},
		{-1120, 472},
		{-1120, 214},
		{-1152, 0},
		{-920, 28},
		{920, 28},
		{1112, 28},
		{1232, 28},
	} {
		x, y := p[0], p[1]
		c := [3]int{255, 110, 175}
		if x > 0 {
			c = [3]int{100, 210, 255}
		}
		g.decor = append(g.decor, g.box(x-6, y-6, bc-4, x+6, y+6, bc, texMetal, mapkit.Sides{Bottom: mapkit.T(texLamp)}))
		g.gridLight(x, y, bc-24, c, 130)
	}

	g.gridLight(512, 740, -100, [3]int{180, 150, 255}, 70)
	g.gridLight(512, 500, -230, [3]int{255, 90, 200}, 80)
}

// ------------------------------------------------------------------ the JustinCon hall

// spans is lo..hi with the gaps (sorted, inside lo..hi) cut out: the pieces of a wall strip between doorways.
func spans(lo, hi float64, gaps [][2]float64) [][2]float64 {
	var out [][2]float64
	for _, gap := range gaps {
		if gap[0] > lo {
			out = append(out, [2]float64{lo, gap[0]})
		}
		lo = max(lo, gap[1])
	}
	if hi > lo {
		out = append(out, [2]float64{lo, hi})
	}
	return out
}

func (g *gen) hall() {
	g.w = append(g.w, g.wallY(hallY0, hallY1, hallX0, hallX0+lin, hf, hc, texHallwall, [][4]float64{{-48, 48, bf, bc}})...) // BattleAxe door
	g.w = append(g.w, g.wallY(hallY0, hallY1, hallX1-lin, hallX1, hf, hc, texHallwall, [][4]float64{{-48, 48, bf, bc}})...) // Crescent door
	g.w = append(g.w, g.wallX(ix0, ix1, hallY1-lin, hallY1, hf, hc, texHallwall, [][4]float64{{px0, px1, -320, -192}})...)
	g.w = append(g.w, g.wallX(ix0, ix1, hallY0, hallY0+lin, hf, hc, texHallwall, [][4]float64{{sdoorX0, sdoorX1, hf, -352}})...)
	stage, carpet := mapkit.Sides{Top: mapkit.T("STAGEFLOOR")}, mapkit.Sides{Top: mapkit.T(texArcadecarpet)}
	// Extend the BattleAxe landing under the wider shaft. The last of the
	// 24 equal rises is from the hall carpet to the bottom tread.
	const landingEnd = 144.0
	const rise = (bf - hf) / 24
	g.w = append(g.w, g.box(ix0, -48, hf, ix0+64, landingEnd, bf, texHallwall, stage))
	for j := 1.0; j < 24; j++ {
		y := landingEnd + 8*(j-1)
		g.w = append(g.w, g.box(ix0, y, hf, ix0+64, y+8, bf-rise*j, texHallwall, carpet))
	}
	// Crescent entrance: landing + stairs down (south) along the east wall
	g.w = append(g.w, g.box(ix1-64, -48, hf, ix1, 48, bf, texHallwall, stage))
	for j := 1.0; j <= 34; j++ {
		g.w = append(g.w, g.box(ix1-64, -48-8*j, hf, ix1, -48-8*(j-1), bf-8*j, texHallwall, carpet))
	}
	// blue-house reveal: mezzanine + stairs down (west) along the north wall
	g.w = append(g.w, g.box(px0-32, 264, hf, px1+32, iy1, -320, texHallwall, stage),
		g.box(px0-32, 260, -320, px1+32, 264, -288, texHallwall))
	g.decor = append(g.decor, g.box(px0-32, 259, -288, px1+32, 265, -284, texStripPink))
	for j := 1.0; j <= 16; j++ { // 8-unit risers
		g.w = append(g.w, g.box(px0-32-12*j, 296, hf, px0-32-12*(j-1), iy1, -320-8*j, texHallwall, carpet))
	}
	// stage, backdrop, match board, neon sign
	g.w = append(g.w, g.box(-320, iy0, hf, 320, -280, hf+32, texHallwall, stage))
	for _, x := range [][2]float64{{-140, 140}, {200, 300}} { // 8-unit steps up onto the stage, centre and teleport pad
		for i, z := range []float64{24, 16, 8} {
			fi := float64(i)
			g.w = append(g.w, g.box(x[0], -280+12*fi, hf, x[1], -268+12*fi, hf+z, texHallwall, stage))
		}
	}
	g.decor = append(g.decor, g.sign(texStageback, -232, iy0, hf+32, 232, iy0+2, -200, "n"),
		g.sign(texMatchboard, -168, iy0+2, -352, 168, iy0+6, -268, "n"),
		g.sign(texNeonJc, -240, iy0, -192, 240, iy0+6, -72, "n"),
		// faction banners facing each other
		g.sign("BANNER_AXE", ix0, -300, -400, ix0+3, -140, -80, "e"),
		g.sign("BANNER_MOON", ix1-3, 140, -400, ix1, 300, -80, "w"),
		g.box(ix0, -48, bc, ix0+3, 48, bc+8, texStripPink),
		g.box(ix1-3, -48, bc, ix1, 48, bc+8, texStripCyan))
	// glowing wall strips, broken at every doorway they would cross: the tunnel doors in the west and east walls
	// and the server-room door in the south wall (the reveal passage in the north wall is between the two strips)
	for _, z := range []float64{hf + 14, -150} {
		w, e := texStripCoral, texStripViolet
		if z < -200 {
			w, e = texStripPink, texStripCyan
		}
		var tunnel, server [][2]float64
		if z+4 > bf && z < bc {
			tunnel = [][2]float64{{-48, 48}}
		}
		if z+4 > hf && z < -352 {
			server = [][2]float64{{sdoorX0, sdoorX1}}
		}
		for _, s := range spans(iy0, iy1, tunnel) {
			g.decor = append(g.decor, g.box(ix0, s[0], z, ix0+2, s[1], z+4, w), g.box(ix1-2, s[0], z, ix1, s[1], z+4, e))
		}
		for _, s := range spans(ix0, -320, server) {
			g.decor = append(g.decor, g.box(s[0], iy0, z, s[1], iy0+2, z+4, texStripPink))
		}
		g.decor = append(g.decor, g.box(ix0, iy1-2, z, 0, iy1, z+4, texStripCoral), g.box(0, iy1-2, z, ix1, iy1, z+4, texStripViolet),
			g.box(320, iy0, z, ix1, iy0+2, z+4, texStripCyan))
	}
	for pi, p := range pods {
		g.pod(pi, p[0], p[1])
	}
	if g.handleSlots[0]+g.handleSlots[1] != 12 {
		panic("the LAN pods should show all 12 player handles")
	}
	g.gridLight(0, -320, -150, [3]int{255, 120, 220}, 260)
	g.gridLight(0, -200, -380, [3]int{120, 200, 255}, 160)
	g.gridLight(0, 20, -120, [3]int{230, 220, 255}, 200)
	g.gridLight(-700, -250, -260, [3]int{255, 110, 90}, 160)
	g.gridLight(700, 250, -260, [3]int{150, 90, 255}, 160)
	g.gridLight(px0+48, 300, -250, [3]int{255, 255, 255}, 90)
	for _, p := range [][2]float64{{-600, 150}, {-250, 0}, {250, 0}, {600, -150}, {0, 250}, {0, -250}} {
		g.point("ambient_generic", p[0], p[1], -400, "message", "justincon_ue/fans_loop.wav", "health", 7, "spawnflags", 2, "pitch", 100, "pitchstart", 100)
	}
}

// pod is one LAN pod: a desk with four CRT workstations (some showing player handles), keyboards and chairs.
func (g *gen) pod(pi int, px, py float64) {
	side, pool := 1, handles[1:]
	if px < 0 {
		side, pool = 0, handles
	}
	g.w = append(g.w, g.box(px-56, py-56, hf, px+56, py+56, tableH, texDesk))
	fill := []string{texCrtGame, texCrtSaver, texCrtTerm}
	for k, f := range []string{"n", "e", "s", "w"} {
		d := mapkit.FacingNormal(f)
		dx, dy := d[0], d[1]
		cx, cy := px+dx*20, py+dy*20 // CRT body centred 20 units out from the pod centre, screen on its outer face
		bx0, bx1, by0, by1 := cx-15, cx+15, cy-18, cy+18
		if dx == 0 {
			bx0, bx1, by0, by1 = cx-18, cx+18, cy-15, cy+15
		}
		g.w = append(g.w, g.box(bx0, by0, tableH, bx1, by1, tableH+32, texCrt))
		tex := fill[(pi+k)%3]
		if order := (pi%4)*4 + k; order%3 == 0 && g.handleSlots[side] < 6 {
			tex = handleTex(pool[2*g.handleSlots[side]])
			g.handleSlots[side]++
		}
		// thin screen plate one unit in front of the body
		switch f {
		case "n":
			g.decor = append(g.decor, g.Sign(tex, bx0+3, by1, tableH+4, bx1-3, by1+1, tableH+28, "n", texCrt))
		case "s":
			g.decor = append(g.decor, g.Sign(tex, bx0+3, by0-1, tableH+4, bx1-3, by0, tableH+28, "s", texCrt))
		case "e":
			g.decor = append(g.decor, g.Sign(tex, bx1, by0+3, tableH+4, bx1+1, by1-3, tableH+28, "e", texCrt))
		default:
			g.decor = append(g.decor, g.Sign(tex, bx0-1, by0+3, tableH+4, bx0, by1-3, tableH+28, "w", texCrt))
		}
		kw, kd, cw, cd := 5.0, 14.0, 2.0, 12.0 // keyboard and chair-back half sizes across / along the facing
		if dx == 0 {
			kw, kd, cw, cd = 14, 5, 12, 2
		}
		kx, ky := px+dx*44, py+dy*44
		chx, chy := px+dx*86, py+dy*86
		bx, by := px+dx*98, py+dy*98
		g.decor = append(g.decor, g.box(kx-kw, ky-kd, tableH, kx+kw, ky+kd, tableH+2, texCrt, mapkit.Sides{Top: keyboardTex(kx, ky, dx, dy)}),
			g.box(chx-12, chy-12, hf, chx+12, chy+12, hf+18, texChair),
			g.box(bx-cw, by-cd, hf+18, bx+cw, by+cd, hf+50, texChair))
	}
	rgb := [3]int{60, 220, 255}
	switch {
	case math.Abs(px) > 300 && px < 0:
		rgb = [3]int{255, 90, 190}
	case math.Abs(px) <= 300 && px < 0:
		rgb = [3]int{255, 140, 110}
	case math.Abs(px) <= 300:
		rgb = [3]int{160, 110, 255}
	}
	g.gridLight(px, py, -200, rgb, 230)
}

// ------------------------------------------------------------------ interactive: "Restore the Power"

func (g *gen) restoreThePower() {
	// breaker switches (3): north garage, arcade passage bend, far west end of the street
	breakers := []string{
		g.box(gx1-32, 560, 40, gx1-16, 600, 90, texMetal, mapkit.Sides{W: g.FitBox(texBreaker, "w", gx1-32, 560, gx1-16, 600, 40, 90)}),
		g.box(-1172, -48, -150, -1132, -38, -110, texMetal, mapkit.Sides{N: g.FitBox(texBreaker, "n", -1172, -48, -1132, -38, -150, -110)}),
		g.box(-2956, 184, 50, -2944, 216, 90, texMetal, mapkit.Sides{E: g.FitBox(texBreaker, "e", -2956, 184, -2944, 216, 50, 90)}),
	}
	g.w = append(g.w, g.box(-2964, 196, 0, -2956, 204, 200, texMetal)) // utility pole for breaker 3
	g.breakerBoard(breakers)
	g.point("game_counter", -1152, 0, -110, "targetname", "breaker_credit", "target", "power_mm", "health", 3, "spawnflags", 2)
	g.point("game_text", -1152, 0, -100, "targetname", "breaker_credit", "message", "Breaker online. Find all three: north garage, arcade passage bend and west street pole.",
		"x", -1, "y", 0.7, "effect", 0, "color", "255 220 90", "color2", "255 255 255", "fadein", 0.05, "fadeout", 0.5, "holdtime", 3,
		"channel", 2, "spawnflags", 1)
	g.point("multi_manager", -1152, 0, -90, "targetname", "power_mm", "msg_power", armoryOpenDelay, "boom", 0.2, "shake", 0.2, "alarm_snd", 0.6,
		"server_door", 1.5, "armory_live", armoryOpenDelay, "board_armory", armoryOpenDelay, "alarm_snd#2", 16,
		"armory_live#2", armoryOpenDelay+armoryWindow, "board_armory#2", armoryOpenDelay+armoryWindow, "breaker_reset", 45)
	// Only this manager toggles the master, once at each edge of the window.
	// A blocked door may reverse in GoldSrc; that must never extend the reward.
	g.point("multisource", -560, -500, -432, "targetname", "armory_live")
	g.point("game_text", -1152, 0, -80, "targetname", "msg_power", "message", "ARMORY OPEN - 20 SECONDS. Press ARMORY in the server room for a loadout.",
		"x", -1, "y", 0.25, "effect", 0, "color", "255 90 200", "color2", "60 230 255", "fadein", 0.05, "fadeout", 0.6, "holdtime", 5,
		"channel", 1, "spawnflags", 1)
	// the transformer in the park blows when power comes back
	// The shootable cabinet itself is built by neighborhoodGrid.
	g.point("env_explosion", -835, 410, 84, "targetname", "boom", "iMagnitude", 150, "spawnflags", 3)
	g.point("env_shake", 0, 0, 0, "targetname", "shake", "amplitude", 8, "frequency", 30, "duration", 2.5, "radius", 5000, "spawnflags", 1)
	for _, p := range [][3]float64{{0, 0, -300}, {-835, 410, 100}, {-560, -470, -400}} {
		g.point("ambient_generic", p[0], p[1], p[2], "targetname", "alarm_snd", "message", "justincon_ue/alarm.wav", "health", 9,
			"spawnflags", 4|16, "pitch", 100, "pitchstart", 100)
	}
	// how to get in: a sign beside the door, and a hint when you walk up to it
	g.decor = append(g.decor, g.sign(texPowerHint, sdoorX1+12, hallY0+8, hf+20, sdoorX1+100, hallY0+12, hf+108, "n"))
	g.bent("trigger_multiple", []string{g.box(sdoorX0, hallY0+8, hf, sdoorX1, hallY0+72, hf+72, "AAATRIGGER")}, "target", "door_hint", "wait", 8)
	g.point("game_text", sdoorX0, hallY0+40, hf+80, "targetname", "door_hint", "message",
		"SERVER ROOM: All three breakers power the armory for 20 seconds. North garage, arcade passage bend, far west street pole.",
		"x", -1, "y", 0.7, "effect", 0, "color", "255 220 90", "color2", "255 255 255", "fadein", 0.05, "fadeout", 0.5, "holdtime", 5,
		"channel", 3)
	g.serverRoom()
	// stage marquee (animated) + teleport pad on the stage -> blue house roof
	g.decor = append(g.decor, g.sign(texMarquee0, -320, -280, hf, 320, -278, hf+32, "n"),
		g.box(220, -360, hf+32, 290, -300, hf+33, texTelepad))
	g.bent("trigger_teleport", []string{g.box(222, -358, hf+33, 288, -302, hf+90, "AAATRIGGER")}, "target", "tele_roof")
	g.point("info_teleport_destination", 384, 1150, roof, "targetname", "tele_roof", "angles", "0 270 0")
	g.gridLight(255, -330, -380, [3]int{255, 120, 230}, 90)
	// breakable north-garage door + crates that drop weapons
	g.bent("func_breakable", []string{g.garageDoor()}, "material", 2, "health", 150, "gibmodel", "", "explodemagnitude", 0)
	for _, c := range [][3]int{{1400, 520, 14}, {1460, 640, 8}, {1520, 520, 2}} {
		cx, cy := float64(c[0]), float64(c[1])
		g.bent("func_breakable", []string{g.box(cx-20, cy-20, 1, cx+20, cy+20, 41, "CRATE")}, "material", 1, "health", 30, "spawnobject", c[2])
	}
	g.gridLight(1440, 576, 110, [3]int{255, 230, 190}, 110)
	// steam-vent updraft behind S2 house: jump in to ride up to the roof
	g.w = append(g.w, g.box(344, -1356, 0, 424, -1284, 6, "VENT"))
	g.bent("trigger_push", []string{g.box(352, -1348, 6, 416, -1286, 176, "AAATRIGGER")}, "angles", "0 -1 0", "speed", 1100)
	g.point("env_sprite", 384, -1316, 40, "model", "sprites/justincon_ue_steam.spr", "rendermode", 5, "renderamt", 160,
		"rendercolor", "255 255 255", "framerate", 12, "scale", 2.5, "spawnflags", 1)
	// rotating ceiling fans over the LAN hall
	for _, fx := range []float64{-320, 320} {
		g.w = append(g.w, g.box(fx-3, 13, -104, fx+3, 19, hc, texMetal))
		blades := []string{
			g.box(fx-112, 8, -112, fx+112, 24, -110, texFanblade), g.box(fx-8, 16-104, -112, fx+8, 16+104, -110, texFanblade),
			g.box(fx-10, 6, -116, fx+10, 26, -104, texMetal), g.box(fx-2, 14, -112, fx+2, 18, -108, "ORIGIN"),
		}
		speed := -80
		if fx < 0 {
			speed = 80
		}
		g.bent("func_rotating", blades, "speed", speed, "spawnflags", 1|64, "fanfriction", 20)
	}
	// chargers: health on the arcade approach, armour on the band room approach
	g.bent("func_healthcharger", []string{g.box(-1216, 424, -150, -1212, 472, -100, texMetal, mapkit.Sides{E: g.FitBox(texChargerH, "e", -1216, 424, -1212, 472, -150, -100)})})
	g.bent("func_recharge", []string{g.box(1032, 44, -150, 1080, 48, -100, texMetal, mapkit.Sides{S: g.FitBox(texChargerA, "s", 1032, 44, 1080, 48, -150, -100)})})
}

// serverRoom is the room behind a sliding door in the hall's south wall that opens when the power is back.
func (g *gen) serverRoom() {
	door := mapkit.Sides{
		N: g.FitBox(texServerdoor, "n", sdoorX0, hallY0, sdoorX1, hallY0+7, hf, -352),
		S: g.FitBox(texServerdoor, "s", sdoorX0, hallY0, sdoorX1, hallY0+7, hf, -352),
	}
	g.bent("func_door", []string{g.box(sdoorX0, hallY0+1, hf, sdoorX1, hallY0+7, -352, texMetal, door)},
		"targetname", "server_door", "angles", "0 -1 0", "speed", 104, "lip", 8, "wait", armoryWindow, "movesnd", 1, "stopsnd", 1)
	// The one-way pad always works. It sits inside the room, off the path from
	// the door to the reward, and cannot operate the door through the thin wall.
	g.decor = append(g.decor, g.sign(texArmoryExit, -509, hallY0-5, -418, -445, hallY0-2, -402, "s"),
		g.box(-506, -434, hf, -454, -390, hf+1, texTelepad))
	g.bent("trigger_teleport", []string{g.box(-502, -430, hf+1, -458, -394, hf+72, "AAATRIGGER")}, "target", "armory_exit")
	g.point("info_teleport_destination", -560, -264, hf, "targetname", "armory_exit", "angles", "0 90 0")
	g.bent("trigger_multiple", []string{g.box(-615, -442, hf, -529, -396, hf+72, "AAATRIGGER")}, "target", "exit_hint", "wait", 8)
	g.point("game_text", -560, -420, -400, "targetname", "exit_hint", "message",
		"Use the ARMORY panel while power is on. The HALL EXIT pad works at any time.",
		"x", -1, "y", 0.7, "effect", 0, "color", "255 220 90", "color2", "255 255 255", "fadein", 0.05, "fadeout", 0.5, "holdtime", 4,
		"channel", 3)
	g.decor = append(g.decor, g.sign(texMarquee0, sdoorX0-20, hallY0+8, -344, sdoorX1+20, hallY0+10, -324, "n"))
	for _, r := range []struct {
		x0   float64
		face string
	}{{srvX0 + 4, "e"}, {srvX1 - 36, "w"}} {
		for _, y0 := range []float64{-544, -480} {
			g.w = append(g.w, g.box(r.x0, y0, hf, r.x0+32, y0+56, -372, texMetal, mapkit.SetSide(mapkit.Sides{}, r.face, mapkit.T(texServerrack))))
		}
	}
	g.bent("func_button", []string{g.box(-580, srvY0, -420, -540, srvY0+6, -380, texMetal,
		mapkit.Sides{N: g.FitBox(texArmory, "n", -580, srvY0, -540, srvY0+6, -420, -380)})}, "target", "armory_request", "wait", 3, "spawnflags", 1, "sounds", 9)
	// game_player_equip does not check a master on Use. The counter does and passes
	// the player through as activator; a trigger_relay would replace them with itself.
	g.point("game_counter", -560, -500, -428, "targetname", "armory_request", "master", "armory_live", "target", "armory", "health", 1, "spawnflags", 2)
	// what everyone spawns with. The game's own default (crowbar and pistol) only applies to maps with no
	// game_player_equip at all, and the armory's counts, so it is spelled out here.
	g.point("game_player_equip", -560, -520, -440, "weapon_crowbar", 1, "weapon_9mmhandgun", 1, "ammo_9mmclip", 2)
	g.point("game_player_equip", -560, -500, -440, "targetname", "armory", "spawnflags", 1,
		"weapon_crowbar", 1, "weapon_9mmhandgun", 1, weaponRevolver, 1, weaponMP5, 1, weaponShotgun, 1, weaponCrossbow, 1,
		weaponRPG, 1, weaponGauss, 1, weaponEgon, 1, weaponHornetGun, 1, weaponGrenade, 1, weaponSatchel, 1,
		weaponTripmine, 1, weaponSnark, 1, "ammo_buckshot", 2, "ammo_9mmAR", 2, "ammo_357", 2, "ammo_rpgclip", 2, "ammo_gaussclip", 2)
	g.item(weaponGauss, -600, -460, hf+10)
	g.item(weaponEgon, -520, -460, hf+10)
	g.item("item_battery", -560, -420, hf+10)
	g.gridLight(-560, -470, -360, [3]int{255, 70, 70}, 120)
	g.gridLight(-560, -420, -380, [3]int{200, 200, 255}, 60)
}

// ------------------------------------------------------------------ weather + wind

// weather is the snowfall (snow.go), wind, and storm light.
func (g *gen) weather() error {
	if err := g.weatherSnow(); err != nil {
		return err
	}
	for _, p := range [][2]float64{
		{-1700, 0},
		{-2400, 0},
		{-1000, 900},
		{0, 880},
		{1000, 900},
		{-1000, -900},
		{0, -880},
		{1000, -900},
		{1700, 600},
		{1700, -600},
		{-1300, 1300},
		{1300, 1300},
	} {
		g.point("ambient_generic", p[0], p[1], 120, "message", "justincon_ue/wind_loop.wav", "health", 8, "spawnflags", 4, "pitch", 100, "pitchstart", 100)
	}
	// night sky fill: blue-grey storm light from above
	for _, p := range [][2]float64{{-2500, 0}, {-1200, 900}, {-1200, -900}, {300, 1000}, {300, -1000}, {1500, 0}, {0, 0}} {
		g.light(p[0], p[1], 950, [3]int{140, 155, 185}, 800)
	}
	return nil
}

// ------------------------------------------------------------------ weapons + spawns

const (
	weaponShotgun   = "weapon_shotgun"
	weaponRevolver  = "weapon_357"
	weaponRPG       = "weapon_rpg"
	weaponGauss     = "weapon_gauss"
	weaponEgon      = "weapon_egon"
	weaponGrenade   = "weapon_handgrenade"
	weaponSatchel   = "weapon_satchel"
	weaponSnark     = "weapon_snark"
	weaponTripmine  = "weapon_tripmine"
	weaponMP5       = "weapon_9mmAR"
	weaponCrossbow  = "weapon_crossbow"
	weaponHornetGun = "weapon_hornetgun"
	crossbowAmmo    = "ammo_crossbow"
	fieldGaussX     = -2688.0 // the north-west field
	fieldGaussY     = 1344.0
	fieldEgonX      = -2048.0 // the south-west field
	fieldEgonY      = -1344.0
)

var (
	// weapons is the round-robin for ordinary pickups (pods, shops, the basement). The power weapons (crossbow,
	// RPG, gauss, egon) are placed by hand instead, few of them and in exposed spots away from the spawns: the
	// gameplay report found 28 on the map, most within 3 s of a spawn.
	weapons = []string{
		weaponShotgun, weaponMP5, weaponRevolver, weaponHornetGun, weaponGrenade, weaponSatchel, weaponSnark,
		weaponTripmine,
	}
	ammo = []string{
		"ammo_buckshot", "ammo_9mmAR", "ammo_357", crossbowAmmo, "ammo_rpgclip", "ammo_gaussclip", "ammo_ARgrenades",
		"item_battery", "item_healthkit",
	}
)

func (g *gen) weapon(x, y, z float64) {
	g.item(weapons[g.weaponN%len(weapons)], x, y, z)
	g.weaponN++
}

func (g *gen) ammo(x, y, z float64) {
	g.item(ammo[g.weaponN%len(ammo)], x, y, z)
	g.weaponN++
}

func (g *gen) weaponsAndSpawns() {
	// Preserve the LAN rotation independently of the shops: 25 starts on the
	// MP5 (slot 1 of 12), followed after eight pods by AR grenades (slot 6 of 9).
	g.weaponN = 25
	// North-row weapons sit in the centre aisle, south-row weapons behind the chairs.
	for _, p := range pods {
		g.weapon(p[0], p[1]-128, hf+10)
	}
	for _, p := range [][2]float64{{-650, 0}, {650, 0}, {0, 10}, {-320, 10}, {320, 10}, {0, -220}} {
		g.ammo(p[0], p[1], hf+10)
	}
	g.item(weaponRevolver, 0, -330, hf+42)    // the hall's power weapons come from the armory event
	g.item("ammo_gaussclip", 96, -330, hf+42) // on stage, between the revolver and the roof pad
	g.item(weaponHornetGun, 0, 330, hf+10)
	for _, p := range [][2]float64{{-1140, 616}, {-1164, 168}, {1176, 12}} {
		g.weapon(p[0], p[1], bf+10)
	}
	// Round the arcade's west corner or the back of the band room sofa to arm up.
	g.item(weaponMP5, -1440, 872, 10)
	g.item(weaponShotgun, 1404, -204, bf+10)
	// Give each address its usual upstairs weapon regardless of how many pickups the passages contain.
	for _, loadout := range []struct{ house, weapon, basementAmmo string }{
		{"N0", weaponShotgun, crossbowAmmo},
		{"N1", weaponMP5, ""},
		{"N2", weaponRevolver, "item_battery"},
		{"N3", weaponShotgun, ""},
		{"S0", weaponHornetGun, ""},
		{"S1", weaponMP5, ""},
		{"S2", weaponRevolver, ""},
		{"S3", weaponMP5, ""},
		{"E", weaponRevolver, "ammo_9mmAR"},
	} {
		h := houseNamed(loadout.house)
		x, y := layout.L2W(h, -120, -160)
		if h.Blue { // around the coffee table, clear of the second start
			x, y = layout.L2W(h, -120, -26)
		}
		g.item(loadout.weapon, x, y, 10)
		if loadout.basementAmmo != "" {
			x, y = layout.L2W(h, 100, -100)
			g.item(loadout.basementAmmo, x, y, bf+10)
		}
	}
	g.items = append(g.items,
		item{weaponRevolver, -2000, 0, 10}, item{weaponMP5, -1400, -300, 10},
		item{weaponHornetGun, 224, 620, 10}, item{weaponGrenade, 0, -620, 10},
		item{weaponSatchel, -1100, 0, 10}, item{weaponSnark, 500, 0, 10},
		item{weaponTripmine, -500, 0, 10}, item{weaponShotgun, 1150, 0, 10},
		// Bridges and open roofs, away from the spawns.
		item{weaponMP5, -768, 1056, roof + 10}, item{weaponRevolver, -384, 1150, roof + 10},
		item{weaponShotgun, 768, -1056, roof + 10}, item{weaponRPG, -1152, -1150, roof + 10},
		item{weaponHornetGun, 1440, 352, roof + 10})
	// Give the two upstairs nooks the displaced mines. The Rewind
	// rental counter now hides a satchel behind its beaded curtain.
	g.item(weaponTripmine, -320, 1212, roof+10)
	g.item(weaponTripmine, -448, -1212, roof+10)
	g.item(weaponSatchel, -1942, 632, 12)
	g.item(weaponRevolver, -1286, 1080, bf+10)
	g.item(weaponMP5, -192, -144, 2+10) // on the ice, inside the south boards
	// Out in the open fields at the west edge: four seconds and more from every spawn and in view of everything
	// around them, each under a lamp so it can be seen at night.
	for _, f := range []struct {
		cls  string
		x, y float64
	}{{weaponGauss, fieldGaussX, fieldGaussY}, {weaponEgon, fieldEgonX, fieldEgonY}} {
		g.item(f.cls, f.x, f.y, 10)
		g.light(f.x, f.y, 140, [3]int{255, 214, 150}, 180)
	}
	g.item(weaponCrossbow, roofCrossbowX, roofCrossbowY, roof+10)
	g.item(weaponSatchel, -2352, 464, 12) // Elite Comics, off the main drag
	for _, h := range layout.Houses {
		x, y := layout.L2W(h, 140, 30) // kitchen side (past the dining table), across the room from the house's weapon
		g.spawn(x, y, 0)
	}
	// The two sheltered street starts: the arcade corner, and just inside the blue house (it was on the porch, in
	// sight of the street).
	g.spawnFacing(-1320, 764, 0, 12)
	g.spawnFacing(320, 896, 0, 0)
	// Two starts on the LAN approaches have solid walls between them and the open floor.
	g.spawnFacing(1404, -90, bf, 90)   // band room, looking along the aisle to the stage
	g.spawnFacing(512, 520, -320, 270) // blue passage, looking toward the balcony
	// Only the two sky drops see one another: the open street has none, the hall one in the
	// centre aisle (out of sight of the band room and the balcony), and the basement tunnel and the roofs one per
	// stretch. Never in the server room: that is the armory, behind its door.
	for _, s := range []struct {
		z   float64
		pts [][2]float64
	}{
		{bf, [][2]float64{{-1296, 928}, {-1152, 284}, {944, 0}}},
		{hf, [][2]float64{{352, 64}}},
	} {
		for _, p := range s.pts {
			g.spawn(p[0], p[1], s.z)
		}
	}
	g.spawnFacing(-1152, 1150, roof, 205)
	g.spawnFacing(1152, -1150, roof, 25)
}
