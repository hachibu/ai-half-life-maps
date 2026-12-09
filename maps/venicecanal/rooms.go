package main

import (
	"math"

	"halflifemaps/tools/mapkit"
)

// Furnished ground-floor rooms of the enterable palazzi. Everything here is decoration (no collision, in one
// func_illusionary per room): players walk through it, so it can never block a route or a spawn.

// room is a hall's furnishing: it decides what stands in the front hall and under the gallery.
type room string

const (
	roomDining  room = "dining"
	roomLibrary room = "library"
	roomLounge  room = "lounge"
	roomCellar  room = "cellar"
)

// hall places things in one palazzo's ground-floor hall: x across the canal, depth behind the facade (both in
// the building's own terms, so the same code serves the north and the south bank).
type hall struct {
	s     float64
	b     building
	cx    float64
	parts []string
}

func (h *hall) y(depth float64) float64 { return h.s * (quayEdge + depth) }

// box adds a block from (xa, deptha) to (xb, depthb), z0 to z1.
func (h *hall) box(xa, da, xb, db, z0, z1 float64, tex string) {
	h.parts = append(h.parts, box(min(xa, xb), min(h.y(da), h.y(db)), z0, max(xa, xb), max(h.y(da), h.y(db)), z1, tex))
}

// barrel is an eight-sided cask standing at (x, depth), r wide at its belly.
func (h *hall) barrel(x, depth, r, height float64) {
	var pts []mapkit.V3
	for i := range 8 {
		a := math.Pi / 4 * float64(i)
		c, s := math.Cos(a), math.Sin(a)
		pts = append(pts,
			mapkit.V3{x + c*r*0.8, h.y(depth) + s*r*0.8, 0}, mapkit.V3{x + c*r, h.y(depth) + s*r, height / 2},
			mapkit.V3{x + c*r*0.8, h.y(depth) + s*r*0.8, height})
	}
	h.parts = append(h.parts, mk.Hull(pts, texWood, texWood))
	h.box(x-r, depth-1.5, x+r, depth+1.5, height*0.3, height*0.3+2, texIron) // one iron hoop round the belly
}

// table is a table with a top 32 high, four legs and a width x length top.
func (h *hall) table(x, depth, w, l float64) {
	h.box(x-w/2, depth-l/2, x+w/2, depth+l/2, 28, 32, texWood)
	for _, sx := range []float64{-1, 1} {
		for _, sd := range []float64{-1, 1} {
			h.box(x+sx*(w/2-4)-2, depth+sd*(l/2-4)-2, x+sx*(w/2-4)+2, depth+sd*(l/2-4)+2, 0, 28, texWood)
		}
	}
}

// chair is a chair at (x, depth) whose back is on the side given by (bx, bd), one of (+-1, 0) and (0, +-1).
func (h *hall) chair(x, depth, bx, bd float64) {
	h.box(x-8, depth-8, x+8, depth+8, 16, 19, texWood)
	for _, sx := range []float64{-1, 1} {
		for _, sd := range []float64{-1, 1} {
			h.box(x+sx*6-1.5, depth+sd*6-1.5, x+sx*6+1.5, depth+sd*6+1.5, 0, 16, texWood)
		}
	}
	if bx != 0 { // back on the side (bx, 0): thin across x, wide along the depth
		h.box(x+bx*7-1.5, depth-8, x+bx*7+1.5, depth+8, 19, 42, texWood)
	} else {
		h.box(x-8, depth+bd*7-1.5, x+8, depth+bd*7+1.5, 19, 42, texWood)
	}
}

// shelves is a bookcase against a wall: x from xa to xb at depth, rows of books of differing heights.
func (h *hall) shelves(xa, xb, depth, dir, height float64) {
	h.box(xa, depth, xb, depth+dir*18, 0, 3, texWood)
	h.box(xa, depth, xb, depth+dir*2, 0, height, texWood)
	spines := []string{texRust, texVelvet, texCream, texIron, texOchre, texRose}
	for row := range int(height / 24) {
		z := 3 + 24*float64(row)
		h.box(xa, depth, xb, depth+dir*16, z+21, z+24, texWood)
		i := 0
		for x := xa + 4; x+8 < xb; x += 10 {
			h.box(x, depth+dir*3, x+8, depth+dir*13, z+3, z+11+float64(i%3)*3, spines[(i+row)%len(spines)])
			i++
		}
	}
}

// painting hangs a framed picture on the wall at x (a side wall), from depth da to db and z0 to z1; face is +1 or
// -1 for the way the wall faces.
func (h *hall) painting(wallX, face, da, db, z0, z1 float64, tex string) {
	h.box(wallX, da-3, wallX+face*3, db+3, z0-3, z1+3, texWood)
	h.box(wallX, da, wallX+face*4, db, z0, z1, tex)
}

