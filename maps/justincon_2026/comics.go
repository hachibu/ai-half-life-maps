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
	shopX0, shopX1 = -2560.0, -2144.0
	shopY0, shopY1 = 200.0, 392.0 // front (street side) and back
	shopH          = 128.0        // ceiling; the roof slab is shopH..shopH+16, the facade rises to shopFacade
	shopFacade     = 184.0
	shopDoorX0     = -2380.0
	shopDoorX1     = -2316.0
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
	brick := func(x0, y0, z0, x1, y1, z1 float64, inner string) string {
		return g.box(x0, y0, z0, x1, y1, z1, "BRICK", mapkit.SetSide(in, inner, mapkit.T(texShopwall)))
	}
	g.w = append(g.w,
		brick(shopX0, shopY1-t, 0, shopX1, shopY1, shopH, "s"),        // back
		brick(shopX0, shopY0+t, 0, shopX0+t, shopY1-t, shopH, "e"),    // west
		brick(shopX1-t, shopY0+t, 0, shopX1, shopY1-t, shopH, "w"),    // east
		g.box(shopX0+t, shopY0+t, 0, shopX1-t, shopY1-t, 2, texCheck), // floor
		g.box(shopX0, shopY0, shopH, shopX1, shopY1, shopH+16, texTrim,
			mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texCeiltile)}), // roof
		g.box(shopX0, shopY0, shopH+16, shopX1, shopY0+t, shopFacade, "BRICK"), // facade over the storefront
	)
	// fluorescent panels and their light
	for _, x := range []float64{-2480, -2352, -2224} {
		g.decor = append(g.decor, g.box(x-40, 270, shopH-3, x+40, 322, shopH, texLamp))
		g.light(x, 296, shopH-24, [3]int{235, 245, 255}, 150)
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
		g.glass = append(g.glass, g.box(w[0], y0+6, sill, w[1], y0+10, head, "GLASS"))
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
	// new releases: wall racks along the back and west walls, a header sign over the back one
	for _, r := range [][2]float64{{x0 + 8, -2368}, {-2352, x1 - 8}} {
		g.w = append(g.w, g.box(r[0], y1-16, 0, r[1], y1, 100, texStep, mapkit.Sides{S: mapkit.T(texComicRack)}))
	}
	g.w = append(g.w, g.box(x0, y0+64, 0, x0+16, y1-24, 100, texStep, mapkit.Sides{E: mapkit.T(texComicRack)}))
	g.decor = append(g.decor, g.sign(texNewReleases, -2480, y1-4, 104, -2240, y1, 122, "s"))
	// two spinner racks
	for _, c := range [][2]float64{{-2500, 255}, {-2200, 335}} {
		g.w = append(g.w, g.cyl(c[0], c[1], 14, 0, 74, texComicRack))
		g.decor = append(g.decor, g.cyl(c[0], c[1], 15, 74, 78, texMetal))
	}
	// back-issue bins: two tables of long white boxes
	for _, t := range [][2]float64{{-2420, 300}, {-2290, 300}} {
		g.w = append(g.w, g.box(t[0]-36, t[1]-20, 0, t[0]+36, t[1]+20, 30, texStep))
		for _, dy := range []float64{-14, 0, 14} {
			g.decor = append(g.decor, g.box(t[0]-32, t[1]+dy-6, 30, t[0]+32, t[1]+dy+6, 42, texLongbox))
		}
	}
	// the counter by the door, glass-fronted, with the register
	const cy = 270.0
	g.w = append(g.w, g.box(x1-90, cy, 0, x1, cy+30, 40, texStep, mapkit.Sides{S: mapkit.T("GLASS"), Top: mapkit.T("COUNTER")}))
	g.decor = append(g.decor, g.box(x1-60, cy+8, 40, x1-34, cy+24, 54, texCrt),
		g.sign(texCovers, x1-88, cy-1, 6, x1-2, cy, 34, "s"))
	// posters and the standee
	for _, p := range []struct {
		tex     string
		x, y    float64
		face    string
		w, h, z float64
	}{
		{texPosterGlacier, x0, 250, "e", 48, 72, 30},
		{texPosterNinja, x1, 330, "w", 48, 72, 40},
		{texPosterMoon, x1, 250, "w", 48, 72, 40},
	} {
		if p.face == "e" {
			g.decor = append(g.decor, g.sign(p.tex, p.x, p.y-p.w/2, p.z, p.x+2, p.y+p.w/2, p.z+p.h, "e"))
		} else {
			g.decor = append(g.decor, g.sign(p.tex, p.x-2, p.y-p.w/2, p.z, p.x, p.y+p.w/2, p.z+p.h, "w"))
		}
	}
	g.decor = append(g.decor, g.sign(texStandee, -2420, y0+40, 0, -2380, y0+42, 78, "s"))
	// a spawn and some ammo by the bins
	g.spawn(-2350, 250, 2)
	g.ammo(-2300, 340, 2)
}

