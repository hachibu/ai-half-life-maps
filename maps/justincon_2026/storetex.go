package main

import (
	"math/rand/v2"

	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Store interiors, after reference photos of 90s comic shops, video rental stores and taco chains: real-size
// merchandise (a comic about 7 x 10 units, a VHS box 4 x 7.5), shelf edges and price strips, signs painted into
// the walls they hang on (no extra brushes: the map is near its leaf limit), and the era's palettes. Wall-sized
// textures are fitted to one face (g.FitBox); repeating ones are drawn at twice the detail (scale 0.5 or 0.75).

// shade multiplies a colour (k < 1 darkens).
func shade(c col, k float64) col { return col{min(c[0]*k, 255), min(c[1]*k, 255), min(c[2]*k, 255)} }

// pick is a random element.
func pick[T any](r *rand.Rand, xs []T) T { return xs[r.IntN(len(xs))] }

// speckle adds a little per-pixel noise, so flat colours read as a real surface.
func speckle(im *paint.Canvas, r *rand.Rand, amt float64) {
	for y := range im.H {
		for x := range im.W {
			c := im.At(x, y)
			k := 1 + (r.Float64()-0.5)*amt
			im.Set(x, y, col{float64(c.R) * k, float64(c.G) * k, float64(c.B) * k})
		}
	}
}

// ---------------------------------------------------------------- comics

var coverBgs = []col{{200, 35, 35}, {35, 80, 180}, {235, 190, 40}, {50, 150, 70}, {130, 50, 160}, {230, 110, 30}, {25, 25, 35}, {230, 230, 225}, {90, 170, 210}}

// cover is one invented comic in a bag: a title logo band, an issue box, a hero in a pose, a publisher corner box
// and a soft diagonal sheen from the bag.
func cover(im *paint.Canvas, r *rand.Rand, x, y, w, h float64) {
	bg := pick(r, coverBgs)
	im.Rect(x, y, x+w-1, y+h-1, bg)
	for k := 0.0; k < h*0.6; k++ { // a darker sky behind the hero
		im.Line([]float64{x, y + h*0.25 + k, x + w - 1, y + h*0.25 + k}, shade(bg, 1-0.35*k/(h*0.6)), 1)
	}
	logo := pick(r, []col{{255, 220, 40}, {255, 255, 255}, {220, 30, 30}, {30, 30, 30}})
	im.Rect(x+1, y+1, x+w-2, y+h*0.2, shade(bg, 0.6))
	for lx := x + 2; lx < x+w-3; lx += 2 + float64(r.IntN(2)) { // the logo's chunky letters
		im.Rect(lx, y+2, lx+1, y+h*0.2-1, logo)
	}
	im.Rect(x+1, y+1, x+w*0.25, y+h*0.12, col{250, 250, 245}) // publisher box
	hero := pick(r, coverBgs)
	cx, cy := x+w*(0.35+0.3*r.Float64()), y+h*0.55
	im.Ellipse(cx-w*0.1, cy-h*0.2, cx+w*0.1, cy-h*0.08, col{240, 200, 160})
	switch r.IntN(3) {
	case 0: // standing, cape out
		im.Polygon([]float64{cx - w*0.28, y + h - 2, cx + w*0.28, y + h - 2, cx + w*0.1, cy - h*0.08, cx - w*0.1, cy - h*0.08}, shade(hero, 0.7))
		im.Rect(cx-w*0.08, cy-h*0.08, cx+w*0.08, y+h-3, hero)
	case 1: // leaping
		im.Polygon([]float64{cx - w*0.1, cy - h*0.08, cx + w*0.35, cy + h*0.05, cx + w*0.2, cy + h*0.2, cx - w*0.25, cy + h*0.25}, hero)
	default: // a big face
		im.Ellipse(cx-w*0.25, cy-h*0.25, cx+w*0.25, cy+h*0.15, col{230, 190, 150})
		im.Rect(cx-w*0.18, cy-h*0.12, cx+w*0.18, cy-h*0.06, hero) // mask
	}
	for k := range int(w) { // the bag's sheen
		px, py := x+float64(k), y+h*0.3+float64(k)*0.8
		im.Line([]float64{px, py, px, py + 2}, shade(colAt(im, px, py), 1.25), 1)
	}
}

// colAt is the colour of a pixel as a col (black outside the canvas).
func colAt(im *paint.Canvas, x, y float64) col {
	if x < 0 || y < 0 || int(x) >= im.W || int(y) >= im.H {
		return col{}
	}
	c := im.At(int(x), int(y))
	return col{float64(c.R), float64(c.G), float64(c.B)}
}

// comicWall is the new-releases wall racks: four stepped acrylic tiers of bagged comics face out, a price strip
// along each lip. 128 px = 64 units (scale 0.5): a comic is 14 x 20 px.
func comicWall() *paint.Canvas {
	r := tx.Seeded(texComicWall)
	im := paint.NewCanvas(128, 128, col{70, 72, 78})
	for t := range 4 {
		y := float64(t*32) + 4
		for c := range 8 {
			cover(im, r, float64(c*16)+1, y, 14, 21)
		}
		im.Rect(0, y+22, 127, y+26, col{205, 210, 215}) // the shelf lip
		im.Rect(0, y+26, 127, y+27, col{120, 125, 130}) // its shadow
		for c := range 8 {                              // price tags
			im.Rect(float64(c*16)+4, y+23, float64(c*16)+9, y+25, col{255, 240, 120})
		}
	}
	return im
}

// comicSpin is a spinner rack: comics in wire pockets, the wire showing between them.
func comicSpin() *paint.Canvas {
	r := tx.Seeded(texComicSpin)
	im := paint.NewCanvas(64, 128, col{40, 40, 44})
	for t := range 5 {
		y := float64(t*25) + 2
		for c := range 4 {
			cover(im, r, float64(c*16)+1, y, 14, 20)
		}
		im.Line([]float64{0, y + 21, 63, y + 21}, col{170, 170, 175}, 1)
	}
	for x := 0.0; x < 64; x += 16 {
		im.Line([]float64{x, 0, x, 127}, col{170, 170, 175}, 1)
	}
	return im
}

// tradeShelf is the graphic novels: wooden shelves of spines, a face-out book every so often.
func tradeShelf() *paint.Canvas {
	r := tx.Seeded(texTradeShelf)
	im := paint.NewCanvas(128, 128, col{110, 75, 45})
	for t := range 4 {
		y := float64(t * 32)
		x := 1.0
		for x < 126 {
			if r.IntN(9) == 0 && x < 110 {
				cover(im, r, x, y+5, 14, 23)
				x += 15
				continue
			}
			w := float64(2 + r.IntN(3))
			c := pick(r, coverBgs)
			top := y + 4 + float64(r.IntN(5))
			im.Rect(x, top, x+w-1, y+28, c)
			im.Rect(x, top+3, x+w-1, top+5, shade(c, 1.5))
			x += w
		}
		im.Rect(0, y+28, 127, y+31, col{80, 52, 30})
		im.Line([]float64{0, y + 28, 127, y + 28}, col{150, 105, 65}, 1)
	}
	return im
}

// longboxTop is the top of a row of open long boxes: bagged comics on end, tops showing, with taller divider
// cards (A, B, C ...) sticking up.
func longboxTop() *paint.Canvas {
	r := tx.Seeded(texLongboxTop)
	im := paint.NewCanvas(64, 32, col{236, 232, 220})
	for x := 1; x < 63; x++ {
		c := pick(r, coverBgs)
		if x%2 == 0 {
			c = col{245, 245, 240} // the bags' white boards
		}
		im.Line([]float64{float64(x), 3, float64(x), 28}, c, 1)
	}
	for x := 6.0; x < 60; x += 14 {
		im.Rect(x, 0, x+1, 31, col{250, 250, 250})
		im.Rect(x-2, 0, x+3, 4, col{230, 60, 60})
	}
	im.RectOutline(0, 0, 63, 31, col{205, 200, 188}, 2)
	return im
}

// longboxSide is a long box's end and side: corrugated white card, a hand hole, a handwritten label.
func longboxSide() *paint.Canvas {
	im := paint.NewCanvas(64, 16, col{232, 228, 216})
	for x := 0.0; x < 64; x += 3 {
		im.Line([]float64{x, 0, x, 15}, col{220, 216, 204}, 1)
	}
	im.RoundedRect(26, 3, 38, 7, 2, col{60, 55, 50})
	im.Text(32, 12, "X-MEN  AVG", col{40, 40, 90}, tx.Mono(5), "mm")
	return im
}

// displayCase is the glass counter's front: lit shelves of graded comics in slabs and boxed figures behind glass.
func displayCase() *paint.Canvas {
	r := tx.Seeded(texDisplayCase)
	im := paint.NewCanvas(128, 64, col{30, 40, 48})
	for t, y := range []float64{4, 34} {
		im.Rect(0, y+26, 127, y+27, col{200, 220, 230}) // glass shelf
		for x := 4.0; x < 120; x += 18 {
			if (t+int(x/18))%3 == 2 { // a boxed figure
				im.Rect(x, y+4, x+13, y+25, col{30, 60, 150})
				im.Rect(x+3, y+7, x+10, y+22, col{200, 210, 220})
				im.Ellipse(x+4, y+8, x+9, y+12, col{240, 200, 160})
				im.Rect(x+4, y+12, x+9, y+21, pick(r, coverBgs))
				continue
			}
			im.Rect(x, y, x+13, y+25, col{215, 225, 230})  // the slab
			im.Rect(x+1, y+1, x+12, y+5, col{40, 90, 170}) // its grade label
			im.Text(x+10, y+3, "9.8", col{255, 255, 255}, tx.Bold(4), "mm")
			cover(im, r, x+2, y+6, 10, 18)
		}
	}
	for k := range 40 { // reflections on the glass
		x := float64(k * 7 % 128)
		im.Line([]float64{x, 0, x + 18, 63}, col{60, 75, 85}, 1)
	}
	im.Rect(0, 0, 127, 1, col{190, 190, 195})
	return im
}

// slatwall is the wall behind the counter, fitted to it (256 x 128 over 160 x 128 units): grooved panels, two
// hero posters up top, then two rows of action figures on blister cards over the counter.
func slatwall() *paint.Canvas {
	r := tx.Seeded(texSlatwall)
	im := paint.NewCanvas(256, 128, col{225, 222, 215})
	for y := 0.0; y < 128; y += 6 {
		im.Line([]float64{0, y, 255, y}, col{170, 168, 160}, 1)
	}
	for i, p := range []tx.Draw{
		poster("NEON NINJA", "ISSUE #1!", col{40, 10, 60}, col{255, 60, 200}),
		poster("MOONWOLF", "THE HOWL RETURNS", col{20, 20, 50}, col{170, 170, 190}),
	} {
		blit(im, p(), 40+i*140, 4, 0.5)
	}
	for row := range 2 {
		y := 56 + float64(row)*34
		for x := 8.0; x < 240; x += 22 {
			card := pick(r, []col{{200, 30, 30}, {30, 70, 170}, {240, 180, 30}, {40, 40, 45}})
			im.Rect(x, y, x+15, y+28, card)
			im.Rect(x+2, y+3, x+13, y+6, col{255, 255, 255})
			im.Rect(x+3, y+8, x+12, y+26, col{210, 225, 235}) // the blister
			im.Ellipse(x+5, y+9, x+10, y+13, col{240, 200, 160})
			im.Rect(x+5, y+13, x+10, y+24, pick(r, coverBgs))
			im.Line([]float64{x + 7, y - 3, x + 7, y}, col{120, 120, 125}, 1) // the peg
		}
	}
	return im
}

// comicsBack is the back wall over the racks: painted wall, a red NEW RELEASES header band and posters' worth of
// cover art pinned above, fitted to the whole wall (512 x 160 over 416 x 128 units).
func comicsBack() *paint.Canvas {
	im := paint.NewCanvas(512, 160, col{185, 205, 225})
	speckle(im, tx.Seeded(texComicsBack), 0.06)
	// the header over the racks, between x -2480 and -2240 (columns 98 to 394), z 104 to 122 (rows 8 to 30)
	im.Rect(98, 8, 394, 30, col{200, 30, 30})
	im.Rect(98, 8, 394, 10, col{255, 220, 40})
	im.Text(246, 20, "NEW RELEASES  •  NEW ISSUES EVERY WEDNESDAY", col{255, 250, 240}, tx.Bold(11), "mm")
	return im
}

// blit draws src into dst at (x, y), scaled by k (nearest pixel).
func blit(dst, src *paint.Canvas, x, y int, k float64) {
	for sy := range int(float64(src.H) * k) {
		for sx := range int(float64(src.W) * k) {
			c := src.At(int(float64(sx)/k), int(float64(sy)/k))
			dst.Set(x+sx, y+sy, col{float64(c.R), float64(c.G), float64(c.B)})
		}
	}
}

// vct is vinyl floor tile: 12-unit cream and charcoal squares with a little mottling (64 px = 48 units at 0.75).
func vct() *paint.Canvas {
	r := tx.Seeded(texVCT)
	im := paint.NewCanvas(64, 64, col{0, 0, 0})
	for ty := range 4 {
		for tx0 := range 4 {
			c := col{228, 222, 205}
			if (tx0+ty)%2 == 1 {
				c = col{58, 58, 64}
			}
			x, y := float64(tx0*16), float64(ty*16)
			im.Rect(x, y, x+15, y+15, c)
		}
	}
	speckle(im, r, 0.12)
	for k := range 64 {
		im.Set(k, 0, col{150, 145, 135})
		im.Set(0, k, col{150, 145, 135})
	}
	return im
}

// ---------------------------------------------------------------- Rewind Video

var vhsBgs = []col{{20, 20, 25}, {180, 25, 25}, {25, 40, 90}, {230, 230, 225}, {240, 190, 30}, {40, 110, 60}, {90, 30, 110}, {200, 90, 30}}

// vhsBox is one rental box face out: cover art, a title band, the store's red rental sticker.
func vhsBox(im *paint.Canvas, r *rand.Rand, x, y, w, h float64, newRelease bool) {
	bg := pick(r, vhsBgs)
	im.Rect(x, y, x+w-1, y+h-1, bg)
	im.Rect(x+1, y+h*0.08, x+w-2, y+h*0.22, shade(bg, 0.5))
	im.Rect(x+1, y+h*0.11, x+w-2, y+h*0.17, pick(r, []col{{255, 255, 255}, {255, 210, 40}, {230, 40, 40}}))
	switch r.IntN(3) {
	case 0: // two faces
		im.Ellipse(x+w*0.1, y+h*0.32, x+w*0.48, y+h*0.6, col{235, 195, 160})
		im.Ellipse(x+w*0.52, y+h*0.35, x+w*0.9, y+h*0.63, col{215, 170, 135})
	case 1: // an explosion
		im.Ellipse(x+w*0.1, y+h*0.35, x+w*0.9, y+h*0.75, col{250, 150, 40})
		im.Ellipse(x+w*0.3, y+h*0.45, x+w*0.7, y+h*0.65, col{255, 230, 120})
	default: // a silhouette against a sky
		im.Rect(x+1, y+h*0.3, x+w-2, y+h*0.8, shade(pick(r, vhsBgs), 1.1))
		im.Rect(x+w*0.4, y+h*0.45, x+w*0.6, y+h*0.8, col{20, 20, 25})
	}
	im.Rect(x+w*0.55, y+h*0.84, x+w-2, y+h-2, col{210, 30, 30}) // rental sticker
	if newRelease {
		im.Rect(x+1, y+h*0.84, x+w*0.45, y+h-2, col{255, 220, 40})
	}
}

// vhsWall is a wall of rental shelving: a blue category header band with yellow letters, then rows of boxes on
// slanted shelves, fitted to one face. cats are the headers, spread along the band.
func vhsWall(name string, w, h int, cats []string, newRelease bool) tx.Draw {
	return func() *paint.Canvas {
		r := tx.Seeded(name)
		im := paint.NewCanvas(w, h, col{240, 215, 120}) // the yellow wall behind
		const band = 40.0
		im.Rect(0, 0, float64(w-1), band, col{25, 50, 140})
		im.Rect(0, band, float64(w-1), band+3, col{255, 210, 40})
		for i, c := range cats {
			x := (float64(i) + 0.5) * float64(w) / float64(len(cats))
			im.Text(x, band/2, c, col{255, 215, 40}, tx.Bold(26), "mm")
			if i > 0 {
				im.Rect(float64(i)*float64(w)/float64(len(cats))-1, 4, float64(i)*float64(w)/float64(len(cats))+1, band-4, col{255, 210, 40})
			}
		}
		rows := int((float64(h) - band - 6) / 44)
		for row := range rows {
			y := band + 8 + float64(row)*44
			for x := 2.0; x < float64(w)-14; x += 13 {
				vhsBox(im, r, x, y, 11, 34, newRelease && row < 2)
			}
			im.Rect(0, y+34, float64(w-1), y+38, col{200, 200, 205}) // the shelf lip
			im.Rect(0, y+38, float64(w-1), y+40, col{120, 120, 128})
		}
		return im
	}
}

// rewindWall is the shop's butter-yellow walls.
func rewindWall() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{242, 214, 110})
	speckle(im, tx.Seeded(texRewindWall), 0.05)
	return im
}

