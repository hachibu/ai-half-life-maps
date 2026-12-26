package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Slosh is player 33 at a party with 32 PCs. His trail starts at any of four
// shops. Catch him on all four displays in a minute to screen the lost tape.
const (
	sloshPrefix     = "ue_snowman_"
	sloshGate       = sloshPrefix + "gate"
	sloshOnce       = sloshPrefix + "once"
	sloshShow       = sloshPrefix + "show"
	sloshWindow     = 60
	texSloshComic   = "SL_COMIC"
	texSloshTape    = "SL_TAPE"
	texSloshPit     = "SL_PIT"
	texSloshTaco    = "SL_TACO"
	texSloshMarquee = "SL_MARQUEE"
	texSloshLost    = "SL_LOST"
	texSloshOrder   = "SL_ORDER"
	texSloshLunch   = "SL_LUNCH"
	texSloshBox     = "SL_BOX"
)

func init() {
	register(feature{
		name:  "Slosh and the missing seat",
		build: (*gen).snowmanTrail, textures: snowmanTrailTextures,
		views: []mapkit.View{
			view("sloshComic", -2374, 420, 71, -2425, 519, 61),
			view("sloshTape", -1961, 368, 62, -1892, 437, 61),
			view("sloshPit", -1690, 613, 68, -1740, 700, 57),
			view("sloshOrder", -1546, 498, 74, -1510, 580, 55),
			view("sloshTaco", -2350, -555, 65, -2258, -601, 68),
			view("sloshBooth", -2344, -486, 65, -2296, -442, 31),
			view("sloshMarquee", -1970, 58, 74, -1992, 200, 106),
			view("sloshLost", -1981, 607, 63, -2096, 620, 69),
		},
	})
}

func (g *gen) snowmanTrail() {
	// The original four shop routes stay open. Put the terminals on shelf,
	// wall and smoker faces, with a standing approach from the aisle.
	g.sloshStop("comic", g.sign("+0"+texSloshComic, -2452, 517, 32, -2404, 520, 96, "s"),
		-2428, 484, 13, "He rented his own tape at Rewind.")
	g.sloshStop("tape", g.Sign("+0"+texSloshTape, -1896, 398, 36, -1888, 478, 96, "w", texCrt),
		-1936, 438, 9, "Try the smoker at Old Ember.")
	g.sloshStop("pit", g.sign("+0"+texSloshPit, -1769, 693, 34, -1721, 696, 70, "s"),
		-1745, 649, 21, "Puddle by Taco Tower pickup!")
	g.sloshStop("taco", g.Sign("+0"+texSloshTaco, -2262, -628, 36, -2256, -572, 92, "w", texPurple),
		-2302, -600, 3, "Try the back rack at Elite Comics.")

	// Non-threaded managers are the four registered inputs. Their second
	// pulses undo the first even if the activating player disconnects.
	g.point("multisource", -2008, 601, 86, "targetname", sloshGate, "target", sloshOnce)
	// Never reset this counter. Re-solving the trail must neither hide the
	// tape from late joiners nor spam the whole server with another HUD cue.
	g.point("game_counter", -2008, 601, 86, "targetname", sloshOnce, "health", 1, "target", sloshShow)
	g.point("game_text", -2008, 601, 86, "targetname", sloshShow, "spawnflags", 1, "channel", 4,
		"message", "SLOSH FOUND! See the lost tape behind the curtain at Rewind Video.",
		"color", "255 224 125", "x", -1, "y", 0.25, "fadein", 0.15, "holdtime", 4, "fadeout", 0.5)
	const west = brX0 + 16
	g.bent("func_wall", []string{g.sign("+0"+texSloshLost, west, 564, 32, west+3, 676, 104, "e")}, "targetname", sloshShow)
	g.bent("func_wall", []string{g.sign("+0"+texSloshMarquee, -2052, rvY0-3, 102, -1932, rvY0, 132, "s")}, "targetname", sloshShow)
	// Light the tape over the sofa and the dial tucked below the smoker hood.
	g.gridLight(-2048, 620, 71, [3]int{145, 202, 255}, 54)
	g.gridLight(-1745, 654, 63, [3]int{255, 174, 88}, 24)
	g.sloshProps()
}

