package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Rewind Video: a 1990s video rental store next to Elite Comics on the west street (an invented chain). A big
// lit sign, a front of glass, a tape-return slot by the door; inside, blue carpet, walls of VHS boxes with NEW
// RELEASES along one side, two double-sided aisles, a candy and popcorn stand, and the counter with its BE KIND
// REWIND sign. Shelves are single brushes with the boxes painted on: the map is close to its leaf limit.

const (
	rvX0, rvX1 = -2112.0, -1872.0
	rvY0, rvY1 = 200.0, 392.0 // front (street side) and back
	rvH        = 120.0
	rvFacade   = 172.0
	rvDoorX0   = -2000.0
	rvDoorX1   = -1936.0
)

func (g *gen) rewindVideo() {
	const t = 16.0
	wall := func(x0, y0, x1, y1, z0, z1 float64, inner string) string {
		return g.box(x0, y0, z0, x1, y1, z1, texBlock, mapkit.SetSide(mapkit.Sides{}, inner, mapkit.T(texShopwall)))
	}
	// shell: back and side walls, floor, roof, facade over the front
	g.w = append(g.w,
		wall(rvX0, rvY1-t, rvX1, rvY1, 0, rvH, "s"),
		wall(rvX0, rvY0+t, rvX0+t, rvY1-t, 0, rvH, "e"),
		wall(rvX1-t, rvY0+t, rvX1, rvY1-t, 0, rvH, "w"),
		g.box(rvX0+t, rvY0+t, 0, rvX1-t, rvY1-t, 2, texVideoCarpet),
		g.box(rvX0, rvY0, rvH, rvX1, rvY1, rvH+14, texTrim, mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texCeiltile)}),
		g.box(rvX0, rvY0, rvH+14, rvX1, rvY0+t, rvFacade, texBlock),
	)
	// the front: glass either side of the door, a kick plate under it
	const sill, head = 12.0, 100.0
	g.w = append(g.w,
		g.box(rvX0, rvY0, 0, rvX1, rvY0+t, sill, texBlock),
		g.box(rvX0, rvY0, head, rvX1, rvY0+t, rvH, texBlock),
		g.box(rvX0, rvY0, sill, rvX0+12, rvY0+t, head, texBlock),
		g.box(rvX1-12, rvY0, sill, rvX1, rvY0+t, head, texBlock),
		g.box(rvDoorX0-8, rvY0, sill, rvDoorX0, rvY0+t, head, texBlock),
		g.box(rvDoorX1, rvY0, sill, rvDoorX1+8, rvY0+t, head, texBlock),
	)
	g.w = append(g.w, g.box(rvDoorX0, rvY0, 0, rvDoorX1, rvY0+t, sill, texVideoCarpet)) // threshold (the doorway is open)
	for _, w := range [][2]float64{{rvX0 + 12, rvDoorX0 - 8}, {rvDoorX1 + 8, rvX1 - 12}} {
		g.glass = append(g.glass, g.box(w[0], rvY0+6, sill, w[1], rvY0+10, head, "GLASS"))
	}
	g.decor = append(g.decor,
		g.sign(texRewindSign, rvX0+12, rvY0-4, rvH+18, rvX1-12, rvY0, rvFacade-4, "s"),
		g.sign(texReturns, rvDoorX1+14, rvY0-3, 40, rvDoorX1+44, rvY0, 60, "s"),
	)
	g.light((rvX0+rvX1)/2, rvY0-50, 110, [3]int{255, 210, 90}, 140)
	// inside: VHS walls, NEW RELEASES, aisles, candy, the counter
	const x0, x1, y0, y1 = rvX0 + t, rvX1 - t, rvY0 + t, rvY1 - t
	g.w = append(g.w,
		g.box(x0, y1-14, 0, x1, y1, 96, texStep, mapkit.Sides{S: mapkit.T(texVHS)}),                           // back wall of tapes
		g.box(x0, y0+40, 0, x0+14, y1-14, 96, texStep, mapkit.Sides{E: mapkit.T(texVHSNew)}),                  // new releases wall
		g.box(-2040, 262, 0, -2028, 336, 72, texStep, mapkit.Sides{E: mapkit.T(texVHS), W: mapkit.T(texVHS)}), // aisles
		g.box(-1976, 262, 0, -1964, 336, 72, texStep, mapkit.Sides{E: mapkit.T(texVHS), W: mapkit.T(texVHS)}),
		g.box(x1-56, y0+20, 0, x1, y0+46, 40, texStep, mapkit.Sides{S: mapkit.T(texRewindCounter), Top: mapkit.T("COUNTER")}),
		g.box(x1-14, y0+80, 0, x1, y0+130, 64, texMetal, mapkit.Sides{W: mapkit.T(texCandy)}),
	)
	g.decor = append(g.decor,
		g.sign(texNewReleases, x0, y0+60, 98, x0+2, y1-30, 112, "e"),
		g.sign(texKindRewind, x1-52, y0+18, 46, x1-6, y0+20, 60, "s"),
		g.box(x1-40, y0+26, 40, x1-16, y0+42, 52, texCrt),
	)
	for _, x := range []float64{-2050, -1930} {
		g.decor = append(g.decor, g.box(x-30, 280, rvH-3, x+30, 320, rvH, texLamp))
		g.light(x, 300, rvH-24, [3]int{235, 240, 255}, 140)
	}
	g.ammo(-2002, 300, 2)
}