// rewindCarpet is mottled blue carpet tiles (24 units at 0.75: 32 px each), each laid at a slightly different shade.
func rewindCarpet() *paint.Canvas {
	r := tx.Seeded(texVideoCarpet)
	im := paint.NewCanvas(64, 64, col{0, 0, 0})
	for ty := range 2 {
		for tx0 := range 2 {
			base := shade(col{40, 65, 150}, 0.9+0.2*r.Float64())
			for y := ty * 32; y < ty*32+32; y++ {
				for x := tx0 * 32; x < tx0*32+32; x++ {
					k := 0.75 + 0.5*r.Float64()
					if r.IntN(12) == 0 {
						k = 1.5 // a fleck
					}
					im.Set(x, y, shade(base, k))
				}
			}
		}
	}
	return im
}

// rewindCounterFront is the blue counter: the store's yellow stripe, BE KIND REWIND and the rental deal.
func rewindCounterFront() *paint.Canvas {
	im := paint.NewCanvas(128, 64, col{25, 50, 140})
	im.Rect(0, 6, 127, 10, col{255, 210, 40})
	im.Text(64, 26, "BE KIND REWIND", col{255, 255, 255}, tx.Bold(12), "mm")
	im.Text(64, 46, "RENT 3 FOR $5", col{255, 215, 40}, tx.Bold(10), "mm")
	im.Rect(0, 58, 127, 63, col{15, 30, 80}) // the kick plate
	return im
}