func (g *gen) sloshStop(key, brush string, x, y float64, sound int, hint string) {
	id := sloshPrefix + key
	// A spare half second leaves the manager time to re-arm before the next
	// press. Never use the thread flag: the gate needs the same caller twice.
	g.bent("func_button", []string{brush}, "targetname", id, "target", id+"_start",
		"wait", sloshWindow+0.5, "spawnflags", 1, "sounds", sound)
	g.point("multi_manager", x, y, 66, "targetname", id+"_start", sloshGate, 0, sloshGate+"#2", sloshWindow, id+"_clue", 0)
	g.point("game_text", x, y, 66, "targetname", id+"_clue", "channel", 3, "x", -1, "y", 0.68,
		"message", "SLOSH   4 shops in 60s. "+hint, "color", "162 246 255", "fadein", 0.1, "holdtime", 4, "fadeout", 0.5)
}

func (g *gen) sloshProps() {
	// Above the Old Ember firebox, one puff each time the vent opens.
	g.point("env_sprite", -1745, 697, 99, "targetname", sloshPrefix+"pit_clue",
		"model", "sprites/"+name+"_steam.spr", "rendermode", 5, "renderamt", 205, "scale", 0.75,
		"rendercolor", "255 220 164", "framerate", 9, "spawnflags", 2)
	g.decor = append(g.decor,
		// The acrylic lip on the featured comic and the cassette left on the VCR shelf.
		g.box(-2454, 514, 29, -2402, 520, 32, texTrim),
		g.box(-1902, 386, 26, -1888, 488, 30, texRewindBlue),
		g.sign(texSloshBox, -1900, 408, 30, -1888, 459, 36, "w"),
		// A clipped ticket for the late-night LAN catering order.
		g.sign(texSloshOrder, -1532, 576, 40, -1488, 580, 84, "s"),
		g.box(-1516, 574, 81, -1504, 582, 86, texMetal))
	// Taco Tower: a tray with an abandoned dinner and a cold drink carton.
	const x0, y0, x1, y1 = -2312, -453, -2280, -429
	tray := mapkit.T(texSloshLunch).WithScale(.25, .25).WithOU(-4 * x0).WithOV(4 * y1)
	g.decor = append(g.decor, g.box(x0, y0, 28, x1, y1, 29, texPurple, mapkit.Sides{Top: tray}),
		g.box(-2289, -451, 29, -2282, -444, 40, texTTCounter),
		g.box(-2290, -452, 40, -2281, -443, 41, texTrim),
		g.box(-2286, -448, 41, -2285, -447, 46, texPurple))
}

// Two frames are required for a still state. Extra alternate frames let
// the analog tape roll independently of the server and its event timers.
func snowmanTrailTextures(add func(string, tx.Draw)) {
	for _, art := range []struct {
		name   string
		frames int
		draw   func(frame int) *paint.Canvas
	}{
		{texSloshComic, 2, sloshComic},
		{texSloshTape, 8, sloshTape},
		{texSloshPit, 2, sloshPit},
		{texSloshTaco, 2, sloshTaco},
		{texSloshMarquee, 2, sloshMarquee},
		{texSloshLost, 6, sloshLost},
	} {
		still := func() *paint.Canvas { return art.draw(-1) }
		add("+0"+art.name, still)
		add("+1"+art.name, still)
		for frame := range art.frames {
			add("+"+string('A'+rune(frame))+art.name, func() *paint.Canvas { return art.draw(frame) })
		}
	}
	add(texSloshBox, sloshBox)
	add(texSloshLunch, sloshLunch)
	add(texSloshOrder, sloshOrder)
}

var (
	sloshInk   = col{19, 16, 42}
	sloshPaper = col{255, 249, 220}
	sloshTeal  = col{55, 222, 219}
	sloshGold  = col{255, 210, 59}
	sloshRed   = col{232, 44, 74}
)

