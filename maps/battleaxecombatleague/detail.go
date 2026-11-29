package main

import (
	"math"

	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Detailed surfaces for the places players walk and fight: drawn at about one texel per unit (see the scale
// table in main.go), each with its own random generator so redrawing one never changes another.

// arenaFloor is the sealed dark concrete around the cage: soft polish, scuffs, seams every 128 px and the odd
// strip of gaffer tape.
func arenaFloor() *paint.Canvas {
	r := tx.Seeded("arenafloor")
	polish := tx.TileNoise(r, 256, 256, 3, 3, 4)
	scuff := tx.TileNoise(r, 256, 256, 24, 6, 2)
	return tx.Paint(256, 256, func(x, y int) paint.Col {
		c := tx.Mix(col{30, 32, 36}, col{60, 62, 68}, 0.55*polish.At(x, y)+0.2*r.Float64()+0.25*tx.Smooth(0.55, 0.8, scuff.At(x, y)))
		switch {
		case x%128 < 2 || y%128 < 2:
			c = c.Scale(0.55)
		case x%128 == 2 || y%128 == 2:
			c = c.Scale(1.15)
		case y >= 60 && y < 66 && x >= 150 && x < 196: // gaffer tape mark
			c = col{150, 40, 46}
		}
		return c
	})
}

// risers is the poured concrete of the stand risers and aisles: form-board lines every 16 px, stains, aggregate.
func risers() *paint.Canvas {
	r := tx.Seeded("risers")
	stain := tx.TileNoise(r, 128, 128, 3, 2, 4)
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		c := tx.Mix(col{70, 72, 78}, col{104, 106, 112}, 0.55*stain.At(x, y)+0.3*r.Float64()+0.15)
		if y%16 == 0 {
			c = c.Scale(0.85)
		}
		if r.Float64() < 0.03 {
			c = c.Scale(0.8)
		}
		return c
	})
}

// seats are rows of dark folding seats seen from above and the front: a seat back and pan every 32 px across,
// a row every 64 px (drawn for scale 2).
func seats() *paint.Canvas {
	r := tx.Seeded("seats")
	wear := tx.TileNoise(r, 128, 128, 4, 4, 2)
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		c := tx.Mix(col{40, 42, 48}, col{62, 64, 72}, 0.5*wear.At(x, y)+0.2*r.Float64())
		sx, sy := x%32, y%64
		switch {
		case sx < 3: // gap between seats
			c = col{22, 23, 27}
		case sy < 14: // seat back, lit along its top
			c = c.Scale(1.25 - 0.02*float64(sy))
		case sy < 16:
			c = c.Scale(0.5)
		case sy < 40: // seat pan
			c = c.Scale(0.95)
		default: // the tread behind
			c = tx.Mix(col{50, 52, 58}, col{70, 72, 78}, wear.At(x, y))
		}
		return c
	})
}

// stage is the black stage deck: painted plywood sheets with seams and screw rows, scuffed lighter where walked.
func stage() *paint.Canvas {
	r := tx.Seeded("stage")
	scuff := tx.TileNoise(r, 128, 128, 3, 3, 3)
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		c := tx.Mix(col{12, 12, 14}, col{40, 40, 46}, 0.45*scuff.At(x, y)+0.2*r.Float64())
		switch {
		case x%64 == 0 || y%128 == 0:
			c = col{4, 4, 5}
		case (x%64 == 4 || x%64 == 60) && y%16 == 8:
			c = col{70, 70, 76}
		}
		return c
	})
}

// vinyl is padded black vinyl: stitched panels every panel px with a soft sheen across each panel.
func vinyl(key string, n, panel int) tx.Draw {
	return func() *paint.Canvas {
		r := tx.Seeded("vinyl " + key)
		crease := tx.TileNoise(r, n, n, 4, 4, 2)
		return tx.Paint(n, n, func(x, y int) paint.Col {
			py := float64(y%panel) / float64(panel)
			puff := math.Sin(math.Pi * py) // the padding bulges between stitch lines
			c := tx.Mix(col{10, 10, 12}, col{44, 44, 50}, 0.25+0.45*puff+0.2*crease.At(x, y)+0.1*r.Float64())
			if y%panel < 1 {
				c = col{5, 5, 6}
			} else if y%panel == 2 && x%4 < 2 { // stitching
				c = col{60, 60, 66}
			}
			return c
		})
	}
}

// houseLamp is a roof house-light fixture switched off: a dark housing with dim grey lenses.
func houseLamp() *paint.Canvas {
	return tx.Paint(32, 32, func(x, y int) paint.Col {
		if x%8 > 1 && y > 4 && y < 28 {
			return col{48, 50, 56}
		}
		return col{22, 23, 26}
	})
}
