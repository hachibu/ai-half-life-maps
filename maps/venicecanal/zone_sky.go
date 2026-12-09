package main

import "halflifemaps/tools/mapkit"

// Zone "sky": the lid over the whole map, in sky texture.
func init() {
	mapkit.AddZone(mapkit.Zone{
		Bounds: &[6]float64{-halfX - 2*wallT, -halfY - 2*wallT, lidZ, halfX + 2*wallT, halfY + 2*wallT, lidZ + 32},
		Build: func(ctx *mapkit.Ctx) {
			end := halfX + wallT
			ctx.Brush(box(-end, -halfY-wallT, lidZ, end, halfY+wallT, lidZ+16, "sky"))
		},
	})
}