// chandelier hangs an iron cross with four lamps on a chain from the ceiling over (x, depth); the light stands
// under it.
func (h *hall) chandelier(x, depth, ceilZ float64) {
	h.box(x-1.5, depth-1.5, x+1.5, depth+1.5, ceilZ-24, ceilZ, texIron)
	h.box(x-26, depth-1.5, x+26, depth+1.5, ceilZ-28, ceilZ-24, texIron)
	h.box(x-1.5, depth-26, x+1.5, depth+26, ceilZ-28, ceilZ-24, texIron)
	for _, p := range [][2]float64{{-26, 0}, {26, 0}, {0, -26}, {0, 26}} {
		h.box(x+p[0]-4, depth+p[1]-4, x+p[0]+4, depth+p[1]+4, ceilZ-40, ceilZ-28, texLamp)
	}
}

// furnishHall dresses the ground floor of a palazzo (hall 16 to 320 deep, ceiling 192, a gallery over the back
// 120 units at z 80): a rug, a chandelier, pictures on both walls, and the furniture of its room.
func furnishHall(ctx *mapkit.Ctx, s float64, b building) {
	h := &hall{s: s, b: b, cx: (b.x0 + b.x1) / 2}
	const ceilZ = 192.0
	cx := h.cx
	h.box(cx-72, 40, cx+72, 190, 0, 2, texVelvet) // the rug
	h.chandelier(cx, 100, ceilZ)
	h.painting(b.x0+16, 1, 92, 146, 108, 156, texCream)
	h.painting(b.x1-16, -1, 92, 146, 108, 156, texRose)
	switch b.room {
	case roomDining:
		h.dining(cx)
	case roomLibrary:
		h.library(cx)
	case roomLounge:
		h.lounge(cx)
	case roomCellar:
		h.cellar(cx)
	}
	ctx.BrushEntity("func_illusionary", h.parts, "zhlt_noclip", "1")
}

func (h *hall) dining(cx float64) {
	h.table(cx+10, 110, 56, 112)
	h.chair(cx-30, 85, -1, 0)
	h.chair(cx-30, 135, -1, 0)
	h.chair(cx+50, 85, 1, 0)
	h.chair(cx+50, 135, 1, 0)
	h.chair(cx+10, 52, 0, -1)
	h.chair(cx+10, 168, 0, 1)
	h.box(h.b.x1-16-24, 200, h.b.x1-16, 296, 0, 36, texWood) // a sideboard under the gallery
	h.box(h.b.x1-16-26, 198, h.b.x1-16, 298, 36, 39, texStone)
	h.box(cx+10-5, 106, cx+10+5, 116, 32, 46, texRose) // a vase
	h.box(h.b.x1-16-18, 240, h.b.x1-16-10, 250, 39, 55, texRust)
}

func (h *hall) library(cx float64) {
	h.shelves(h.b.x0+80, h.b.x1-16, 319, -1, 72) // under the gallery, against the back wall
	// two armchairs and a reading table on the rug
	h.table(cx+10, 100, 36, 36)
	h.box(cx-44, 78, cx-12, 108, 0, 18, texVelvet)
	h.box(cx-44, 78, cx-36, 108, 18, 44, texVelvet)
	h.box(cx+32, 92, cx+64, 122, 0, 18, texVelvet)
	h.box(cx+56, 92, cx+64, 122, 18, 44, texVelvet)
	h.box(cx+4, 94, cx+16, 106, 32, 40, texCream) // an open book
}

func (h *hall) lounge(cx float64) {
	x1 := h.b.x1 - 16
	// a fireplace in the right wall
	h.box(x1-22, 80, x1, 150, 0, 78, texStone)
	h.box(x1-22, 96, x1-21, 134, 4, 50, texDark)
	h.box(x1-24, 106, x1-21, 124, 4, 16, texLamp)
	h.box(x1-26, 74, x1, 156, 78, 84, texStone)
	// a sofa facing it and a low table between
	h.box(cx-30, 70, cx+2, 160, 0, 16, texVelvet)
	h.box(cx-30, 70, cx-22, 160, 16, 40, texVelvet)
	h.box(cx-30, 66, cx+2, 70, 0, 26, texVelvet)
	h.box(cx-30, 160, cx+2, 164, 0, 26, texVelvet)
	h.table(cx+40, 115, 24, 44)
	h.box(cx+40-3, 109, cx+40+3, 115, 32, 44, texLamp) // a lamp left on
	h.box(cx-60, 250, cx+60, 270, 0, 28, texWood)      // a long chest under the gallery
	h.box(cx-60, 250, cx+60, 270, 28, 31, texStone)
}

func (h *hall) cellar(cx float64) {
	x0, x1 := h.b.x0+16, h.b.x1-16
	for i := range 7 {
		h.barrel(x1-22, 60+float64(i)*40, 18, 40)
	}
	h.barrel(cx+20, 290, 20, 44)
	h.barrel(cx+64, 290, 20, 44)
	h.barrel(cx-20, 290, 20, 44)
	h.box(x0+60, 232, x0+150, 246, 0, 28, texWood) // a trestle and a plank
	h.box(x0+60, 232, x0+150, 246, 28, 31, texWood)
	h.table(cx+10, 100, 40, 80)
}
