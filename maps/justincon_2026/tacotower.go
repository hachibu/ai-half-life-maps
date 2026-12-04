package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Taco Tower: a 1990s taco drive-thru on the south side of the long west street (an invented chain). A stucco
// building with a clay-tile roof edge, arched windows and a bell tower carrying the sign; inside, a counter under
// menu boards, a soda fountain, booths and a terracotta floor. A drive-thru lane runs round the building: in from
// the street on the west, round the back past the menu board, to the pickup window on the east side, where a car
// is waiting for its order, and back out to the street.

// The building's walls (outer faces), the tower and the lane.
const (
	ttX0, ttX1 = -2560.0, -2240.0
	ttY0, ttY1 = -620.0, -380.0 // back and front (street side)
	ttH        = 120.0
	ttDoorX0   = -2420.0
	ttDoorX1   = -2356.0
	ttLane     = 72.0 // drive-thru lane width
)

// tacoTower builds the restaurant, the lane and the car at the window.
func (g *gen) tacoTower() {
	g.ttShell()
	g.ttTower()
	g.ttInside()
	g.ttDriveThru()
}

func (g *gen) ttShell() {
	const t = 16.0
	stucco := func(x0, y0, z0, x1, y1, z1 float64, inner string) string {
		return g.box(x0, y0, z0, x1, y1, z1, texStucco, mapkit.SetSide(mapkit.Sides{}, inner, mapkit.T(texStucco)))
	}
	// windows: tall, with round heads (an arch of trim on the outside)
	const sill, head = 30.0, 96.0
	frontWins := [][2]float64{{-2540, -2440}, {-2336, -2256}}
	wall := func(y0, y1 float64, openings [][4]float64, inner string) {
		cur := ttX0
		for _, o := range sortedOpenings(openings) {
			if o[0] > cur {
				g.w = append(g.w, stucco(cur, y0, 0, o[0], y1, ttH, inner))
			}
			if o[2] > 0 {
				g.w = append(g.w, stucco(o[0], y0, 0, o[1], y1, o[2], inner))
			}
			g.w = append(g.w, stucco(o[0], y0, o[3], o[1], y1, ttH, inner))
			cur = o[1]
		}
		if cur < ttX1 {
			g.w = append(g.w, stucco(cur, y0, 0, ttX1, y1, ttH, inner))
		}
	}
	var front [][4]float64
	for _, w := range frontWins {
		front = append(front, [4]float64{w[0], w[1], sill, head})
	}
	front = append(front, [4]float64{ttDoorX0, ttDoorX1, 0, 104})
	wall(ttY1-t, ttY1, front, "s")
	wall(ttY0, ttY0+t, nil, "n")
	g.w = append(g.w,
		stucco(ttX0, ttY0+t, 0, ttX0+t, ttY1-t, ttH, "e"),
		// east wall with the drive-thru window
		stucco(ttX1-t, ttY0+t, 0, ttX1, -540, ttH, "w"),
		stucco(ttX1-t, -540, 0, ttX1, -480, 44, "w"),
		stucco(ttX1-t, -540, 92, ttX1, -480, ttH, "w"),
		stucco(ttX1-t, -480, 0, ttX1, ttY1-t, ttH, "w"),
		g.box(ttX0+t, ttY0+t, 0, ttX1-t, ttY1-t, 2, texTerracotta),
		g.box(ttX0, ttY0, ttH, ttX1, ttY1, ttH+14, texStucco, mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texCeiltile)}),
	)
	for _, w := range frontWins {
		g.glass = append(g.glass, g.box(w[0], ttY1-10, sill, w[1], ttY1-6, head, "GLASS"))
		g.ttArch(w[0], w[1], ttY1, head)
	}
	// clay-tile roof edge: a sloped band round the top, and a purple stripe under it
	for _, e := range [][4]float64{{ttX0 - 12, ttY1, ttX1 + 12, ttY1 + 12}, {ttX0 - 12, ttY0 - 12, ttX1 + 12, ttY0}, {ttX0 - 12, ttY0, ttX0, ttY1}, {ttX1, ttY0, ttX1 + 12, ttY1}} {
		g.decor = append(g.decor, g.box(e[0], e[1], ttH+6, e[2], e[3], ttH+16, texClaytile, mapkit.Sides{Top: mapkit.T(texRoofsnow)}))
	}
	g.decor = append(g.decor, g.box(ttX0-2, ttY1, ttH-12, ttX1+2, ttY1+2, ttH-6, texPurple))
	// lights inside and out
	for _, x := range []float64{-2480, -2320} {
		g.light(x, -500, ttH-20, [3]int{255, 220, 170}, 160)
	}
	g.light(-2400, ttY1+60, 110, [3]int{255, 200, 120}, 140)
}

