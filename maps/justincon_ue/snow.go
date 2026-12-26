package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
)

// Keep every outdoor model and sprite under the experimental namespace.
const snowDir = "models/" + name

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

// The two L-shaped heat-pump screens extend above the roof masks. Share
// their footprints with roofScreens so the return vents catch falling snow.
func heatPumpShelters() []shelter {
	var out []shelter
	for _, s := range []float64{-1, 1} {
		for _, r := range [][4]float64{{-1168, 1088, -1088, 1108}, {-1110, 1108, -1088, 1168}} {
			x0, y0, x1, y1 := s*r[0], s*r[1], s*r[2], s*r[3]
			out = append(out, shelter{[4]float64{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)}, 240})
		}
	}
	return out
}

// shelters lists the roofs, porches, awnings and bridges that keep flakes out of covered areas.
func shelters() []shelter {
	out := heatPumpShelters()
	for _, h := range layout.Houses {
		t := layout.Top(h)
		out = append(out, shelter{layout.Footprint(h), t})
		for _, e := range eaveStrips(h) {
			out = append(out, shelter{e.r, t})
		}
		// The front porch extends past the eaves. Colonial houses add a wider peaked portico.
		halfWidth, depth, top := 70.0, 50.0, 124.0
		if !isTudor(h) {
			halfWidth, depth, top = 76, 52, 165
		}
		ax, ay := layout.L2W(h, -halfWidth, -224-depth)
		bx, by := layout.L2W(h, halfWidth, -224)
		out = append(out, shelter{[4]float64{min(ax, bx), min(ay, by), max(ax, bx), max(ay, by)}, top})
	}
	out = append(out, // Elite Comics: the facade, the roof, the awning
		shelter{[4]float64{shopX0, shopY0, shopX1, shopY0 + 16}, shopFacade},
		shelter{[4]float64{shopX0, shopY0, shopX1, shopY1}, shopH + 16},
		shelter{[4]float64{shopX0 + 8, shopY0 - 40, shopX1 - 8, shopY0}, 124})
	out = append(out, // Rewind Video: the facade and the roof
		shelter{[4]float64{rvX0, rvY0, rvX1, rvY0 + 16}, rvFacade},
		shelter{[4]float64{rvX0, rvY0, rvX1, rvY1}, rvH + 14},
		shelter{[4]float64{brX0, brY0, brX1, brY1}, rvH + 14})
	out = append(out, // Old Ember: the facade, the dining room roof and the sloping front awning
		shelter{[4]float64{emX0, emY0, emX1, emY0 + emT}, emFacade},
		shelter{[4]float64{emX0, emY0, emX1, emY1}, emH + 16},
		shelter{[4]float64{emDoorX0 - 20, emY0 - 44, emDoorX1 + 20, emY0}, 130})
	out = append(out, // Taco Tower: the bell tower, the building and its tile edge, the pickup awning
		shelter{[4]float64{-2306, -442, -2238, -374}, 230},
		shelter{[4]float64{ttX0 - 12, ttY0 - 12, ttX1 + 12, ttY1 + 12}, ttH + 16},
		shelter{[4]float64{ttX1, ttWinY0 - 8, ttX1 + 20, ttWinY1 + 8}, 100})
	for _, r := range append(append([][4]float64{}, layout.Garages...), bridges()...) {
		out = append(out, shelter{r, roof})
	}
	return out
}

// The upper snow layer crosses the flight path. Cover the enclosed cabin as
// it sweeps each segment, leaving falling snow outside the windows and above
// the roof. The lower street layer uses only the buildings as before.
type snowCover struct {
	bottom  float64
	regions []shelter
}

func flightCabinCover() snowCover {
	cover := snowCover{bottom: plZ0}
	for k := range layout.FlightNodes {
		x, y := layout.FlightTrackPoint(k)
		x1, y1 := layout.FlightTrackPoint((k + 1) % layout.FlightNodes)
		dx, dy := x1-x, y1-y
		length := math.Hypot(dx, dy)
		// Closely spaced rectangles follow the hull instead of masking the
		// entire oval bounding box. Include the hull's turn at each waypoint.
		const radius = plY + 22
		for step := range 9 {
			f := float64(step) / 8
			for along := plX0 + 16; along <= cockpitRoofEdge; along += 24 {
				cx, cy := x+dx*(f+along/length), y+dy*(f+along/length)
				cover.regions = append(cover.regions, shelter{[4]float64{cx - radius, cy - radius, cx + radius, cy + radius}, plZ1})
			}
		}
	}
	return cover
}

