package main

import (
	"fmt"
	"path/filepath"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/noise"
)

// Snowfall: 3-D flakes in studio models shown by env_sprites (see mapkit.Snowfall). The wind blows from the
// west end of the street towards the east house.
const (
	snowTop    = 760.0 // flakes appear below this (the sky ceiling is at 1100; above here they are rarely seen)
	snowGround = -42.0 // columns end hidden in the ground's top layer: the hall ceiling is the shallowest, at -48
	snowDir    = "models/justincon_2026"
)

// bridges are the rooftop bridges' x0, y0, x1, y1 (slabs from roof-16 to roof).
func bridges() [][4]float64 {
	hx := layout.HouseXs
	var out [][4]float64
	for i := range len(hx) - 1 {
		a1, b0 := hx[i][1], hx[i+1][0]
		out = append(out, [4]float64{a1, 1024, b0, 1088}, [4]float64{a1, -1088, b0, -1024})
	}
	return append(out, [4]float64{1312, 704, 1376, 832}, [4]float64{1408, 256, 1472, 448},
		[4]float64{1408, -448, 1472, -256}, [4]float64{1312, -832, 1376, -704})
}

// shelter is a rectangle (x0, y0, x1, y1) with a roof slab ending at top: no flake may fall under it.
type shelter struct {
	r   [4]float64
	top float64
}

// shelters are everything with a roof slab: houses (and their eaves) at their top roof, garages and bridges at
// roof. Under them no flake may fall (rooms, the open space under the eaves and the bridges).
func shelters() []shelter {
	var out []shelter
	for _, h := range layout.Houses {
		t := layout.Top(h)
		out = append(out, shelter{layout.Footprint(h), t})
		for _, e := range eaveStrips(h) { // the roof overhangs (12 units thick: see End); a two-story house's upper
			out = append(out, shelter{e.r, t}) // eaves stand over the lower ones
		}
	}
	out = append(out, // Elite Comics: the facade, the roof, the awning
		shelter{[4]float64{shopX0, shopY0, shopX1, shopY0 + 16}, shopFacade},
		shelter{[4]float64{shopX0, shopY0, shopX1, shopY1}, shopH + 16},
		shelter{[4]float64{shopX0 + 8, shopY0 - 40, shopX1 - 8, shopY0}, 124})
	out = append(out, // Rewind Video: the facade and the roof
		shelter{[4]float64{rvX0, rvY0, rvX1, rvY0 + 16}, rvFacade},
		shelter{[4]float64{rvX0, rvY0, rvX1, rvY1}, rvH + 14},
		shelter{[4]float64{brX0, brY0, brX1, brY1}, rvH + 14})
	out = append(out, // Taco Tower: the bell tower, the building and its tile edge, the pickup awning
		shelter{[4]float64{-2306, -442, -2238, -374}, 230},
		shelter{[4]float64{ttX0 - 12, ttY0 - 12, ttX1 + 12, ttY1 + 12}, ttH + 16},
		shelter{[4]float64{ttX1, ttWinY0 - 8, ttX1 + 20, ttWinY1 + 8}, 100})
	for _, r := range append(append([][4]float64{}, layout.Garages...), bridges()...) {
		out = append(out, shelter{r, roof})
	}
	return out
}

func inShelter(r [4]float64, x, y, grow float64) bool {
	return r[0]-grow <= x && x <= r[2]+grow && r[1]-grow <= y && y <= r[3]+grow
}

func snowfall() mapkit.Snowfall {
	sh := shelters()
	return mapkit.Snowfall{
		X0: xw + 8, Y0: ys + 8, X1: xe - 8, Y1: yn - 8, Top: snowTop, Sector: 1024,
		// a long loop and gusty, varied bones so copies of a flake don't line up into sheets; patchy density
		Flakes: 32000, Loop: 7, Frames: 57, Bones: 96,
		Fall: [2]float64{40, 95}, Wind: mapkit.V3{32, 4, 0}, WindJitter: 16, Sway: 18, Gust: 40, Size: [2]float64{1.6, 3.2},
		Seed: 7,
		Density: func(x, y float64) float64 {
			return 0.2 + 0.8*smooth(-0.35, 0.45, noise.Fractal(21, x/1100, y/1100, 3))
		},
		End: func(x, y float64) (float64, float64, bool) {
			for _, r := range sh {
				if inShelter(r.r, x, y, -6) {
					return r.top - 10, r.top - 3, true // inside the roof slab (or the eave, 12 thick)
				}
				if inShelter(r.r, x, y, 6) {
					return 0, 0, false // too close to a wall
				}
			}
			return snowGround, -4, true
		},
		Bad: func(p mapkit.V3) bool {
			if p[2] < snowGround-2 {
				return true
			}
			for _, r := range sh {
				if p[2] < r.top-14 && inShelter(r.r, p[0], p[1], 4) {
					return true
				}
			}
			return false
		},
	}
}

// weatherSnow builds the snow models and their env_sprites; write() saves the models.
// snowLayers is how many overlapping models share each patch of sky. Each plays at its own rate (snowRates), so
// their loops drift apart: when one wraps, only its share of the flakes is replaced, and the moments spread out
// over time instead of the whole storm renewing at once every few seconds.
const snowLayers = 3

var snowRates = []float64{0.83, 1.0, 1.19, 0.91, 1.11, 0.87, 1.06, 0.95, 1.15} // per model, cycled

// weatherSnow builds the snow models (snowLayers sets, each with its share of the flakes and its own random
// layout) and their env_sprites; write() saves the models.
func (g *gen) weatherSnow() error {
	for layer := range snowLayers {
		sf := snowfall()
		sf.Flakes /= snowLayers
		sf.Seed += uint64(100 * layer)
		ms, err := sf.Build()
		if err != nil {
			return err
		}
		g.snowModels = append(g.snowModels, ms...)
	}
	for i, m := range g.snowModels {
		g.point("env_sprite", m.Origin[0], m.Origin[1], m.Origin[2], "model", fmt.Sprintf("%s/snow%02d.mdl", snowDir, i),
			"spawnflags", 1, "framerate", snowRates[i%len(snowRates)], "rendermode", 5, "renderamt", 255, "rendercolor", "255 255 255")
	}
	return nil
}

func (g *gen) writeSnow(valve string) error {
	for i, m := range g.snowModels {
		if err := m.Model.WriteMDL(filepath.Join(valve, snowDir, fmt.Sprintf("snow%02d.mdl", i))); err != nil {
			return err
		}
	}
	return nil
}
