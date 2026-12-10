package main

import "halflifemaps/tools/mapkit"

// Scenery models sample lighting below their origin. On the perimeter that ray can
// miss the scenery-only hillside. Bake the needles themselves, with a moonlit floor
// on the shaded faces. These non-solid trees never enter the player collision hull.
func (g *gen) hillPine(x, y, z, s float64) {
	var branches []string
	g.treeAt(&branches, x, y, z, s, texPineFar, texBarkFar, 5)
	g.bent("func_illusionary", branches, "zhlt_noclip", 1, "_minlight", 0.65)
}

func init() {
	register(feature{
		name:  "hillpines",
		views: []mapkit.View{view("hillpines", -1900, 0, 220, -2600, 700, 300)},
	})
}
