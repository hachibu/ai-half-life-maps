package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Old Ember Bar-B-Q: a brick one-storey barbecue hall (an invented name) north of the west street, east of Rewind Video: a lit sign
// and a pig chef mascot over the door, a cafeteria counter under a red neon HI, MAY I HELP YOU? sign and a menu board, a smoker and
// kitchen behind it, booths along the walls and tables in the middle, and a side door to the loop road. Every walkway is 96 units or wider.

// The building's outer faces: x and y span, wall thickness and ceiling.
const (
	emX0, emX1 = -1840.0, -1168.0
	emY0, emY1 = 232.0, 744.0 // front (street side) and back
	emT        = 16.0
	emH        = 144.0 // ceiling; the roof slab is emH..emH+16
	emFacade   = 236.0
	emDoorX0   = -1536.0 // the front door, 128 wide
	emDoorX1   = -1408.0
	emSideY0   = 464.0 // the side door in the east wall, 96 wide
	emSideY1   = 560.0
)

// Textures.
const (
	texEmberSign   = "EMBER_SIGN"
	texEmberMascot = "EMBER_MASCOT"
	texEmberNeon   = "EMBER_NEON"
	texEmberMenu   = "EMBER_MENU"
	texEmberWall   = "EMBER_WALL"
	texEmberFloor  = "EMBER_FLOOR"
	texEmberRed    = "EMBER_RED"
	texEmberPit    = "EMBER_PIT"
)

func init() {
	register(feature{
		name:     "ember bbq",
		textures: emberTextures,
		build:    (*gen).emberBBQ,
		views: []mapkit.View{
			view("emberFront", -1420, -60, 130, -1500, 232, 160),
			view("emberDoor", -1330, 120, 70, -1500, 240, 70),
			view("emberInside", -1472, 262, 100, -1500, 640, 70),
			view("emberDining", -1250, 300, 90, -1760, 360, 40),
			view("emberKitchen", -1260, 480, 100, -1640, 700, 50),
		},
	})
}

func (g *gen) emberBBQ() {
	g.emberShell()
	g.emberFront()
	g.emberCounter()
	g.emberDining()
	g.emberLights()
	g.item("item_healthkit", -1232, 512, 12) // just inside the loop-road door
}

// emberShell is the walls, floor, roof and the glass.
func (g *gen) emberShell() {
	inside := func(face string) mapkit.Sides {
		return mapkit.SetSide(mapkit.Sides{}, face, mapkit.T(texEmberWall).WithOV(emH))
	}
	const sill, head = 28.0, 104.0
	wins := [][2]float64{{-1790, -1610}, {-1334, -1214}}
	var front [][4]float64
	for _, w := range wins {
		front = append(front, [4]float64{w[0], w[1], sill, head})
	}
	front = append(front, [4]float64{emDoorX0, emDoorX1, 0, 112})
	g.w = append(g.w, g.wallX(emX0, emX1, emY0, emY0+emT, 0, emH, "BRICK", front, inside("n"))...)
	g.w = append(g.w, g.wallX(emX0, emX1, emY1-emT, emY1, 0, emH, "BRICK", nil, inside("s"))...)
	g.w = append(g.w, g.wallY(emY0+emT, emY1-emT, emX0, emX0+emT, 0, emH, "BRICK", nil, inside("e"))...)
	g.w = append(g.w, g.wallY(emY0+emT, emY1-emT, emX1-emT, emX1, 0, emH, "BRICK", [][4]float64{{emSideY0, emSideY1, 0, 108}}, inside("w"))...)
	g.w = append(g.w,
		g.box(emX0+emT, emY0+emT, 0, emX1-emT, emY1-emT, 2, texEmberFloor),
		g.box(emX0, emY0, emH, emX1, emY1, emH+16, texTrim, mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texCeiltile)}),
		g.box(emX0, emY0, emH+16, emX1, emY0+emT, emFacade, "BRICK"),   // the facade the sign stands on
		g.box(emDoorX0, emY0, 0, emDoorX1, emY0+emT, 2, texEmberFloor), // threshold
		g.box(emX1-emT, emSideY0, 0, emX1, emSideY1, 2, texEmberFloor),
	)
	// the windows: breakable glass that sets off the restaurant's alarm
	for _, w := range wins {
		pane := g.box(w[0], emY0+6, sill, w[1], emY0+10, head, "GLASS")
		g.bent("func_breakable", []string{pane}, "rendermode", 2, "renderamt", 80, "material", 0, "health", 20, "target", "alarm_ember")
	}
	g.point("ambient_generic", -1504, 400, 100, "targetname", "alarm_ember", "message", "justincon_2026/alarmbell.wav",
		"health", 10, "spawnflags", 4+16+32, "pitch", 100, "pitchstart", 100)
}

