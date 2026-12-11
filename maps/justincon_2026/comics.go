package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Elite Comics: a comic book shop on the north side of the long west street. A brick storefront with a big sign,
// an awning and display windows full of covers; inside, a checkered floor, new releases on the walls, two spinner
// racks, back-issue bins on tables, a counter with a register, posters and a cardboard hero standee. The heroes
// and their books are invented.

// The shop's walls (outer faces) and height.
const (
	shopX0, shopX1         = -2560.0, -2144.0
	shopY0, shopY1         = 200.0, 552.0 // front (street side) and back: 336 deep inside, room to walk round the racks and tables
	shopSideY0, shopSideY1 = 330.0, 394.0 // the side door in the west wall, 64 wide
	shopH                  = 128.0        // ceiling; the roof slab is shopH..shopH+16, the facade rises to shopFacade
	shopFacade             = 184.0
	shopDoorX0             = -2380.0
	shopDoorX1             = -2316.0
)

// eliteComics builds the shop.
func (g *gen) eliteComics() {
	g.shopShell()
	g.shopFront()
	g.shopInside()
}

// shopShell is the walls, floor, roof, parapet and lights.
func (g *gen) shopShell() {
	const t = 16.0 // wall thickness
	in := mapkit.Sides{}
	g.w = append(g.w,
		// the back wall carries the NEW RELEASES header; the east wall, behind the counter, is slatwall of figures
		g.box(shopX0, shopY1-t, 0, shopX1, shopY1, shopH, "BRICK", mapkit.Sides{S: g.FitBox(texComicsBack, "s", shopX0, shopY1-t, shopX1, shopY1, 0, shopH)}),
		// the west wall, with a side door (so players can come and go without turning round at the counter)
		g.box(shopX1-t, shopY0+t, 0, shopX1, shopY1-t, shopH, "BRICK", mapkit.Sides{W: g.FitBox(texSlatwall, "w", shopX1-t, shopY0+t, shopX1, shopY1-t, 0, shopH)}),
		g.box(shopX0+t, shopY0+t, 0, shopX1-t, shopY1-t, 2, texVCT), // floor: 12-unit vinyl tiles
		g.box(shopX0, shopY0, shopH, shopX1, shopY1, shopH+16, texTrim,
			mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texCeiltile)}), // roof
		g.box(shopX0, shopY0, shopH+16, shopX1, shopY0+t, shopFacade, "BRICK"), // facade over the storefront
	)
	g.w = append(g.w, g.wallY(shopY0+t, shopY1-t, shopX0, shopX0+t, 0, shopH, "BRICK", [][4]float64{{shopSideY0, shopSideY1, 0, 96}},
		mapkit.SetSide(in, "e", mapkit.T(texShopwall)))...)
	// the side door's frame outside
	g.decor = append(g.decor,
		g.box(shopX0-4, shopSideY0-4, 0, shopX0, shopSideY0, 100, texTrim),
		g.box(shopX0-4, shopSideY1, 0, shopX0, shopSideY1+4, 100, texTrim),
		g.box(shopX0-4, shopSideY0-4, 96, shopX0, shopSideY1+4, 100, texTrim))
	// fluorescent panels and their light, two rows
	for _, y := range []float64{296, 456} {
		for _, x := range []float64{-2480, -2352, -2224} {
			g.decor = append(g.decor, g.box(x-40, y-26, shopH-3, x+40, y+26, shopH, texLamp))
			g.gridLight(x, y, shopH-24, [3]int{235, 245, 255}, 150)
		}
	}
}

