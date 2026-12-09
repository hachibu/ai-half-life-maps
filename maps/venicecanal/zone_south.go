package main

import "halflifemaps/tools/mapkit"

// Zone "south": the row of palazzi along the south bank, mirrored: other buildings open to the public.
func init() {
	mapkit.AddZone(mapkit.Zone{
		Bounds: &[6]float64{-halfX - 2*wallT, -halfY - 2*wallT, -200, halfX + 2*wallT, -quayEdge, lidZ},
		Routes: rowRoutes(-1, "south"),
		Views: []mapkit.View{
			{Name: "alley", Eye: mapkit.V3{500, -320, 70}, Target: mapkit.V3{500, -800, 30}},
			{Name: "lounge", Eye: mapkit.V3{-340, -345, 100}, Target: mapkit.V3{-90, -410, 40}},
			{Name: "cellar", Eye: mapkit.V3{650, -345, 100}, Target: mapkit.V3{900, -400, 20}},
		},
		Build: func(ctx *mapkit.Ctx) { buildRow(ctx, -1) },
	})
}
