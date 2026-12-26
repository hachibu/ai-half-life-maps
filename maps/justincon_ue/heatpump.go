package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

const pumpPlate = "UE_RETURN"

// Each L shields the roof start from both drops without crossing a bridge.
// The two open sides let the player run straight out. Use world brushes so
// both bullets and the walker's visibility tests see the same cover.
func (g *gen) roofScreens() {
	for _, s := range []float64{-1, 1} {
		for _, r := range [][4]float64{{-1168, 1088, -1088, 1108}, {-1110, 1108, -1088, 1168}} {
			x0, y0, x1, y1 := s*r[0], s*r[1], s*r[2], s*r[3]
			sides := mapkit.Sides{Top: mapkit.T(texRoofsnow)}
			for _, f := range []string{"s", "n", "w", "e"} {
				wide := (f == "s" || f == "n") == (r[2]-r[0] > r[3]-r[1])
				if wide {
					sides = mapkit.SetSide(sides, f, g.FitBox(pumpPlate, f, x0, y0, x1, y1, roof, 240))
				}
			}
			g.w = append(g.w, g.box(min(x0, x1), min(y0, y1), roof, max(x0, x1), max(y0, y1), 240, texMetal, sides))
		}
	}
}

func heatPump() *paint.Canvas {
	im := noiseTex(128, 160, 0.9, 0.25, 0.75, col{90, 117, 122}, col{147, 168, 170})()
	black := col{29, 39, 49}
	rim := col{184, 196, 198}
	im.Rect(4, 9, 123, 155, black)
	im.Rect(6, 11, 121, 153, col{83, 102, 117})
	im.Rect(6, 11, 121, 13, rim)
	im.Ellipse(14, 17, 114, 117, black)
	for j := range 7 {
		a := 2 * math.Pi * float64(j) / 7
		p := []float64{64, 67}
		for _, pt := range [][2]float64{{42, 0}, {45, 0.47}, {18, 0.55}} {
			p = append(p, 64+math.Cos(a+pt[1])*pt[0], 67+math.Sin(a+pt[1])*pt[0])
		}
		im.Polygon(p, col{68, 88, 92})
	}
	for r := 10.0; r < 51; r += 5 {
		im.EllipseOutline(64-r, 67-r, 64+r, 67+r, rim, 1)
	}
	im.Ellipse(54, 57, 74, 77, rim)
	im.Rect(13, 122, 114, 145, black)
	im.Text(64, 133, "COLD AIR", col{239, 192, 93}, tx.Bold(16), "mm")
	for x := 0.0; x < 128; x++ {
		im.Rect(x, 0, x, 5+math.Sin(x/7)+math.Pow(1+math.Cos(x/4), 3), col{226, 241, 254})
	}
	return im
}

func init() {
	register(feature{
		name: "roof return vents", build: (*gen).roofScreens,
		textures: func(add func(string, tx.Draw)) { add(pumpPlate, heatPump) },
		views: []mapkit.View{
			view("arcadeRoofCover", -1255, 1250, 226, -1130, 1100, 185),
			view("rinkRoofCover", 1255, -1250, 226, 1130, -1100, 185),
			view("videoStash", -2010, 579, 63, -1942, 632, 30),
			view("tacoStart", -2390, -590, 65, -2390, -420, 39),
			view("blueRevolver", 346, 915, 65, 271, 1030, 26),
		},
	})
}
