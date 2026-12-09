package main

import (
	"math"

	"halflifemaps/tools/mapkit/paint"
	"halflifemaps/tools/mapkit/textures"
)

// The map's hand-drawn textures. Each tiles seamlessly in 128 px, has its own seeded generator, and gets its
// look from bevelled joints, per-block tone, wear and pores (the way JustinCon's block and plaster walls do).

type col = paint.Col

// ashlar is dressed stone in running bond: 64 x 32 px blocks, a lit top edge and shaded foot on every block,
// veins, pits and a tone of its own for each block.
func ashlar(key string, c0, c1 col) textures.Draw {
	return func() *paint.Canvas {
		r := textures.Seeded("ashlar " + key)
		grain := textures.TileNoise(r, 128, 128, 6, 6, 3)
		vein := textures.TileNoise(r, 128, 128, 1, 7, 2)
		stain := textures.TileNoise(r, 128, 128, 2, 3, 2)
		tone := make([]float64, 8)
		for i := range tone {
			tone[i] = 0.9 + 0.2*r.Float64()
		}
		return textures.Paint(128, 128, func(x, y int) col {
			row := y / 32
			bx := (x + 32*(row%2)) % 128
			lx, ly := bx%64, y%32
			c := textures.Mix(c0, c1, 0.3+0.5*grain.At(x, y)).Scale(tone[row*2+bx/64])
			c = c.Scale(1 - 0.18*math.Max(0, vein.At(x, y)-0.55)*3).Scale(0.92 + 0.12*stain.At(x, y))
			switch {
			case lx == 0 || ly == 0:
				return c.Scale(0.55) // joint
			case lx == 1 || ly == 1:
				c = c.Scale(1.1) // lit edge
			case lx == 63 || ly == 31:
				c = c.Scale(0.85) // shaded edge
			}
			if r.Float64() < 0.025 {
				c = c.Scale(0.78) // pits
			}
			return c
		})
	}
}

// slabs is Venetian paving: grey trachyte slabs of different sizes in rows, thin dark joints, each slab its own
// shade, worn paler in the middle where feet go.
func slabs(key string, c0, c1 col) textures.Draw {
	return func() *paint.Canvas {
		r := textures.Seeded("slabs " + key)
		var id [128][128]int
		next := 0
		for _, h := range [][2]int{{0, 24}, {24, 64}, {64, 96}, {96, 128}} {
			for x := 0; x < 128; {
				w := []int{32, 48, 64}[r.IntN(3)]
				if 128-x-w < 32 && 128-x != w {
					w = 128 - x
				}
				for yy := h[0]; yy < h[1]; yy++ {
					for xx := x; xx < min(x+w, 128); xx++ {
						id[yy][xx] = next
					}
				}
				next++
				x += w
			}
		}
		tone := make([]float64, next)
		for i := range tone {
			tone[i] = r.Float64()
		}
		grain := textures.TileNoise(r, 128, 128, 8, 8, 3)
		wear := textures.TileNoise(r, 128, 128, 3, 3, 2)
		return textures.Paint(128, 128, func(x, y int) col {
			me := id[y][x]
			left, up := id[y][(x+127)%128], id[(y+127)%128][x]
			c := textures.Mix(c0, c1, 0.5*tone[me]+0.3*grain.At(x, y)+0.2*wear.At(x, y))
			switch {
			case me != left || me != up:
				return c.Scale(0.5)
			case id[y][(x+1)%128] != me || id[(y+1)%128][x] != me:
				c = c.Scale(0.88)
			}
			if r.Float64() < 0.03 {
				c = c.Scale(0.8)
			}
			return c
		})
	}
}

// roofTiles is terracotta barrel tiles: curved ribs, each tile its own shade, a dark overlap at every tile's
// lower end and a little moss.
func roofTiles() *paint.Canvas {
	r := textures.Seeded("venice roof tiles")
	moss := textures.TileNoise(r, 128, 128, 3, 3, 3)
	tone := make([]float64, 8*4)
	for i := range tone {
		tone[i] = 0.82 + 0.3*r.Float64()
	}
	return textures.Paint(128, 128, func(x, y int) col {
		col8, row := x/16, y/32
		u := float64(x%16) / 16
		ly := y % 32
		c := textures.Mix(col{150, 62, 36}, col{204, 104, 62}, 0.5+0.5*math.Sin(math.Pi*u)).Scale(tone[row*8+col8])
		c = textures.Mix(c, col{98, 110, 66}, math.Max(0, moss.At(x, y)-0.62)*2.2)
		switch {
		case x%16 == 0 || x%16 == 15:
			return c.Scale(0.55)
		case ly >= 28:
			return c.Scale(0.62 + 0.04*float64(31-ly))
		}
		return c.Scale(0.95 + 0.1*r.Float64())
	})
}

// canalWater is green Venetian lagoon water: darker in the depths, ripples with bright glints on their crests.
func canalWater() *paint.Canvas {
	r := textures.Seeded("venice canal water")
	depth := textures.TileNoise(r, 128, 128, 3, 3, 3)
	ripple := textures.TileNoise(r, 128, 128, 12, 4, 2)
	fine := textures.TileNoise(r, 128, 128, 24, 8, 1)
	return textures.Paint(128, 128, func(x, y int) col {
		c := textures.Mix(col{22, 64, 62}, col{58, 124, 106}, depth.At(x, y))
		crest := math.Max(0, ripple.At(x, y)-0.56) * 4
		c = textures.Mix(c, col{205, 235, 222}, math.Min(crest*crest, 0.45))
		return c.Scale(0.94 + 0.12*fine.At(x, y))
	})
}

// windowGlass is a window pane: dark blue-grey with a pale diagonal reflection (it is drawn translucent in game).
func windowGlass() *paint.Canvas {
	return textures.Paint(32, 32, func(x, y int) col {
		c := textures.Mix(col{40, 62, 84}, col{88, 122, 148}, float64(y)/31)
		if d := (x + y) % 32; d < 4 {
			c = textures.Mix(c, col{190, 214, 230}, 0.35)
		}
		return c
	})
}