// shopFront is the storefront: bulkhead, display windows, the doorway, the sign, the awning and window displays.
func (g *gen) shopFront() {
	const y0, y1 = shopY0, shopY0 + 16
	const sill, head = 18.0, 104.0
	wins := [][2]float64{{-2540, -2392}, {-2304, -2164}}
	cur := shopX0
	for _, w := range wins {
		g.w = append(g.w, g.box(cur, y0, 0, w[0], y1, shopH, "BRICK", mapkit.Sides{N: mapkit.T(texShopwall)}))
		g.w = append(g.w, g.box(w[0], y0, 0, w[1], y1, sill, texTrim))
		g.w = append(g.w, g.box(w[0], y0, head, w[1], y1, shopH, "BRICK", mapkit.Sides{N: mapkit.T(texShopwall)}))
		g.shopWindow("comics", g.box(w[0], y0+6, sill, w[1], y0+10, head, "GLASS"))
		cur = w[1]
		if cur < shopDoorX0 {
			g.w = append(g.w, g.box(cur, y0, 0, shopDoorX0, y1, shopH, "BRICK", mapkit.Sides{N: mapkit.T(texShopwall)}))
			g.w = append(g.w, g.box(shopDoorX0, y0, head+8, shopDoorX1, y1, shopH, "BRICK", mapkit.Sides{N: mapkit.T(texShopwall)}))
			cur = shopDoorX1
		}
	}
	g.w = append(g.w, g.box(cur, y0, 0, shopX1, y1, shopH, "BRICK", mapkit.Sides{N: mapkit.T(texShopwall)}))
	// door frame, "OPEN" sign, the big sign over the windows, an awning with a scalloped edge
	g.decor = append(g.decor,
		g.box(shopDoorX0-4, y0-2, 0, shopDoorX0, y0, head+8, texTrim),
		g.box(shopDoorX1, y0-2, 0, shopDoorX1+4, y0, head+8, texTrim),
		g.box(shopDoorX0-4, y0-2, head+8, shopDoorX1+4, y0, head+12, texTrim),
		g.sign(texEliteSign, -2520, y0-4, shopH+20, -2184, y0, shopFacade-6, "s"),
		g.sign(texOpenSign, -2316, y0+4, 70, -2290, y0+6, 84, "s"),
	)
	g.decor = append(g.decor, g.Hull([]mapkit.V3{
		{shopX0 + 8, y0, 120},
		{shopX1 - 8, y0, 120},
		{shopX0 + 8, y0 - 40, 104},
		{shopX1 - 8, y0 - 40, 104},
		{shopX0 + 8, y0, 124},
		{shopX1 - 8, y0, 124},
		{shopX0 + 8, y0 - 40, 108},
		{shopX1 - 8, y0 - 40, 108},
	}, texAwning, texRoofsnow))
	// window displays: a stepped riser with covers propped on it, behind each window
	for _, w := range wins {
		g.w = append(g.w, g.box(w[0]+4, y1, 0, w[1]-4, y1+14, sill+6, texStep))
		g.decor = append(g.decor, g.sign(texCovers, w[0]+10, y1+8, sill+6, w[1]-10, y1+12, sill+46, "s"))
	}
}

// shopInside furnishes the shop, keeping a clear way from the door to the counter and round the tables.
func (g *gen) shopInside() {
	const x0, x1, y0, y1 = shopX0 + 16, shopX1 - 16, shopY0 + 16, shopY1 - 16
	// new releases: stepped wall racks along the back wall (its header is painted on the wall above), graphic
	// novels on the west wall
	for _, r := range [][2]float64{{x0 + 8, -2368}, {-2352, x1 - 8}} {
		g.w = append(g.w, g.box(r[0], y1-16, 0, r[1], y1, 100, texStep, mapkit.Sides{S: mapkit.T(texComicWall)}))
	}
	for _, r := range [][2]float64{{y0 + 64, shopSideY0 - 8}, {shopSideY1 + 8, y1 - 24}} { // (the side door's gap is left clear)
		g.w = append(g.w, g.box(x0, r[0], 0, x0+16, r[1], 100, texStep, mapkit.Sides{E: mapkit.T(texTradeShelf)}))
	}
	// two spinner racks
	for _, c := range [][2]float64{{-2450, 256}, {-2210, 480}} {
		g.w = append(g.w, g.cyl(c[0], c[1], 14, 0, 74, texComicSpin))
		g.decor = append(g.decor, g.cyl(c[0], c[1], 15, 74, 78, texMetal))
	}
	// back-issue bins: two tables of long white boxes
	for _, t := range [][2]float64{{-2440, 430}, {-2260, 430}} { // 100+ units from the racks, the side door and each other
		g.w = append(g.w, g.box(t[0]-36, t[1]-20, 0, t[0]+36, t[1]+20, 30, texStep))
		for _, dy := range []float64{-14, 0, 14} {
			g.decor = append(g.decor, g.box(t[0]-32, t[1]+dy-6, 30, t[0]+32, t[1]+dy+6, 42, texLongbox, mapkit.Sides{Top: mapkit.T(texLongboxTop)}))
		}
	}
	// the counter by the door: a lit glass case of graded comics and boxed figures, the register on top
	const cy = 270.0
	g.w = append(g.w, g.box(x1-90, cy, 0, x1, cy+30, 40, texStep, mapkit.Sides{S: g.FitBox(texDisplayCase, "s", x1-90, cy, x1, cy+30, 0, 40), Top: mapkit.T("COUNTER")}))
	g.decor = append(g.decor, g.box(x1-60, cy+8, 40, x1-34, cy+24, 54, texCrt))
	// a poster by the door (two more hang in the slatwall's texture) and the standee
	g.decor = append(g.decor, g.sign(texPosterGlacier, x0, 226, 30, x0+2, 274, 102, "e"))
	g.decor = append(g.decor, g.sign(texStandee, -2420, y0+40, 0, -2380, y0+42, 78, "s"))
	// a spawn and some ammo by the bins
	g.spawn(-2304, 288, 2) // out of sight of the taco tower's door across the street
	g.ammo(-2300, 350, 2)
}

