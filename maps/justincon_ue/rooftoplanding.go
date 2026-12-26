package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// On the blue side of the eastern bridge, away from the fixed teleport arrival.
const (
	roofCrossbowX  = 616.0
	roofCrossbowY  = 1056.0
	texLandingVent = "ROOF_LOUVER"
)

func landingVentPanel() *paint.Canvas {
	im := paint.NewCanvas(64, 48, col{118, 131, 131})
	im.Rect(0, 0, 63, 3, col{183, 193, 196})
	im.Rect(0, 4, 63, 5, col{80, 91, 98})
	im.RectFillOutline(5, 9, 58, 39, col{48, 57, 62}, col{155, 168, 168}, 1)
	for y := 12.0; y <= 33; y += 7 {
		im.Rect(8, y, 55, y+3, col{108, 122, 124})
		im.Rect(8, y, 55, y, col{166, 180, 180})
	}
	for _, x := range []float64{3, 59} {
		for _, y := range []float64{7, 42} {
			im.Rect(x, y, x+1, y+1, col{62, 70, 72})
		}
	}
	im.Rect(0, 45, 63, 47, col{69, 78, 82})
	return im
}

// A single solid duct provides crouching cover on the bridge side of the pad.
// The north roof loop passes its south face, and the zip line is southwest.
func buildLandingVent(g *gen) {
	const x0, y0, x1, y1, top = 456, 1088, 536, 1152, roof + 48
	sides := mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texNull)}
	for _, face := range []string{"n", "s", "e", "w"} {
		sides = mapkit.SetSide(sides, face, g.FitBox(texLandingVent, face, x0, y0, x1, y1, roof, top))
	}
	g.w = append(g.w, g.box(x0, y0, roof, x1, y1, top, texMetal, sides))
}

func rooftopLandingRoutes() []mapkit.Route {
	return []mapkit.Route{
		{Name: "blue roof landing -> behind vent -> crossbow -> east bridge", FloorZ: roof, Points: []mapkit.V2{
			{384, 1150}, {416, 1184}, {568, 1184}, {roofCrossbowX, 1104}, {roofCrossbowX, roofCrossbowY}, {720, 1056},
		}},
		{Name: "blue roof landing -> park side of vent -> zip line", FloorZ: roof, Points: []mapkit.V2{
			{384, 1150}, {416, 1104}, {416, 1008}, {384, 876},
		}},
	}
}

func init() {
	register(feature{
		name:     "blue roof landing",
		textures: func(add func(string, tx.Draw)) { add(texLandingVent, landingVentPanel) },
		build:    buildLandingVent,
		views:    []mapkit.View{view("blueRoofLanding", 262, 1260, 271, 510, 1090, 165)},
	})
}