// ttArch is a round-headed window's outside trim: a half ring of short boxes over the opening a..b at y.
func (g *gen) ttArch(a, b, y, head float64) {
	r := (b - a) / 2
	cx := (a + b) / 2
	for i := range 8 {
		a0, a1 := math.Pi*float64(i)/8, math.Pi*float64(i+1)/8
		x0, x1 := cx+r*math.Cos(a1), cx+r*math.Cos(a0)
		z := head + r*0.45*math.Sin((a0+a1)/2)
		g.decor = append(g.decor, g.box(min(x0, x1), y, z, max(x0, x1)+1, y+3, z+5, texClaytile))
	}
}

// ttTower is the bell tower at the front-east corner with the sign and a bell under its little roof.
func (g *gen) ttTower() {
	const x0, x1, y0, y1, top = -2300.0, -2244.0, -436.0, -380.0, 230.0
	g.w = append(g.w, g.box(x0, y0, ttH+14, x1, y1, 170, texStucco),
		g.box(x0, y0, 170, x0+10, y0+10, 210, texStucco), g.box(x1-10, y0, 170, x1, y0+10, 210, texStucco),
		g.box(x0, y1-10, 170, x0+10, y1, 210, texStucco), g.box(x1-10, y1-10, 170, x1, y1, 210, texStucco),
		g.box(x0-6, y0-6, 210, x1+6, y1+6, 218, texClaytile, mapkit.Sides{Top: mapkit.T(texRoofsnow)}))
	g.w = append(g.w, g.Hull([]mapkit.V3{
		{x0 - 4, y0 - 4, 218}, {x1 + 4, y0 - 4, 218}, {x0 - 4, y1 + 4, 218}, {x1 + 4, y1 + 4, 218}, {(x0 + x1) / 2, (y0 + y1) / 2, top},
	}, texClaytile, texRoofsnow))
	g.decor = append(g.decor, g.cyl((x0+x1)/2, (y0+y1)/2, 12, 182, 204, texBell), g.cyl((x0+x1)/2, (y0+y1)/2, 6, 204, 210, texBell))
	g.decor = append(g.decor, g.sign(texTacoSign, x0+2, y1, ttH+18, x1-2, y1+2, 166, "n"),
		g.sign(texTacoSign, x1, y0+2, ttH+18, x1+2, y1-2, 166, "e"))
	g.light((x0+x1)/2, (y0+y1)/2, 195, [3]int{255, 210, 120}, 90)
}

// ttInside: counter under the menu boards, soda fountain, booths.
func (g *gen) ttInside() {
	const x0, x1, y0, y1 = ttX0 + 16, ttX1 - 16, ttY0 + 16, ttY1 - 16
	// the counter runs across the back third; the kitchen behind it reaches the drive-thru window
	g.w = append(g.w, g.box(x0+40, -520, 0, x1-90, -496, 40, texPurple, mapkit.Sides{Top: mapkit.T("COUNTER")}))
	g.decor = append(g.decor, g.box(-2340, -516, 40, -2316, -500, 54, texCrt),
		g.sign(texMenuBoard, -2500, y0, 64, -2300, y0+2, 112, "n"))
	g.w = append(g.w, g.box(x0+8, y0, 0, x0+60, y0+24, 60, texMetal, mapkit.Sides{N: mapkit.T(texSoda)})) // soda fountain
	// booths along the front windows: a table between two benches with backs
	for _, bx := range []float64{-2490, -2296} {
		g.w = append(g.w, g.box(bx-20, y1-70, 0, bx+20, y1-20, 28, texShoptable))
		for _, s := range []float64{-1, 1} {
			bx0 := bx + s*30
			g.w = append(g.w, g.box(min(bx0, bx0+s*16), y1-74, 0, max(bx0, bx0+s*16), y1-16, 18, texBooth),
				g.box(min(bx0+s*12, bx0+s*16), y1-74, 18, max(bx0+s*12, bx0+s*16), y1-16, 44, texBooth))
		}
	}
	g.spawn(-2390, -440, 2)
	g.weapon(-2390, -470, 4)
}