// candyStand is the candy and popcorn stand: boxes of movie candy on wire shelves.
func candyStand() *paint.Canvas {
	r := tx.Seeded(texCandy)
	im := paint.NewCanvas(64, 128, col{190, 190, 195})
	for y := 4.0; y < 120; y += 20 {
		for x := 2.0; x < 60; x += 10 {
			c := pick(r, []col{{220, 30, 40}, {250, 200, 30}, {40, 80, 180}, {90, 50, 30}, {240, 120, 30}, {30, 140, 60}})
			im.Rect(x, y, x+8, y+15, c)
			im.Rect(x+1, y+3, x+7, y+6, col{250, 250, 245})
		}
		im.Line([]float64{0, y + 16, 63, y + 16}, col{120, 120, 125}, 2)
	}
	return im
}

// movieStandee is a cardboard standee for an invented summer blockbuster.
func movieStandee() *paint.Canvas {
	im := paint.NewCanvas(64, 128, col{20, 25, 50})
	for y := range 70 {
		im.Line([]float64{0, float64(y), 63, float64(y)}, col{240 - float64(y), 120 - float64(y)/2, 40}, 1)
	}
	im.Ellipse(8, 60, 56, 90, col{255, 200, 80}) // the explosion behind ...
	im.Ellipse(24, 30, 40, 48, col{230, 190, 150})
	im.Polygon([]float64{16, 110, 48, 110, 42, 48, 22, 48}, col{30, 30, 35}) // ... the hero
	im.Text(32, 12, "MAX VELOCITY", col{255, 255, 255}, tx.Bold(8), "mm")
	im.Text(32, 120, "NOW ON VIDEO", col{255, 215, 40}, tx.Bold(7), "mm")
	return im
}

