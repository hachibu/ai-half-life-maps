package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Rewind Video: a 1990s video rental store next to Elite Comics on the west street (an invented chain). A big
// lit sign, a front of glass, a tape-return slot by the door; inside, blue carpet, walls of VHS boxes with NEW
// RELEASES along one side, two double-sided aisles, a candy and popcorn stand, and the counter with its BE KIND
// REWIND sign. Shelves are single brushes with the boxes painted on (storetex.go): the map is close to its leaf
// limit.

const (
	rvX0, rvX1         = -2112.0, -1872.0
	rvY0, rvY1         = 200.0, 552.0     // front (street side) and back
	rvBackX0, rvBackX1 = -2040.0, -1976.0 // the back door, 64 wide, in the back wall
	rvH                = 120.0
	rvFacade           = 172.0
	rvDoorX0           = -2000.0
	rvDoorX1           = -1936.0
)

func (g *gen) rewindVideo() {
	const t = 16.0
	wall := func(x0, y0, x1, y1, z0 float64, inner string) string { // up to the roof
		return g.box(x0, y0, z0, x1, y1, rvH, texBlock, mapkit.SetSide(mapkit.Sides{}, inner, mapkit.T(texRewindWall)))
	}
	// shell: back and side walls, floor, roof, facade over the front
	g.w = append(g.w,
		wall(rvX0, rvY1-t, rvBackX0, rvY1, 0, "s"), // the back wall, with a back door out to the yard
		wall(rvBackX1, rvY1-t, rvX1, rvY1, 0, "s"),
		wall(rvBackX0, rvY1-t, rvBackX1, rvY1, 96, "s"),
		wall(rvX0, rvY0+t, rvX0+t, rvY1-t, 0, "e"),
		// the east wall, with the curtained doorway to the back room (backRoom, fun.go)
		wall(rvX1-t, rvY0+t, rvX1, brDoorY0, 0, "w"),
		wall(rvX1-t, brDoorY1, rvX1, rvY1-t, 0, "w"),
		wall(rvX1-t, brDoorY0, rvX1, brDoorY1, brDoorH, "w"),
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
		g.shopWindow("rewind", g.box(w[0], rvY0+6, sill, w[1], rvY0+10, head, "GLASS"))
	}
	g.decor = append(g.decor,
		g.sign(texRewindSign, rvX0+12, rvY0-4, rvH+18, rvX1-12, rvY0, rvFacade-4, "s"),
		g.sign(texReturns, rvDoorX1+14, rvY0-3, 40, rvDoorX1+44, rvY0, 60, "s"),
	)
	g.light((rvX0+rvX1)/2, rvY0-50, 110, [3]int{255, 210, 90}, 140)
	// inside: shelving walls of boxes face out under category headers (each fitted to its face), NEW RELEASES
	// down the west wall, two aisles, the candy stand, the blue counter, security gates and a standee
	const x0, x1, y0, y1 = rvX0 + t, rvX1 - t, rvY0 + t, rvY1 - t
	aisle := func(ax float64, e, w string) string { // one double-sided shelf in the middle: 90+ units of walkway each side
		return g.box(ax-4, 380, 0, ax+4, 500, 72, texRewindBlue, mapkit.Sides{
			E: g.FitBox(e, "e", ax-4, 380, ax+4, 500, 0, 72), W: g.FitBox(w, "w", ax-4, 380, ax+4, 500, 0, 72),
		})
	}
	g.w = append(g.w,
		g.box(x0, y1-14, 0, rvBackX0, y1, 96, texStep, mapkit.Sides{S: g.FitBox(texVHSBack, "s", x0, y1-14, rvBackX0, y1, 0, 96)}),
		g.box(rvBackX1, y1-14, 0, x1, y1, 96, texStep, mapkit.Sides{S: g.FitBox(texVHSBack, "s", rvBackX1, y1-14, x1, y1, 0, 96)}),
		g.box(x0, y0+40, 0, x0+14, y1-14, 96, texStep, mapkit.Sides{E: g.FitBox(texVHSNewWall, "e", x0, y0+40, x0+14, y1-14, 0, 96)}),
		aisle(-1984, aisleTex[0], aisleTex[1]),
		g.box(x1-56, y0+20, 0, x1, y0+46, 40, texRewindBlue, mapkit.Sides{N: g.FitBox(texRewindCounter, "n", x1-56, y0+20, x1, y0+46, 0, 40), Top: mapkit.T("COUNTER")}),
		g.box(x1-14, y0+98, 0, x1, y0+144, 64, texMetal, mapkit.Sides{W: g.FitBox(texCandy, "w", x1-14, y0+98, x1, y0+144, 0, 64)}),
	)
	g.decor = append(g.decor,
		g.box(x1-40, y0+26, 40, x1-16, y0+42, 52, texCrt),
		g.Sign(texGate, rvDoorX0-6, y0+8, 0, rvDoorX0-2, y0+20, 56, "e", texGate),
		g.Sign(texGate, rvDoorX1+2, y0+8, 0, rvDoorX1+6, y0+20, 56, "w", texGate),
		g.sign(texMovieStandee, x0+20, y0+6, 0, x0+22, y0+34, 64, "e"),
	)
	for _, y := range []float64{300, 460} {
		for _, x := range []float64{-2050, -1930} {
			g.decor = append(g.decor, g.box(x-30, y-20, rvH-3, x+30, y+20, rvH, texLamp))
			g.light(x, y, rvH-24, [3]int{235, 240, 255}, 140)
		}
	}
	// the back door's frame, outside
	g.decor = append(g.decor,
		g.box(rvBackX0-4, rvY1, 0, rvBackX0, rvY1+4, 100, texBlock),
		g.box(rvBackX1, rvY1, 0, rvBackX1+4, rvY1+4, 100, texBlock),
		g.box(rvBackX0-4, rvY1, 96, rvBackX1+4, rvY1+4, 100, texBlock))
	g.ammo(-2002, 300, 2)
}

// ---- textures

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

// rewindTextures registers Rewind Video's textures.
func rewindTextures(add func(string, tx.Draw)) {
	add(texBlock, tx.Base("CONCRETE"))
	add(texRewindSign, rewindSign)
	add(texReturns, smallSign("RETURNS", col{20, 20, 24}, col{255, 210, 40}, 9))
}
