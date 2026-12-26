package main

import (
	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

// streetNames marks the junction of Flint Street and Neiman Road beside Old Ember.
func (g *gen) streetNames() {
	// Two-sided blades follow the streets they name at the western intersection.
	g.decor = append(g.decor,
		g.box(-1179, 103, 110, -1175, 223, 140, texMetal, mapkit.Sides{
			E: g.FitBox("STREETSIGN", "e", -1179, 103, -1175, 223, 110, 140),
			W: g.FitBox("STREETSIGN", "w", -1179, 103, -1175, 223, 110, 140),
		}),
		g.box(-1237, 161, 140, -1117, 165, 170, texMetal, mapkit.Sides{
			N: g.FitBox("NEIMANRD", "n", -1237, 161, -1117, 165, 140, 170),
			S: g.FitBox("NEIMANRD", "s", -1237, 161, -1117, 165, 140, 170),
		}))
}

func init() {
	register(feature{
		name: "street names",
		textures: func(add func(string, tx.Draw)) {
			add("STREETSIGN", plate("FLINT STREET", col{255, 255, 255}, col{30, 110, 60}, 14))
			add("NEIMANRD", plate("NEIMAN ROAD", col{255, 255, 255}, col{30, 110, 60}, 14))
		},
		build: (*gen).streetNames,
		views: []mapkit.View{view("flintNeiman", -1030, 22, 103, -1177, 163, 140)},
	})
}