// The same red scarf, carrot and battered hat as the three snowmen in town.
func sloshFace(im *paint.Canvas, x, y, r float64) {
	im.Ellipse(x-r, y-r, x+r, y+r, col{176, 222, 246})
	im.Ellipse(x-r*.93, y-r*.9, x+r*.7, y+r*.74, col{252, 253, 255})
	im.EllipseOutline(x-r, y-r, x+r, y+r, sloshInk, 2)
	im.Polygon([]float64{x - r*.75, y - r*.6, x - r*.82, y - r*1.42, x + r*.44, y - r*1.6, x + r*.62, y - r*.75}, sloshInk)
	im.Line([]float64{x - r*.75, y - r*.6, x - r*.82, y - r*1.42, x + r*.44, y - r*1.6, x + r*.62, y - r*.75}, sloshTeal, 1)
	im.Line([]float64{x - r*.74, y - r*.82, x + r*.52, y - r*1.04}, sloshRed, int(r*.18))
	im.Line([]float64{x - r*1.03, y - r*.56, x + r*.86, y - r*.83}, col{50, 49, 87}, int(r*.21))
	for _, dx := range []float64{-.38, .26} {
		im.Ellipse(x+r*dx, y-r*.33, x+r*(dx+.18), y-r*.06, sloshInk)
	}
	im.Arc(x-r*.46, y-r*.19, x+r*.6, y+r*.58, 13, 154, sloshInk, 2)
	im.Polygon([]float64{x - r*.04, y - r*.09, x + r*.95, y + r*.08, x, y + r*.24}, col{253, 118, 31})
	im.RoundedRect(x-r*.87, y+r*.69, x+r*.76, y+r*1.13, 4, sloshInk)
	im.RoundedRect(x-r*.87+2, y+r*.69+2, x+r*.76-2, y+r*1.13-2, 3, sloshRed)
	im.Line([]float64{x - r*.55, y + r*.88, x - r*1.33, y + r*.65, x - r*1.58, y + r*.96}, sloshRed, int(r*.2))
}

func sloshComic(frame int) *paint.Canvas {
	im := paint.NewCanvas(144, 192, col{44, 56, 142})
	for a := 0.0; a < 2*math.Pi; a += math.Pi / 9 {
		im.Polygon([]float64{
			76, 112, 76 + 200*math.Cos(a), 112 + 200*math.Sin(a),
			76 + 200*math.Cos(a+.16), 112 + 200*math.Sin(a+.16),
		}, col{52, 116, 191})
	}
	for i := 0; i < 192; i += 6 {
		for j := i % 4; j < 144; j += 6 {
			im.Set(j, i, sloshTeal)
		}
	}
	im.Rect(2, 2, 141, 20, sloshRed)
	im.Text(72, 11, "ELITE  /  ISSUE 33", sloshPaper, tx.Bold(12), "mm")
	im.Text(74, 42, "SLOSH", sloshInk, tx.Bold(36), "mm")
	im.Text(72, 39, "SLOSH", sloshGold, tx.Bold(36), "mm")
	if frame < 0 {
		im.Polygon([]float64{19, 78, 53, 93, 78, 61, 93, 92, 132, 81, 115, 117, 135, 145, 99, 144, 70, 178, 50, 148, 9, 159, 35, 120, 11, 108}, sloshGold)
		sloshFace(im, 72, 115, 32)
		im.RectFillOutline(11, 156, 132, 184, sloshRed, sloshInk, 2)
		im.Text(72, 170, "USE TO READ", sloshPaper, tx.Bold(15), "mm")
	} else {
		im.Ellipse(11, 59, 135, 117, sloshPaper)
		im.Polygon([]float64{58, 105, 47, 129, 78, 106}, sloshPaper)
		im.Text(73, 79, "32 PCs?", sloshInk, tx.Bold(17), "mm")
		im.Text(73, 98, "I CALL 33!", sloshInk, tx.Bold(15), "mm")
		sloshFace(im, 104, 152, 20)
		im.Rect(5, 139, 72, 186, sloshInk)
		im.Text(39, 151, "NEXT", sloshTeal, tx.Bold(12), "mm")
		im.Text(39, 172, "REWIND", sloshGold, tx.Bold(14), "mm")
	}
	im.RectOutline(0, 0, 143, 191, sloshInk, 3)
	return im
}

