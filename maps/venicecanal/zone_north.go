package main

import "halflifemaps/tools/mapkit"

// Zone "north": the row of palazzi along the north bank, the alleys between them and the paving behind.
func init() {
	mapkit.AddZone(mapkit.Zone{
		Bounds: &[6]float64{-halfX - 2*wallT, quayEdge, -200, halfX + 2*wallT, halfY + 2*wallT, lidZ},
		Routes: rowRoutes(1, "north"),
		Views: []mapkit.View{
			{Name: "palazzo", Eye: mapkit.V3{-750, 335, 70}, Target: mapkit.V3{-740, 560, 100}},
			{Name: "open_window", Eye: mapkit.V3{-866, 380, 70}, Target: mapkit.V3{-964, -124, 30}},
			{Name: "dining_room", Eye: mapkit.V3{-870, 340, 100}, Target: mapkit.V3{-740, 410, 28}},
			{Name: "library", Eye: mapkit.V3{650, 345, 100}, Target: mapkit.V3{780, 600, 40}},
			{Name: "roofline", Eye: mapkit.V3{-1200, -140, 560}, Target: mapkit.V3{-650, 520, 520}},
		},
		Build: func(ctx *mapkit.Ctx) { buildRow(ctx, 1) },
	})
}