// ---- textures

// vhs is shelves of rental boxes: covers in a grid, a white price sticker on each.
func vhsShelf(name string, header bool) func() *paint.Canvas {
	return func() *paint.Canvas {
		r := tx.Seeded(name)
		im := paint.NewCanvas(64, 64, col{60, 40, 25})
		bgs := []col{{200, 30, 30}, {30, 40, 60}, {240, 200, 40}, {40, 110, 190}, {120, 40, 140}, {20, 20, 20}, {220, 120, 30}}
		for row := range 4 {
			y := float64(row*16) + 1
			for x := 1.0; x < 63; x += 9 {
				c := bgs[r.IntN(len(bgs))]
				im.Rect(x, y, x+7, y+13, c)
				im.Rect(x+1, y+2, x+6, y+4, col{240, 240, 235}) // title band
				if r.IntN(3) == 0 {
					im.Ellipse(x+2, y+6, x+5, y+9, col{240, 200, 160}) // a face on the cover
				}
				if header && row == 0 {
					im.Rect(x, y+11, x+7, y+13, col{255, 220, 40}) // NEW sticker
				}
			}
			im.Rect(0, y+14, 63, y+15, col{90, 60, 35})
		}
		return im
	}
}

func rewindSign() *paint.Canvas {
	im := paint.NewCanvas(256, 64, col{150, 15, 20})
	im.RectOutline(2, 2, 253, 61, col{255, 210, 50}, 4)
	im.RoundedRect(12, 14, 68, 50, 5, col{20, 20, 24}) // a VHS tape for a logo
	im.Ellipse(20, 24, 34, 38, col{230, 230, 230})
	im.Ellipse(46, 24, 60, 38, col{230, 230, 230})
	im.Text(160, 26, "REWIND", col{255, 215, 40}, tx.Bold(26), "mm")
	im.Text(160, 50, "V I D E O", col{255, 255, 255}, tx.Bold(14), "mm")
	return im
}

func smallSign(text string, bg, fg col, size float64) func() *paint.Canvas {
	return func() *paint.Canvas {
		im := paint.NewCanvas(64, 16, bg)
		im.Text(32, 8, text, fg, tx.Bold(size), "mm")
		return im
	}
}

func candyRack() *paint.Canvas {
	im := paint.NewCanvas(32, 64, col{180, 180, 185})
	r := tx.Seeded(texCandy)
	for y := 2.0; y < 62; y += 10 {
		for x := 2.0; x < 30; x += 7 {
			im.Rect(x, y, x+5, y+7, col{float64(100 + r.IntN(155)), float64(40 + r.IntN(180)), float64(40 + r.IntN(180))})
		}
	}
	return im
}

// rewindTextures registers Rewind Video's textures.
func rewindTextures(add func(string, tx.Draw)) {
	add(texBlock, tx.Base("CONCRETE"))
	add(texVideoCarpet, noiseTex(64, 64, 1, 0.3, 0.7, col{30, 50, 120}, col{60, 90, 170}))
	add(texVHS, vhsShelf(texVHS, false))
	add(texVHSNew, vhsShelf(texVHSNew, true))
	add(texRewindSign, rewindSign)
	add(texReturns, smallSign("RETURNS", col{20, 20, 24}, col{255, 210, 40}, 9))
	add(texKindRewind, smallSign("BE KIND REWIND", col{150, 15, 20}, col{255, 255, 255}, 7))
	add(texRewindCounter, smallSign("RENT 3 FOR $5", col{40, 40, 60}, col{255, 215, 40}, 7))
	add(texCandy, candyRack)
}