func sloshTape(frame int) *paint.Canvas {
	im := paint.NewCanvas(192, 144, col{54, 57, 73})
	im.RectOutline(1, 1, 190, 142, col{118, 124, 136}, 2)
	im.RoundedRect(7, 6, 184, 126, 14, sloshInk)
	im.RoundedRect(12, 10, 179, 122, 11, col{27, 48, 165})
	if frame < 0 {
		im.Text(96, 29, "REWIND PRESENTS", sloshPaper, tx.Mono(13), "mm")
		sloshFace(im, 50, 70, 19)
		im.Text(123, 58, "SLOSH", sloshTeal, tx.Bold(19), "mm")
		im.Text(123, 78, "TAPE 33", sloshPaper, tx.Bold(15), "mm")
		im.Polygon([]float64{36, 96, 36, 113, 50, 104}, sloshGold)
		im.Text(104, 105, "USE TO PLAY", sloshGold, tx.Bold(15), "mm")
	} else {
		// A snowy security tape caught Slosh on his way to the smoker.
		im.Rect(13, 43, 178, 94, col{128, 61, 62})
		im.Rect(13, 93, 178, 113, col{199, 223, 235})
		im.Rect(36, 33, 155, 60, sloshInk)
		im.Text(96, 47, "OLD EMBER", sloshGold, tx.Bold(17), "mm")
		im.Rect(62, 62, 127, 92, col{252, 148, 43})
		im.Text(26, 23, "PLAY  01:33", sloshPaper, tx.Mono(11), "lm")
		sloshFace(im, 49+float64(frame)*12, 84, 14)
		for k := range 63 {
			im.Rect(float64(15+k*57%161), float64(13+(k*37+frame*3)%102), float64(16+k*57%161), float64(14+(k*37+frame*3)%102), sloshPaper)
		}
		im.Rect(14, 33+float64(frame)*11, 177, 33+float64(frame)*11, col{113, 149, 193})
	}
	for x := 20.; x < 136; x += 5 {
		im.Rect(x, 131, x+2, 137, sloshInk)
	}
	im.Rect(149, 132, 157, 135, sloshTeal)
	im.Ellipse(166, 129, 175, 138, sloshRed)
	return im
}

func sloshBox() *paint.Canvas {
	im := paint.NewCanvas(144, 16, col{26, 24, 26})
	im.Rect(6, 1, 137, 14, col{220, 214, 169})
	im.Rect(10, 1, 22, 14, sloshRed)
	im.Text(79, 8, "SLOSH   /   DO NOT ERASE", sloshInk, tx.Bold(8), "mm")
	return im
}

func sloshPit(frame int) *paint.Canvas {
	im := paint.NewCanvas(160, 128, col{79, 54, 49})
	im.RectFillOutline(2, 2, 157, 125, sloshInk, col{186, 165, 138}, 3)
	for _, x := range []float64{10, 149} {
		for _, y := range []float64{10, 117} {
			im.Ellipse(x-3, y-3, x+3, y+3, col{182, 161, 142})
		}
	}
	im.Text(80, 18, "PIT   /   33", sloshPaper, tx.Bold(17), "mm")
	// An old enamel thermometer moves into the cold range.
	im.Arc(15, 41, 88, 115, 184, 356, sloshPaper, 11)
	im.Arc(15, 41, 88, 115, 184, 234, sloshTeal, 11)
	im.Arc(15, 41, 88, 115, 301, 356, sloshRed, 11)
	label, accent, tip := "USE TO VENT", sloshGold, 81.0
	if frame >= 0 {
		label, accent, tip = "NEXT   /   TACO", sloshTeal, 23
	}
	im.Line([]float64{51, 79, tip, 55}, accent, 4)
	im.Ellipse(45, 73, 57, 85, sloshPaper)
	sloshFace(im, 123, 64, 19)
	im.RoundedRect(18, 91, 141, 117, 4, accent)
	im.Text(80, 104, label, sloshInk, tx.Bold(15), "mm")
	return im
}

func sloshOrder() *paint.Canvas {
	im := paint.NewCanvas(160, 160, col{98, 54, 40})
	im.RectFillOutline(7, 6, 152, 152, sloshPaper, col{170, 119, 70}, 3)
	im.Text(80, 29, "LAN PICKUP", col{151, 34, 23}, tx.Bold(18), "mm")
	im.Text(80, 50, "32 PULLED PORK", sloshInk, tx.Mono(14), "mm")
	im.Text(80, 69, "32 x $9 = $288", sloshInk, tx.Mono(14), "mm")
	im.Rect(21, 81, 138, 82, sloshInk)
	im.Text(80, 96, "NO SAUCE", sloshRed, tx.Bold(16), "mm")
	im.Text(80, 115, "ON THE KEYS", sloshRed, tx.Bold(16), "mm")
	im.Text(80, 138, "SLOSH AT PIT 33", sloshInk, tx.Mono(12), "mm")
	return im
}

func sloshTaco(frame int) *paint.Canvas {
	im := paint.NewCanvas(160, 160, col{70, 23, 91})
	im.RoundedRect(4, 4, 155, 155, 9, sloshTeal)
	im.RoundedRect(8, 8, 151, 151, 7, col{98, 31, 124})
	im.Text(80, 25, "ORDER 33", sloshPaper, tx.Bold(21), "mm")
	im.RoundedRect(16, 43, 143, 110, 5, sloshInk)
	for i := 0.; i < 20; i += 4 {
		im.Line([]float64{21 + i, 46, 17 + i, 50}, sloshRed, 2)
	}
	sloshFace(im, 53, 80, 19)
	line1, line2, button := "CALL", "BACK", "USE INTERCOM"
	if frame >= 0 {
		line1, line2, button = "MORE", "ICE!", "NEXT   /   ELITE"
	}
	im.Text(109, 67, line1, sloshGold, tx.Bold(16), "mm")
	im.Text(109, 88, line2, sloshGold, tx.Bold(16), "mm")
	im.RoundedRect(17, 116, 142, 143, 8, sloshPaper)
	im.Text(80, 130, button, sloshInk, tx.Bold(15), "mm")
	return im
}