// emberFront is the sign, the mascot, the awning, the door frame and the parapet.
func (g *gen) emberFront() {
	const y = emY0
	g.decor = append(g.decor,
		g.sign(texEmberSign, -1790, y-4, emH+24, -1380, y, emFacade-12, "s"),
		g.sign(texEmberMascot, -1360, y-4, emH+18, -1288, y, emFacade+10, "s"),
		g.box(emDoorX0-6, y-2, 0, emDoorX0, y, 118, texTrim), g.box(emDoorX1, y-2, 0, emDoorX1+6, y, 118, texTrim),
		g.box(emDoorX0-6, y-2, 112, emDoorX1+6, y, 118, texTrim),
		g.sign(texOpenSign, emDoorX1+16, y-2, 72, emDoorX1+42, y, 86, "s"),
		// parapet along the sides and back, so the roof reads as a flat brick top
		g.box(emX0, emY0, emH+16, emX0+emT, emY1, emH+30, "BRICK"),
		g.box(emX1-emT, emY0, emH+16, emX1, emY1, emH+30, "BRICK"),
		g.box(emX0, emY1-emT, emH+16, emX1, emY1, emH+30, "BRICK"),
	)
	g.decor = append(g.decor, g.Hull([]mapkit.V3{
		{emDoorX0 - 20, y, 126},
		{emDoorX1 + 20, y, 126},
		{emDoorX0 - 20, y - 44, 108},
		{emDoorX1 + 20, y - 44, 108},
		{emDoorX0 - 20, y, 130},
		{emDoorX1 + 20, y, 130},
		{emDoorX0 - 20, y - 44, 112},
		{emDoorX1 + 20, y - 44, 112},
	}, texAwning, texRoofsnow))
	// the side door's lamp-lit step and its frame
	g.decor = append(g.decor,
		g.box(emX1, emSideY0-6, 0, emX1+2, emSideY0, 114, texTrim), g.box(emX1, emSideY1, 0, emX1+2, emSideY1+6, 114, texTrim),
		g.box(emX1, emSideY0-6, 108, emX1+2, emSideY1+6, 114, texTrim))
	g.light(-1500, y-60, 120, [3]int{255, 190, 110}, 170)
	g.light(-1330, y-50, 150, [3]int{255, 150, 90}, 120)
	g.light(emX1+40, 512, 100, [3]int{255, 200, 130}, 120)
}

// emberCounter is the order counter and its tray rail under the neon sign and the menu board, and the kitchen behind it.
func (g *gen) emberCounter() {
	const x0, x1 = emX0 + emT, emX1 - emT
	const rail0, rail1, c0, c1 = 560.0, 572.0, 572.0, 604.0
	cx1 := -1340.0 // the counter ends here: the staff gap runs to the east wall
	g.w = append(g.w,
		g.box(x0, c0, 0, cx1, c1, 40, texEmberRed, mapkit.Sides{S: mapkit.T(texEmberRed), Top: mapkit.T("COUNTER")}),
		g.box(x0, rail0, 0, cx1, rail1, 30, texMetal, mapkit.Sides{Top: mapkit.T(texMetal)}), // the tray rail
		// kitchen: the smoker, a prep table and the fridge against the back wall
		g.box(-1800, 696, 0, -1690, emY1-emT, 76, texEmberPit, mapkit.Sides{S: g.FitBox(texEmberPit, "s", -1800, 696, -1690, emY1-emT, 0, 76)}),
		g.box(-1560, 702, 0, -1430, emY1-emT, 34, texMetal),
		g.box(-1250, 696, 0, x1, emY1-emT, 84, texMetal),
	)
	g.decor = append(g.decor,
		g.sign(texEmberNeon, -1690, 576, 100, -1450, 580, 130, "s"),
		g.box(-1680, 576, 130, -1676, 580, emH, texMetal), g.box(-1464, 576, 130, -1460, 580, emH, texMetal),
		g.sign(texEmberMenu, -1700, emY1-emT-6, 64, -1380, emY1-emT, 128, "s"),
		g.box(-1796, 700, 76, -1694, emY1-emT, 82, texMetal), // the smoker's hood
	)
	g.gridLight(-1570, 560, 112, [3]int{255, 60, 40}, 120) // the neon's red glow
}