// gate is a security pedestal at the door: grey plastic with a red light stripe.
func gate() *paint.Canvas {
	im := paint.NewCanvas(16, 64, col{200, 202, 205})
	im.Rect(6, 4, 9, 60, col{210, 40, 40})
	return im
}

// ---------------------------------------------------------------- Taco Tower

// ttWall is the dining room's walls, 90s fast food: a teal wainscot with squiggles below a purple-and-pink rail,
// cream above with thin pastel pinstripes and confetti shapes (circles, triangles, zigzags). Rows are heights:
// row (128 - z) mod 128, so the rail sits at z 36..44.
func ttWall() *paint.Canvas {
	r := tx.Seeded(texTTWall)
	im := paint.NewCanvas(128, 128, col{245, 236, 215})
	for x := 6.0; x < 128; x += 16 { // pinstripes
		im.Line([]float64{x, 16, x, 84}, col{170, 215, 210}, 1)
	}
	for range 18 { // confetti
		x, y := r.Float64()*120+4, r.Float64()*56+22
		c := pick(r, []col{{240, 100, 170}, {60, 180, 180}, {130, 70, 180}, {250, 200, 60}})
		switch r.IntN(3) {
		case 0:
			im.Ellipse(x-2, y-2, x+2, y+2, c)
		case 1:
			im.Polygon([]float64{x - 3, y + 2, x + 3, y + 2, x, y - 3}, c)
		default:
			im.Line([]float64{x - 4, y, x - 2, y - 2, x, y, x + 2, y - 2, x + 4, y}, c, 1)
		}
	}
	im.Rect(0, 8, 127, 15, col{110, 50, 150})   // the purple frieze under the ceiling (z 113..120)
	im.Rect(0, 84, 127, 87, col{240, 100, 170}) // the rail: pink ...
	im.Rect(0, 88, 127, 92, col{110, 50, 150})  // ... and purple
	im.Rect(0, 93, 127, 127, col{60, 170, 170}) // teal wainscot
	for x := 0.0; x < 128; x += 16 {
		im.Line([]float64{x, 108, x + 4, 102, x + 8, 108, x + 12, 102, x + 16, 108}, col{250, 240, 220}, 1)
	}
	im.Rect(0, 0, 127, 7, col{240, 240, 240})
	return im
}

