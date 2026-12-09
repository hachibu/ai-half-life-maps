package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	"halflifemaps/tools/mapkit/textures"
)

// Zone "paint": every texture of the map (no geometry), so the other zones share names without clashing.
const (
	texStone  = "VSTONE"     // pale Istrian stone: railings, bridges, the canal wall
	texPave   = "VPAVE"      // paving of the quays and alleys
	texBed    = "VBED"       // the canal bed
	texWater  = "!VWATER"    // the canal
	texRoof   = "VROOF"      // terracotta roofs
	texWall   = "VWALL"      // plain plaster: alley walls, interiors
	texCeil   = "VCEIL"      // ceilings
	texWood   = "VWOOD"      // gallery floors, bridge roofs, mooring poles
	texIron   = "VIRON"      // lamp posts
	texHull   = "VHULL"      // gondola black lacquer
	texVelvet = "VVELVET"    // gondola seat
	texOchre  = "VFAC_OCHRE" // facades with windows painted in
	texRose   = "VFAC_ROSE"
	texCream  = "VFAC_CREAM"
	texRust   = "VFAC_RUST"
	texLamp   = "LAMP" // glowing (textures.Emissive)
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
		return c
	}
}

func water() *paint.Canvas {
	r := textures.Seeded("venice water")
	body := textures.TileNoise(r, 128, 128, 4, 4, 3)
	ripple := textures.TileNoise(r, 128, 128, 10, 3, 2)
	return textures.Paint(128, 128, func(x, y int) paint.Col {
		w := textures.Mix(paint.Col{28, 78, 74}, paint.Col{72, 138, 124}, body.At(x, y))
		line := math.Max(0, ripple.At(x, y)-0.55) * 3
		return textures.Mix(w, paint.Col{190, 225, 215}, math.Min(line, 0.6))
	})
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
			{Name: texStone, Draw: textures.Concrete("venice stone", paint.Col{170, 165, 150}, paint.Col{214, 208, 192}, 128, 64)},
			{Name: texPave, Draw: textures.Concrete("venice pave", paint.Col{104, 100, 94}, paint.Col{150, 144, 134}, 128, 32)},
			{Name: texBed, Draw: textures.Concrete("venice bed", paint.Col{40, 52, 44}, paint.Col{78, 92, 76}, 128, 128)},
			{Name: texWater, Draw: water},
			{Name: texRoof, Draw: textures.Bricks("venice roof", paint.Col{150, 66, 38}, paint.Col{196, 100, 60}, paint.Col{110, 70, 50})},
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
			{Name: texLamp, Draw: textures.Base("LAMP")},
			{Name: "sky", Draw: textures.Base("sky")},
		},
	})
}
