package main

import (
	"slices"
	"testing"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
)

// Check both halves of each breakable pane from outside the wall to just inside
// it. Opaque wall, trim, signs and furnishings must leave the openings clear.
func TestHouseWindowSightlines(t *testing.T) {
	sizes := make(map[string][2]int)
	for _, texture := range textureList() {
		sizes[texture.Name] = [2]int{64, 64}
	}
	for _, h := range layout.Houses {
		t.Run(h.Name, func(t *testing.T) {
			g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
			g.house(h)
			g.entranceSigns()
			solids := slices.Concat(g.w, g.decor)
			for _, pane := range g.glass {
				lo, hi := mapkit.BrushBBox(pane)
				along, across := 0, 1
				if hi[0]-lo[0] < hi[1]-lo[1] {
					along, across = across, along
				}
				for _, f := range []float64{0.25, 0.75} {
					u := lo[along] + f*(hi[along]-lo[along])
					z := lo[2] + 0.7*(hi[2]-lo[2])
					for _, brush := range solids {
						a, b := mapkit.BrushBBox(brush)
						if a[along] < u && u < b[along] && a[2] < z && z < b[2] &&
							a[across] < hi[across]+24 && b[across] > lo[across]-24 {
							t.Errorf("opaque brush %v..%v masks window %v..%v", a, b, lo, hi)
						}
					}
				}
			}
		})
	}
}

// The bay is drawn as an opaque studio model. A pane-coloured triangle here
// would cover the real breakable brush, even after the player shoots the glass.
func TestTudorBayHasNoOpaqueGlazing(t *testing.T) {
	for _, key := range []string{"tu", "tu2"} {
		model := suburbModel("facade", "s", periodBuild(key))
		for _, part := range model.Parts {
			for _, strip := range part {
				for _, vertex := range strip {
					if vertex.S >= sbGlass && vertex.S < sbGlass+8 {
						t.Fatalf("%s has opaque model glazing at %v", key, vertex.Pos)
					}
				}
			}
		}
	}
}