// ttFloor is 12-unit quarry tiles in mixed terracotta, with grout (64 px = 48 units at 0.75).
func ttFloor() *paint.Canvas {
	r := tx.Seeded(texTerracotta)
	im := paint.NewCanvas(64, 64, col{150, 140, 125})
	for y := 0.0; y < 64; y += 16 {
		for x := 0.0; x < 64; x += 16 {
			im.Rect(x+1, y+1, x+15, y+15, shade(col{175, 85, 50}, 0.85+0.3*r.Float64()))
		}
	}
	speckle(im, r, 0.15)
	return im
}

// ttBooth is teal vinyl with purple pinstripes.
func ttBooth() *paint.Canvas {
	im := paint.NewCanvas(32, 32, col{50, 160, 165})
	for y := 2.0; y < 32; y += 8 {
		im.Rect(0, y, 31, y+1, col{120, 60, 160})
	}
	speckle(im, tx.Seeded(texBooth), 0.08)
	return im
}

// ttTable is white laminate with a grey fleck.
func ttTable() *paint.Canvas {
	r := tx.Seeded(texShoptable)
	im := paint.NewCanvas(32, 32, col{238, 236, 230})
	for range 40 {
		im.Set(r.IntN(32), r.IntN(32), col{170, 170, 175})
	}
	return im
}

