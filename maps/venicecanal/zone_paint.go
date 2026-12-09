package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	"halflifemaps/tools/mapkit/textures"
)

// Zone "paint": every texture of the map (no geometry), so the other zones share names without clashing.
const (
	texStone   = "VSTONE"     // pale Istrian stone: railings, bridges, the canal wall
	texPave    = "VPAVE"      // paving of the quays and alleys
	texBed     = "VBED"       // the canal bed
	texWater   = "!VWATER"    // the canal
	texRoof    = "VROOF"      // terracotta roofs
	texWall    = "VWALL"      // plain plaster: alley walls, interiors
	texCeil    = "VCEIL"      // ceilings
	texWood    = "VWOOD"      // gallery floors, bridge roofs, mooring poles
	texIron    = "VIRON"      // lamp posts
	texHull    = "VHULL"      // gondola black lacquer
	texVelvet  = "VVELVET"    // gondola seat
	texOchre   = "VFAC_OCHRE" // facades with windows painted in
	texRose    = "VFAC_ROSE"
	texCream   = "VFAC_CREAM"
	texRust    = "VFAC_RUST"
	texGlass   = "VGLASS"    // window panes
	texDark    = "VDARK"     // the back of a window recess
	texSkyline = "{VSKYLINE" // the far city, a see-through silhouette on the boundary walls
	texSkyFar  = "{VSKYFAR"  // the same, farther and hazier
	texLamp    = "LAMP"      // glowing (textures.Emissive)
)

// facade is a 128 x 128 plaster tile with one window (shutters, stone frame, sill) and a cornice band. The tile
// is one storey: window glass is at u = 42..86 and z = 32..104 above the tile's floor.
func facade(key string, c0, c1 paint.Col) textures.Draw {
	return func() *paint.Canvas {
		r := textures.Seeded("facade " + key)
		grain := textures.TileNoise(r, 128, 128, 4, 4, 3)
		stain := textures.TileNoise(r, 128, 128, 2, 5, 2)
		c := textures.Paint(128, 128, func(x, y int) paint.Col {
			s := textures.Mix(c0, c1, 0.25+0.5*grain.At(x, y)+0.1*r.Float64())
			return s.Scale(0.85 + 0.3*stain.At(x, y)*float64(y)/128)
		})
		stone := paint.Col{214, 208, 190}
		patch := textures.TileNoise(r, 128, 128, 3, 3, 3) // stucco has fallen away: brick shows through
		for y := 30; y < 128; y++ {
			for x := range 128 {
				if patch.At(x, y) > 0.7 {
					b := paint.Col{150, 70, 52}.Scale(0.8 + 0.3*r.Float64())
					if y%8 == 0 || (x+8*(y/8%2))%24 == 0 {
						b = paint.Col{176, 160, 140}
					}
					c.Set(x, y, b)
				}
			}
		}
		c.Rect(0, 0, 127, 8, stone.Scale(0.85)) // cornice
		c.Rect(0, 9, 127, 10, c0.Scale(0.6))
		// a pointed Gothic arch (the commonest Venetian window), stone frame round dark glass
		c.Rect(36, 24, 92, 100, stone)
		c.Polygon([]float64{36, 24, 64, 9, 92, 24}, stone)
		c.Rect(42, 28, 86, 96, paint.Col{28, 36, 48})
		c.Polygon([]float64{42, 28, 64, 15, 86, 28}, paint.Col{52, 66, 84})
		c.Rect(42, 28, 86, 52, paint.Col{52, 66, 84}) // sky in the upper pane
		c.Rect(62, 15, 66, 96, stone)
		c.Rect(42, 58, 86, 61, stone)
		c.Rect(26, 28, 35, 96, paint.Col{58, 96, 70}) // shutters
		c.Rect(93, 28, 102, 96, paint.Col{58, 96, 70})
		for y := 28; y < 96; y += 6 {
			c.Rect(27, float64(y), 34, float64(y), paint.Col{38, 70, 50})
			c.Rect(94, float64(y), 101, float64(y), paint.Col{38, 70, 50})
		}
		c.Rect(32, 100, 96, 106, stone.Scale(0.95)) // sill
		for x := 36; x < 92; x += 5 {               // rain streaks under the sill
			for y := 107; y < 100+int(8+r.Float64()*20); y++ {
				c.Set(x+r.IntN(3), y, textures.Mix(c0, paint.Col{60, 50, 40}, 0.35))
			}
		}
		for _, x := range []float64{10, 118} { // red porphyry roundels, a Venetian touch
			c.Ellipse(x-6, 54, x+6, 66, stone)
			c.Ellipse(x-4, 56, x+4, 64, paint.Col{140, 36, 40})
		}
		return c
	}
}

func velvet() *paint.Canvas {
	r := textures.Seeded("velvet")
	n := textures.TileNoise(r, 32, 32, 4, 4, 2)
	return textures.Paint(32, 32, func(x, y int) paint.Col {
		return textures.Mix(paint.Col{110, 14, 24}, paint.Col{170, 30, 40}, n.At(x, y))
	})
}

func init() {
	mapkit.AddZone(mapkit.Zone{
		Textures: []mapkit.Texture{
			{Name: texStone, Draw: ashlar("venice stone", col{176, 168, 150}, col{226, 218, 198})},
			{Name: texPave, Draw: slabs("venice pave", col{92, 92, 90}, col{148, 146, 138})},
			{Name: texBed, Draw: textures.Concrete("venice bed", paint.Col{40, 52, 44}, paint.Col{78, 92, 76}, 128, 128)},
			{Name: texWater, Draw: canalWater},
			{Name: texRoof, Draw: roofTiles},
			{Name: texWall, Draw: textures.Plaster("venice wall", paint.Col{176, 146, 108}, paint.Col{214, 188, 146}, 128)},
			{Name: texCeil, Draw: textures.Base("CEILING")},
			{Name: texWood, Draw: textures.Wood("venice wood", paint.Col{60, 40, 26}, paint.Col{112, 78, 48}, false, 128, 16)},
			{Name: texIron, Draw: textures.Brushed("venice iron", paint.Col{26, 30, 30}, paint.Col{70, 76, 72}, 128, 64)},
			{Name: texHull, Draw: textures.Flat(32, 2, 0.4, 0.5, paint.Col{10, 10, 12}, paint.Col{44, 44, 52})},
			{Name: texVelvet, Draw: velvet},
			{Name: texOchre, Draw: facade("ochre", paint.Col{196, 150, 80}, paint.Col{226, 184, 108})},
			{Name: texRose, Draw: facade("rose", paint.Col{186, 100, 88}, paint.Col{222, 140, 120})},
			{Name: texCream, Draw: facade("cream", paint.Col{208, 196, 160}, paint.Col{238, 228, 196})},
			{Name: texRust, Draw: facade("rust", paint.Col{150, 74, 52}, paint.Col{190, 106, 72})},
			{Name: texGlass, Draw: windowGlass},
			{Name: texDark, Draw: textures.Solid(16, 16, col{22, 17, 14})},
			{Name: texSkyline, Draw: skyline},
			{Name: texSkyFar, Draw: skylineFar},
			{Name: texLamp, Draw: textures.Base("LAMP")},
			{Name: "sky", Draw: textures.Base("sky")},
		},
	})
}