// emberDining is the booths along both side walls, two tables with stools in the middle and the jukebox.
func (g *gen) emberDining() {
	const x0, x1 = emX0 + emT, emX1 - emT
	// booths: a bench with a back against the wall, tables, and a free bench across from it; west wall, then east (mirrored)
	for _, side := range []float64{1, -1} {
		m := func(a, b float64) (float64, float64) { // wall-relative depth a..b -> x
			if side > 0 {
				return x0 + a, x0 + b
			}
			return x1 - b, x1 - a
		}
		bx0, bx1 := m(0, 36)
		g.w = append(g.w, g.box(bx0, 256, 0, bx1, 448, 18, texBooth))
		wb0, wb1 := m(0, 8)
		g.w = append(g.w, g.box(wb0, 256, 18, wb1, 448, 44, texBooth))
		ob0, ob1 := m(56, 76)
		g.w = append(g.w, g.box(ob0, 256, 0, ob1, 448, 18, texBooth))
		for _, ya := range []float64{260, 324, 388} {
			t0, t1 := m(36, 56)
			g.w = append(g.w, g.box(t0, ya, 0, t1, ya+56, 28, texShoptable))
		}
	}
	// two tables in the middle with a stool on each side
	for _, cx := range []float64{-1600, -1408} {
		g.w = append(g.w, g.box(cx-24, 340, 0, cx+24, 388, 28, texShoptable),
			g.box(cx-10, 312, 0, cx+10, 332, 18, texBooth), g.box(cx-10, 396, 0, cx+10, 416, 18, texBooth))
	}
	// the jukebox by the west wall, at the end of the order line, and a trash bin by the side door
	g.w = append(g.w, g.box(x0, 500, 0, x0+22, 540, 62, texMetal, mapkit.Sides{E: g.FitBox(texEmberRed, "e", x0, 500, x0+22, 540, 0, 62)}))
	g.spawn(-1640, 300, 2) // one start: a second one across the room saw this one
	g.weapon(-1500, 520, 2)
	g.ammo(-1700, 400, 2)
}

// emberLights are the ceiling lamp panels over the dining hall and the kitchen, and their light.
func (g *gen) emberLights() {
	for _, x := range []float64{-1700, -1504, -1310} {
		for _, y := range []float64{330, 480} {
			g.decor = append(g.decor, g.box(x-36, y-18, emH-3, x+36, y+18, emH, texLamp))
			g.gridLight(x, y, emH-24, [3]int{255, 240, 215}, 150)
		}
	}
	for _, x := range []float64{-1650, -1380} {
		g.decor = append(g.decor, g.box(x-30, 640-18, emH-3, x+30, 640+18, emH, texLamp))
		g.gridLight(x, 650, emH-24, [3]int{255, 235, 205}, 140)
	}
}

// ---- textures

func emberSign() *paint.Canvas {
	im := paint.NewCanvas(256, 32, col{40, 20, 16})
	im.RectOutline(1, 1, 254, 30, col{255, 170, 40}, 2)
	im.Text(128, 11, "OLD EMBER", col{255, 90, 50}, tx.Bold(15), "mm")
	im.Text(128, 25, "B A R - B - Q", col{255, 215, 120}, tx.Bold(9), "mm")
	return im
}