// ttCounter is the order counter's front: purple with a Memphis pattern of pink squiggles and teal triangles.
func ttCounter() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{100, 45, 140})
	for x := 0.0; x < 64; x += 16 {
		im.Line([]float64{x, 20, x + 4, 14, x + 8, 20, x + 12, 14, x + 16, 20}, col{240, 100, 170}, 2)
		im.Polygon([]float64{x + 2, 46, x + 12, 46, x + 7, 36}, col{60, 190, 190})
	}
	im.Rect(0, 56, 63, 63, col{60, 25, 85})
	return im
}

// ttMenu is the backlit menu board: photo panels of the food over the names and prices.
func ttMenu() *paint.Canvas {
	im := paint.NewCanvas(256, 64, col{20, 15, 35})
	items := []struct {
		name, price string
		kind        int
	}{{"TACO", ".99", 0}, {"SOFT TACO", ".99", 1}, {"BURRITO", "1.29", 2}, {"NACHOS", "1.49", 3}, {"COMBO #1", "3.49", 0}, {"SODA", ".79", 4}}
	for i, it := range items {
		x := 4 + float64(i)*42
		im.Rect(x, 4, x+38, 34, col{250, 235, 200}) // the lit photo panel
		cx := x + 19
		switch it.kind {
		case 0: // a crunchy shell
			im.Chord(cx-14, 8, cx+14, 40, 180, 360, col{235, 180, 60})
			im.Rect(cx-11, 22, cx+11, 25, col{90, 170, 60})
			im.Rect(cx-9, 19, cx+9, 22, col{200, 60, 40})
		case 1: // a soft one
			im.Chord(cx-14, 10, cx+14, 40, 180, 360, col{240, 225, 190})
			im.Rect(cx-11, 22, cx+11, 25, col{90, 170, 60})
		case 2: // a wrapped burrito
			im.RoundedRect(cx-15, 14, cx+15, 28, 6, col{240, 225, 190})
		case 3: // nachos and cheese
			im.Ellipse(cx-15, 14, cx+15, 32, col{240, 190, 50})
			im.Ellipse(cx-8, 16, cx+8, 26, col{255, 210, 60})
		default: // a cup
			im.Polygon([]float64{cx - 8, 10, cx + 8, 10, cx + 6, 32, cx - 6, 32}, col{240, 100, 170})
			im.Rect(cx-8, 18, cx+8, 22, col{60, 180, 180})
		}
		im.Text(cx, 44, it.name, col{255, 255, 255}, tx.Bold(7), "mm")
		im.Text(cx, 55, it.price, col{255, 215, 60}, tx.Bold(9), "mm")
	}
	return im
}