// ttDriveThru is the lane, its curbs, the menu board, the pickup window's awning and the car waiting at it.
func (g *gen) ttDriveThru() {
	const l = ttLane
	west, east, back := ttX0-24-l, ttX1+24, ttY0-24-l
	lanes := [][4]float64{
		{west, back, west + l, -128},     // in from the street, down the west side
		{west + l, back, east, back + l}, // round the back
		{east, back, east + l, -128},     // up the east side, past the window, out to the street
	}
	for i, r := range lanes {
		tex := texSnowroad
		if i == 1 {
			tex = texSnowroadX
		}
		g.w = append(g.w, g.box(r[0], r[1], 0, r[2], r[3], 1, tex))
	}
	curb := func(x0, y0, x1, y1 float64) { g.decor = append(g.decor, g.box(x0, y0, 0, x1, y1, 6, texCurb)) }
	curb(west+l, ttY0-24, west+l+4, -140) // between the lane and the building
	curb(east-4, ttY0-24, east, -140)
	curb(west+l, back+l, east, back+l+4)
	// the menu board on a post at the back-east corner, a speaker box, the pickup awning
	g.w = append(g.w, g.box(east+l+10, back+20, 0, east+l+16, back+26, 60, texMetal))
	g.decor = append(g.decor, g.sign(texMenuBoard, east+l+16, back+4, 50, east+l+18, back+64, 96, "w"),
		g.box(east+l+6, back+70, 36, east+l+14, back+80, 50, texMetal),
		g.box(ttX1, -548, 96, ttX1+20, -472, 100, texClaytile, mapkit.Sides{Top: mapkit.T(texRoofsnow)}),
		g.sign(texPickup, ttX1, -536, 100, ttX1+2, -484, 112, "e"))
	g.glass = append(g.glass, g.box(ttX1-12, -540, 44, ttX1-8, -480, 92, "GLASS"))
	// the car at the window, waiting for its order
	g.car(east+l/2, -510, texCarred, false)
}

// ---- textures

func stucco() *paint.Canvas {
	return paint.Colorize(tx.Noise(64, 64, 1.2).Mul(0.25).Plus(0.75), col{200, 170, 135}, col{235, 212, 180}).Canvas()
}

func claytile() *paint.Canvas {
	im := paint.NewCanvas(64, 32, col{150, 60, 35})
	for x := 0.0; x < 64; x += 16 {
		im.Ellipse(x, -8, x+16, 24, col{190, 85, 45})
		im.Arc(x, -8, x+16, 24, 0, 180, col{120, 45, 25}, 2)
	}
	return im
}

func tacoSign() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{70, 30, 120})
	im.RectOutline(2, 2, 61, 61, col{255, 210, 40}, 3)
	im.Chord(12, 12, 52, 52, 180, 360, col{240, 190, 60}) // a taco shell ...
	im.Rect(14, 30, 50, 34, col{90, 170, 60})             // ... with lettuce
	im.Text(32, 44, "TACO", col{255, 230, 80}, tx.Bold(11), "mm")
	im.Text(32, 55, "TOWER", col{255, 255, 255}, tx.Bold(9), "mm")
	return im
}

func menuBoard() *paint.Canvas {
	im := paint.NewCanvas(128, 32, col{25, 20, 45})
	items := []string{"TACO  .99", "BURRITO 1.29", "NACHOS 1.49", "SODA  .79"}
	for i, s := range items {
		x := 4 + float64(i%2)*64
		y := 9 + float64(i/2)*14
		im.Text(x, y, s, col{255, 220, 80}, tx.Bold(8), "lm")
	}
	return im
}

func pickupSign() *paint.Canvas {
	im := paint.NewCanvas(64, 16, col{120, 40, 150})
	im.Text(32, 8, "PICK UP", col{255, 255, 255}, tx.Bold(9), "mm")
	return im
}

func terracotta() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{120, 70, 45})
	for y := 0.0; y < 64; y += 16 {
		for x := 0.0; x < 64; x += 16 {
			im.Rect(x+1, y+1, x+14, y+14, col{185, 95, 55})
		}
	}
	return im
}

func sodaFountain() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{60, 60, 66})
	for i, c := range []col{{200, 30, 30}, {40, 90, 200}, {250, 160, 30}, {60, 170, 60}} {
		x := 4 + float64(i)*15
		im.Rect(x, 8, x+11, 30, c)
		im.Rect(x+4, 30, x+7, 40, col{180, 180, 185})
	}
	return im
}

// tacoTextures registers Taco Tower's textures.
func tacoTextures(add func(string, tx.Draw)) {
	add(texStucco, stucco)
	add(texClaytile, claytile)
	add(texTacoSign, tacoSign)
	add(texMenuBoard, menuBoard)
	add(texPickup, pickupSign)
	add(texTerracotta, terracotta)
	add(texSoda, sodaFountain)
	add(texPurple, noiseTex(32, 32, 2, 0.15, 0.85, col{80, 30, 120}, col{110, 50, 150}))
	add(texBooth, noiseTex(32, 32, 1, 0.2, 0.8, col{110, 40, 130}, col{150, 70, 170}))
	add(texShoptable, noiseTex(32, 32, 1, 0.1, 0.9, col{200, 190, 160}, col{230, 220, 190}))
	add(texBell, noiseTex(32, 32, 1, 0.3, 0.7, col{140, 110, 40}, col{210, 180, 80}))
	add(texCurb, noiseTex(32, 32, 1, 0.2, 0.8, col{150, 150, 150}, col{190, 190, 190}))
}
