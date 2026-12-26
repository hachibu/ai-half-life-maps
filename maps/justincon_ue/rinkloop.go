package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Signs along the stage teleport, rooftop zip line and return path through the blue house.
const (
	texRinkStage = "RINK_STAGE"
	texRinkZip   = "RINK_ZIP"
	texRinkHome  = "RINK_HOME"
)

func loopPlacard(action, destination string, arrow bool) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(256, 64, col{14, 32, 54})
		cyan := col{98, 225, 240}
		im.RectOutline(2, 2, 253, 61, cyan, 2)
		im.Text(128, 16, action, cyan, tx.Bold(15), "mm")
		x := 128.0
		if arrow {
			x = 111
			im.Line([]float64{191, 49, 211, 33, 195, 33}, cyan, 4)
			im.Line([]float64{211, 33, 211, 47}, cyan, 4)
		}
		im.Text(x, 42, destination, col{255, 249, 223}, tx.Bold(23), "mm")
		return im
	}
}

func init() {
	register(feature{
		name: "rink loop signs",
		textures: func(add func(string, tx.Draw)) {
			add(texRinkStage, loopPlacard("TELEPORT TO RINK ROUTE", "JUSTIN'S ROOF", false))
			add(texRinkZip, loopPlacard("JUMP ONTO CABLE", "ZIP TO RINK", false))
			add(texRinkHome, loopPlacard("LAN ENTRANCE", "JUSTIN'S HOUSE", true))
		},
		build: func(g *gen) {
			g.decor = append(g.decor,
				// Beside the stage backdrop, above the teleporter's steps.
				g.sign(texRinkStage, 236, iy0, hf+55, 372, iy0+3, hf+89, "n"),
				// Mounted on the inside of the north boards. The arrow points through the gap.
				g.sign(texRinkHome, -180, 190, 3, -36, 192, 28, "s"),
			)
		},
		views: []mapkit.View{
			view("stageRinkLink", 233, -188, hf+66, 278, -352, hf+60),
			view("roofRinkLink", 384, 1150, roof+65, 384, 846, roof+88),
			view("rinkHouseLink", -94, -34, 64, -64, 192, 27),
		},
	})
}