// ttSoda is the self-serve soda fountain: an ice chute, six valves under invented drink labels, the drip tray, a
// cup stack.
func ttSoda() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{70, 72, 78})
	im.Rect(0, 0, 63, 6, col{240, 100, 170})
	for i, c := range []col{{200, 30, 30}, {40, 90, 200}, {250, 160, 30}, {60, 170, 60}, {120, 60, 30}, {230, 230, 60}} {
		x := 2 + float64(i)*10
		im.Rect(x, 10, x+8, 24, c)
		im.Rect(x+3, 24, x+5, 32, col{200, 200, 205})
	}
	im.Rect(2, 40, 61, 44, col{40, 40, 44}) // drip tray
	for k := range 3 {
		im.Polygon([]float64{48 + float64(k), 60 - float64(k*6), 56 - float64(k), 60 - float64(k*6), 55, 54 - float64(k*6), 49, 54 - float64(k*6)}, col{240, 240, 235})
	}
	return im
}

// trashBin is the dining room's bin, its swing flap saying THANK YOU.
func trashBin() *paint.Canvas {
	im := paint.NewCanvas(32, 64, col{110, 45, 140})
	im.Rect(4, 8, 27, 22, col{40, 30, 50})
	im.Text(16, 15, "THANK", col{255, 255, 255}, tx.Bold(6), "mm")
	im.Text(16, 30, "YOU", col{255, 215, 60}, tx.Bold(8), "mm")
	for y := 44.0; y < 64; y += 6 {
		im.Line([]float64{0, y, 31, y}, col{240, 100, 170}, 1)
	}
	return im
}

// storeTextures registers the store interiors' textures.
func storeTextures(add func(string, tx.Draw)) {
	add(texComicWall, comicWall)
	add(texComicSpin, comicSpin)
	add(texTradeShelf, tradeShelf)
	add(texLongboxTop, longboxTop)
	add(texLongbox, longboxSide)
	add(texDisplayCase, displayCase)
	add(texSlatwall, slatwall)
	add(texComicsBack, comicsBack)
	add(texVCT, vct)
	add(texVHSBack, vhsWall(texVHSBack, 512, 256, []string{"ACTION", "COMEDY", "DRAMA"}, false))
	add(texVHSNewWall, vhsWall(texVHSNewWall, 256, 256, []string{"NEW RELEASES"}, true))
	for i, c := range aisleCats {
		add(aisleTex[i], vhsWall(aisleTex[i], 256, 256, []string{c}, false))
	}
	add(texRewindWall, rewindWall)
	add(texRewindBlue, tx.Solid(16, 16, col{25, 50, 140}))
	add(texVideoCarpet, rewindCarpet)
	add(texRewindCounter, rewindCounterFront)
	add(texCandy, candyStand)
	add(texMovieStandee, movieStandee)
	add(texGate, gate)
	add(texTTWall, ttWall)
	add(texTerracotta, ttFloor)
	add(texBooth, ttBooth)
	add(texShoptable, ttTable)
	add(texTTCounter, ttCounter)
	add(texMenuBoard, ttMenu)
	add(texSoda, ttSoda)
	add(texTrashBin, trashBin)
}

// The video store's two aisles, each side its own category.
var (
	aisleCats = []string{"HORROR", "SCI-FI", "FAMILY", "THRILLER"}
	aisleTex  = []string{"AISLE_HORROR", "AISLE_SCIFI", "AISLE_FAMILY", "AISLE_THRILL"}
)

// covers is a row of comics propped up in the shop window.
func covers() *paint.Canvas {
	r := tx.Seeded(texCovers)
	im := paint.NewCanvas(128, 32, col{40, 30, 25})
	for c := range 8 {
		cover(im, r, float64(c*16)+1, 4, 14, 24)
	}
	return im
}