func emberMascot() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{40, 20, 16})
	im.Ellipse(2, 2, 62, 62, col{200, 50, 35})
	im.EllipseOutline(2, 2, 62, 62, col{255, 215, 120}, 2)
	pink, dark := col{250, 170, 180}, col{150, 70, 85}
	im.Polygon([]float64{16, 24, 14, 10, 26, 18}, pink) // ears
	im.Polygon([]float64{48, 24, 50, 10, 38, 18}, pink)
	im.Ellipse(14, 20, 50, 56, pink) // head
	im.Ellipse(23, 38, 41, 50, col{240, 130, 150})
	im.Ellipse(27, 42, 30, 46, dark) // nostrils
	im.Ellipse(34, 42, 37, 46, dark)
	im.Ellipse(23, 29, 28, 34, col{20, 20, 20}) // eyes
	im.Ellipse(36, 29, 41, 34, col{20, 20, 20})
	im.Arc(24, 40, 40, 54, 20, 160, dark, 1)
	im.Rect(21, 9, 43, 21, col{250, 250, 250}) // chef's hat
	im.Ellipse(17, 3, 31, 15, col{250, 250, 250})
	im.Ellipse(26, 1, 40, 13, col{250, 250, 250})
	im.Ellipse(35, 3, 49, 15, col{250, 250, 250})
	return im
}

func emberNeon() *paint.Canvas {
	im := paint.NewCanvas(256, 32, col{14, 6, 6})
	im.RectOutline(1, 1, 254, 30, col{255, 40, 30}, 2)
	im.Text(128, 16, "HI, MAY I HELP YOU?", col{255, 60, 45}, tx.Bold(15), "mm")
	return im
}

func emberMenu() *paint.Canvas {
	im := paint.NewCanvas(320, 64, col{26, 44, 32})
	im.RectOutline(2, 2, 317, 61, col{230, 200, 120}, 2)
	im.Text(160, 9, "OLD EMBER MENU", col{255, 215, 120}, tx.Bold(9), "mm")
	items := [][2]string{{"SLAB OF RIBS", "13"}, {"SLICED BRISKET", "11"}, {"BURNT ENDS", "10"}, {"SMOKED SAUSAGE", "8"}, {"PULLED PORK", "9"}, {"SLAW BEANS FRIES", "3"}}
	for i, it := range items {
		x0 := 14.0 + float64(i/3)*158
		y := 24 + float64(i%3)*14
		im.Text(x0, y, it[0], col{240, 240, 230}, tx.Bold(7), "lm")
		im.Text(x0+138, y, it[1], col{255, 215, 120}, tx.Bold(7), "rm")
	}
	return im
}

func emberWall() *paint.Canvas {
	f := paint.Colorize(tx.Noise(64, 144, 1.5).Mul(0.12).Plus(0.88), col{225, 205, 170}, col{240, 222, 190}).Canvas()
	im := f
	im.Rect(0, 100, 64, 144, col{120, 60, 40}) // red-brown tile wainscot, 44 units high
	for y := 100.0; y < 144; y += 11 {
		im.Rect(0, y, 64, y+1, col{80, 38, 26})
	}
	for x := 0.0; x < 64; x += 16 {
		im.Rect(x, 100, x+1, 144, col{80, 38, 26})
	}
	im.Rect(0, 98, 64, 101, col{70, 40, 28}) // the rail on top
	return im
}

func emberFloor() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{150, 60, 40})
	im.Rect(0, 0, 32, 32, col{205, 185, 150})
	im.Rect(32, 32, 64, 64, col{205, 185, 150})
	for i := 0.0; i < 64; i += 32 {
		im.Rect(i, 0, i+1, 64, col{90, 60, 45})
		im.Rect(0, i, 64, i+1, col{90, 60, 45})
	}
	return im
}

func emberPit() *paint.Canvas {
	im := paint.Colorize(tx.Noise(64, 64, 1).Mul(0.3).Plus(0.5), col{40, 40, 44}, col{80, 80, 86}).Canvas()
	im.RectFillOutline(6, 10, 29, 50, col{20, 20, 22}, col{140, 140, 146}, 2) // two iron doors with a glow of embers
	im.RectFillOutline(35, 10, 58, 50, col{20, 20, 22}, col{140, 140, 146}, 2)
	im.Rect(12, 38, 24, 46, col{230, 110, 30})
	im.Rect(41, 38, 53, 46, col{230, 110, 30})
	return im
}

func emberTextures(add func(string, tx.Draw)) {
	add(texEmberSign, emberSign)
	add(texEmberMascot, emberMascot)
	add(texEmberNeon, emberNeon)
	add(texEmberMenu, emberMenu)
	add(texEmberWall, emberWall)
	add(texEmberFloor, emberFloor)
	add(texEmberPit, emberPit)
	add(texEmberRed, noiseTex(32, 32, 1.5, 0.15, 0.85, col{140, 30, 25}, col{185, 50, 40}))
}