func sloshLunch() *paint.Canvas {
	im := paint.NewCanvas(128, 96, col{102, 31, 118})
	im.RectFillOutline(5, 5, 122, 90, col{255, 238, 194}, sloshTeal, 3)
	for i := 0.; i < 100; i += 16 {
		im.Rect(i+9, 9, i+16, 15, sloshRed)
		im.Rect(i+9, 80, i+16, 86, sloshRed)
	}
	// One discarded taco shell, a smear of sauce and a handful of crumbs.
	im.Ellipse(15, 26, 83, 67, col{151, 90, 39})
	im.Ellipse(15, 25, 82, 62, sloshGold)
	im.Ellipse(17, 28, 67, 49, col{144, 66, 34})
	for k := range 21 {
		x, y := float64(20+k*17%43), float64(31+k*7%11)+math.Sin(float64(k))*5
		im.Rect(x, y, x+5, y+4, []col{sloshRed, {96, 156, 42}, sloshPaper}[k%3])
	}
	im.Chord(14, 19, 83, 63, 0, 180, col{239, 155, 35})
	im.Line([]float64{70, 60, 84, 55, 83, 39, 90, 32, 107, 35}, col{204, 65, 30}, 3)
	for i := range 18 {
		im.Set(64+i*17%42, 25+i*21%36, col{140, 69, 31})
	}
	return im
}

func sloshMarquee(frame int) *paint.Canvas {
	im := paint.NewCanvas(256, 64, sloshInk)
	for x := 5.; x < 256; x += 10 {
		im.Ellipse(x-2, 2, x+2, 6, sloshGold)
		im.Ellipse(x-2, 57, x+2, 61, sloshGold)
	}
	title, bottom := "FIND SLOSH", "USE ALL 4 SHOPS IN 60s"
	if frame >= 0 {
		title, bottom = "NOW SHOWING", "SLOSH   /   BEHIND CURTAIN"
	}
	im.Text(128, 22, title, sloshPaper, tx.Bold(23), "mm")
	im.Text(128, 44, bottom, sloshTeal, tx.Bold(14), "mm")
	return im
}

func sloshLost(frame int) *paint.Canvas {
	im := paint.NewCanvas(224, 144, sloshInk)
	im.RectOutline(2, 2, 221, 141, sloshTeal, 2)
	if frame < 0 {
		sloshFace(im, 57, 74, 28)
		im.Text(151, 27, "MISSING", sloshGold, tx.Bold(22), "mm")
		im.Text(151, 48, "PLAYER 33", sloshPaper, tx.Bold(17), "mm")
		im.Text(151, 74, "COMIC + TAPE", sloshTeal, tx.Bold(14), "mm")
		im.Text(151, 92, "PIT + TACO", sloshTeal, tx.Bold(14), "mm")
		im.Text(112, 122, "USE ALL FOUR IN 60s", sloshPaper, tx.Bold(16), "mm")
	} else {
		// The extra player found his own machine in the LAN hall.
		im.Text(112, 20, "FOUND SEAT 33!", sloshGold, tx.Bold(20), "mm")
		im.RectFillOutline(108, 38, 193, 106, col{62, 40, 113}, sloshTeal, 3)
		im.Rect(114, 46, 187, 93, sloshInk)
		for k := range 4 {
			x := 119 + float64(k)*15 + float64(frame)*2
			im.Rect(x, 56, x+7, 62, sloshRed)
			im.Rect(x+2, 54, x+5, 65, sloshRed)
		}
		im.Polygon([]float64{141, 90, 150, 79, 159, 90}, sloshTeal)
		im.Rect(149, 73-float64(frame)*2, 151, 78-float64(frame)*2, sloshGold)
		sloshFace(im, 60, 78+2*math.Sin(float64(frame)*math.Pi/3), 26)
		im.Text(112, 123, "LAN   /   SNOW INVADERS x3", sloshPaper, tx.Bold(14), "mm")
	}
	return im
}