// ---- textures

// shopAndHomeTextures registers the comic shop's and the upstairs bedrooms' textures.
func shopAndHomeTextures(add func(string, tx.Draw)) {
	tacoTextures(add)
	planeTextures(add)
	rewindTextures(add)
	funTextures(add)
	storeTextures(add)
	add(texPicture, picture)
	add(texOven, oven)
	add(texShelf, shelf)
	add(texStove, stove)
	add(texSink, sink)
	add(texQuilt, quilt)
	add(texShopwall, noiseTex(64, 64, 2, 0.12, 0.88, col{150, 175, 200}, col{185, 205, 225}))
	add(texEliteSign, eliteSign)
	add(texOpenSign, openSign)
	add(texAwning, awning)
	add(texCovers, covers)
	add(texPosterGlacier, poster("CAPT. GLACIER", "COLD JUSTICE!", col{30, 90, 170}, col{200, 230, 250}))
	add(texStandee, standee)
	add(texBooks, books)
	add(texRug, rug)
}

func eliteSign() *paint.Canvas {
	im := paint.NewCanvas(256, 64, col{20, 22, 60})
	im.RectOutline(2, 2, 253, 61, col{250, 210, 40}, 4)
	im.Text(128, 25, "ELITE COMICS", col{255, 220, 50}, tx.Bold(30), "mm")
	im.Text(128, 51, "NEW ISSUES EVERY WEDNESDAY", col{240, 240, 255}, tx.Bold(9), "mm")
	return im
}

func openSign() *paint.Canvas {
	im := paint.NewCanvas(64, 32, col{20, 10, 10})
	im.Text(32, 16, "OPEN", col{255, 60, 80}, tx.Bold(18), "mm")
	return im
}

func awning() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{200, 30, 35})
	for x := 8.0; x < 64; x += 16 {
		im.Rect(x, 0, x+7, 63, col{240, 236, 226})
	}
	return im
}

// poster is an invented hero's poster: a title, a big figure, a tagline.
func poster(title, tag string, bg, hero col) func() *paint.Canvas {
	return func() *paint.Canvas {
		im := paint.NewCanvas(64, 96, bg)
		im.RectOutline(1, 1, 62, 94, col{250, 250, 250}, 2)
		im.Text(32, 12, title, col{255, 230, 60}, tx.Bold(10), "mm")
		im.Ellipse(24, 24, 40, 40, col{240, 200, 160})
		im.Polygon([]float64{14, 86, 50, 86, 42, 40, 22, 40}, hero)
		for i := range 8 { // speed lines
			a := float64(i) * math.Pi / 4
			im.Line([]float64{32 + 18*math.Cos(a), 52 + 18*math.Sin(a), 32 + 30*math.Cos(a), 52 + 30*math.Sin(a)}, col{255, 255, 255}, 1)
		}
		im.Text(32, 90, tag, col{255, 255, 255}, tx.Bold(6), "mm")
		return im
	}
}

func standee() *paint.Canvas {
	im := paint.NewCanvas(32, 64, col{215, 205, 185}) // the cardboard round the figure
	im.Ellipse(10, 4, 22, 16, col{240, 200, 160})
	im.Polygon([]float64{4, 62, 28, 62, 22, 16, 10, 16}, col{40, 90, 200})
	im.Polygon([]float64{10, 18, 22, 18, 30, 50, 2, 50}, col{200, 30, 30}) // cape
	im.Rect(12, 24, 20, 30, col{250, 220, 40})
	return im
}