// Each cell is based on Prairie Crossing's original animated studio model. The
// flake positions and roof masks are re-built specifically for this street plan.
type crossingSnowCell struct {
	name string
	data []byte
}

// One original cell on the 8 x 4 grid. The seed and masks are local to
// this cell, even though its model and network entity span two neighbours.
type snowPatch struct {
	origin              mapkit.V3
	dx, dy, bottom, top float64
	seed                uint64
	cover               snowCover
}

type snowBand struct {
	prefix                   string
	firstCol, firstRow, rows int
	z, bottom, top           float64
	offset                   uint64
	cover                    snowCover
}

func snowBands() []snowBand {
	streets := snowCover{regions: shelters()}
	return []snowBand{
		{"c", 0, 0, 4, 496, 3, 634, 0, streets},
		// Columns 2..7 are those crossing the flight path at x=-1660..1660.
		{"air", 2, 0, 4, 890, 626, hillSky - 6, 12000, flightCabinCover()},
		// Extra, faster drifts over the park and shop street only.
		{"d", 1, 1, 2, 496, 3, 634, 20300, streets},
	}
}

func (band snowBand) patch(col, row int) snowPatch {
	const dx, dy = (xe - xw) / 8, (yn - ys) / 4
	origin := mapkit.V3{xw + (float64(col)+0.5)*dx, ys + (float64(row)+0.5)*dy, band.z}
	seed := 410111 + 59*uint64(col) + uint64(row) + band.offset //nolint:gosec // Grid indices 0..7.
	return snowPatch{origin, dx, dy, band.bottom, band.top, seed, band.cover}
}

func (g *gen) weatherSnow() error {
	if err := checkCrossingRig(); err != nil {
		return err
	}
	for _, band := range snowBands() {
		for col := band.firstCol; col+1 < 8; col += 2 {
			for row := band.firstRow; row < band.firstRow+band.rows; row++ {
				left, right := band.patch(col, row), band.patch(col+1, row)
				origin := left.origin.Add(right.origin).Mul(0.5)
				model := fmt.Sprintf("pair_%s%d%d.mdl", band.prefix, col, row)
				data, err := crossingPair(model, left, right, origin)
				if err != nil {
					return fmt.Errorf("pairing %s: %w", model, err)
				}
				g.snowModels = append(g.snowModels, crossingSnowCell{model, data})
				g.placeSnowPair(model, origin, band.prefix == "d")
			}
		}
	}
	g.fronts()
	return nil
}

func (g *gen) placeSnowPair(model string, origin mapkit.V3, drift bool) {
	group, rate, alpha, color, on := flakeGroup, 1.0, 132, "237 246 255", 1
	if drift {
		group, rate, alpha, color, on = driftGroup, 1.67, 185, "186 218 248", 0
	}
	g.point("env_sprite", origin[0], origin[1], origin[2], "model", snowDir+"/"+model,
		"targetname", group, "framerate", rate, "rendermode", 5, "renderamt", alpha, "rendercolor", color, "spawnflags", on)
}

func (g *gen) writeSnow(valve string) error {
	for _, cell := range g.snowModels {
		if err := os.WriteFile(filepath.Join(valve, snowDir, cell.name), cell.data, 0o644); err != nil {
			return err
		}
	}
	// Packaging includes every asset under valve/. Clear the previous generator's
	// numbered flake models when rebuilding in place, keeping snowmen and props.
	for _, pattern := range []string{"snow[0-9][0-9].mdl", "hillpine_[0-9][0-9].mdl", "c[0-9][0-9].mdl", "air[0-9][0-9].mdl", "d[0-9][0-9].mdl"} {
		oldModels, err := filepath.Glob(filepath.Join(valve, snowDir, pattern))
		if err != nil {
			return err
		}
		for _, path := range oldModels {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}
