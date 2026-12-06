package main

import (
	"sort"

	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

// A feature is one self-contained addition to the map (snowmen, street furniture, ...): it lives in its own file
// and registers what it needs from init(), so adding one means adding one file instead of editing the texture
// list, main, the views and the world builder. Features run in name order. Nothing here is required: leave a
// field nil when the feature has none (docs/cookbook/new-feature.md has a copy-and-edit starting point).
type feature struct {
	name     string
	textures func(add func(name string, d tx.Draw)) // the feature's textures, added to the WAD after the shared ones
	models   func(valve string) error               // writes the feature's .mdl and .spr files into the valve folder
	build    func(g *gen)                           // adds its brushes and entities, after the world is built
	views    []mapkit.View                          // preview shots of it (every visible change needs one)
}

var features []feature

// register adds a feature; features run in name order, whatever the file names are.
func register(f feature) {
	features = append(features, f)
	sort.SliceStable(features, func(i, j int) bool { return features[i].name < features[j].name })
}

// view is a preview shot: name, eye and the point it looks at.
func view(name string, ex, ey, ez, tx, ty, tz float64) mapkit.View {
	return mapkit.View{Name: name, Eye: mapkit.V3{ex, ey, ez}, Target: mapkit.V3{tx, ty, tz}}
}

func featureTextures(add func(string, tx.Draw)) {
	for _, f := range features {
		if f.textures != nil {
			f.textures(add)
		}
	}
}

func writeFeatureModels(valve string) error {
	for _, f := range features {
		if f.models != nil {
			if err := f.models(valve); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *gen) buildFeatures() {
	for _, f := range features {
		if f.build != nil {
			f.build(g)
		}
	}
}

func featureViews() []mapkit.View {
	var vs []mapkit.View
	for _, f := range features {
		vs = append(vs, f.views...)
	}
	return vs
}
