package main

import (
	"strings"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

var porchOwners = []struct{ house, owner string }{
	{"N0", "Raymond"}, {"N1", "Greg"}, {"N2", "Justin"}, {"E", "Brent"}, {"S0", "Duncan"}, {"S1", "Andy"},
}

func housePlaque(owner string) tx.Draw {
	return func() *paint.Canvas {
		im := noiseTex(192, 48, 1.2, 0.25, 0.75, col{24, 49, 45}, col{36, 63, 57})()
		gold := col{207, 174, 109}
		im.RectOutline(3, 3, 188, 44, gold, 2)
		for _, x := range []float64{10, 181} {
			im.Ellipse(x-2, 22, x+2, 26, gold)
		}
		im.Text(96, 24, strings.ToUpper(owner)+"'S HOUSE", col{255, 239, 202}, tx.Bold(19), "mm")
		return im
	}
}

func init() {
	register(feature{
		name: "porch names",
		textures: func(add func(string, tx.Draw)) {
			for _, s := range porchOwners {
				add("PORCH_"+s.house, housePlaque(s.owner))
			}
		},
		build: func(g *gen) {
			var plaques []string
			for _, s := range porchOwners {
				k := houseKit{g, houseNamed(s.house)}
				k.s("PORCH_"+s.house, -52, -278, 103, 52, -273, 127, "s", &plaques, texTrim)
			}
			for _, group := range mapkit.Chunks(plaques, 1024) {
				g.bent("func_illusionary", group, "zhlt_noclip", 1)
			}
		},
		views: []mapkit.View{view("justinsPorch", 376, 590, 69, 384, 779, 111), view("brentsPorch", 1037, 25, 68, 1227, 0, 109)},
	})
}