// ---- textures

// shopAndHomeTextures registers the comic shop's and the upstairs bedrooms' textures.
func shopAndHomeTextures(add func(string, tx.Draw)) {
	tacoTextures(add)
	planeTextures(add)
	rewindTextures(add)
	add(texPicture, picture)
	add(texOven, oven)
	add(texShelf, shelf)
	add(texStove, stove)
	add(texSink, sink)
	add(texQuilt, quilt)
	add(texShopwall, noiseTex(64, 64, 2, 0.12, 0.88, col{150, 175, 200}, col{185, 205, 225}))
	add(texCheck, checker)
	add(texEliteSign, eliteSign)
	add(texOpenSign, openSign)
	add(texAwning, awning)
	add(texCovers, covers)
	add(texComicRack, comicRack)
	add(texNewReleases, newReleases)
	add(texLongbox, longbox)
	add(texPosterGlacier, poster("CAPT. GLACIER", "COLD JUSTICE!", col{30, 90, 170}, col{200, 230, 250}))
	add(texPosterNinja, poster("NEON NINJA", "ISSUE #1!", col{40, 10, 60}, col{255, 60, 200}))
	add(texPosterMoon, poster("MOONWOLF", "THE HOWL RETURNS", col{20, 20, 50}, col{170, 170, 190}))
	add(texStandee, standee)
	add(texBooks, books)
	add(texRug, rug)
}

func shopTex(name string, w, h int, bg col) (*paint.Canvas, func() float64) {
	r := tx.Seeded(name)
	return paint.NewCanvas(w, h, bg), r.Float64
}

// comicCover draws a small invented cover at (x, y), w x h.
func comicCover(im *paint.Canvas, rnd func() float64, x, y, w, h float64) {
	bgs := []col{{220, 40, 40}, {40, 90, 200}, {250, 200, 40}, {60, 170, 80}, {150, 60, 180}, {240, 120, 30}, {30, 30, 40}}
	bg := bgs[int(rnd()*float64(len(bgs)))]
	im.Rect(x, y, x+w-1, y+h-1, bg)
	im.Rect(x, y, x+w-1, y+h*0.18, col{245, 240, 230})     // title band
	im.Rect(x+2, y+1, x+w*0.7, y+h*0.12, col{200, 30, 30}) // logo
	cx, cy := x+w/2, y+h*0.6
	im.Ellipse(cx-w*0.22, cy-h*0.28, cx+w*0.22, cy-h*0.08, col{240, 200, 160}) // a hero: head ...
	im.Polygon([]float64{cx - w*0.3, y + h - 2, cx + w*0.3, y + h - 2, cx + w*0.15, cy - h*0.08, cx - w*0.15, cy - h*0.08},
		bgs[int(rnd()*float64(len(bgs)))]) // ... and a caped body
}

func comicRack() *paint.Canvas {
	im, rnd := shopTex(texComicRack, 64, 64, col{90, 60, 35})
	for row := range 3 {
		for c := range 4 {
			comicCover(im, rnd, float64(c*16)+1, float64(row*21)+1, 14, 19)
		}
	}
	return im
}

func covers() *paint.Canvas {
	im, rnd := shopTex(texCovers, 128, 32, col{40, 30, 25})
	for c := range 8 {
		comicCover(im, rnd, float64(c*16)+1, 4, 14, 24)
	}
	return im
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

func newReleases() *paint.Canvas {
	im := paint.NewCanvas(256, 32, col{200, 30, 30})
	im.Text(128, 16, "NEW RELEASES", col{255, 250, 240}, tx.Bold(20), "mm")
	return im
}

func awning() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{200, 30, 35})
	for x := 8.0; x < 64; x += 16 {
		im.Rect(x, 0, x+7, 63, col{240, 236, 226})
	}
	return im
}

func checker() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{235, 232, 225})
	for y := range 2 {
		for x := range 2 {
			if (x+y)%2 == 1 {
				im.Rect(float64(x*32), float64(y*32), float64(x*32+31), float64(y*32+31), col{30, 30, 34})
			}
		}
	}
	return im
}

func longbox() *paint.Canvas {
	im := paint.NewCanvas(64, 16, col{236, 232, 220})
	im.Rect(0, 0, 63, 2, col{200, 196, 184})
	im.Text(32, 9, "BACK ISSUES  A-M", col{40, 40, 40}, tx.Mono(6), "mm")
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
