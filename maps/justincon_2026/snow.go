package main

import (
	"fmt"
	"os"
	"path/filepath"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
)

// Prairie Crossing's animated flakes brighten and dim over a 32-second gust cycle.
const (
	snowDir = "models/justincon_2026"
	stormA  = "pcs_storm_a"
	stormB  = "pcs_storm_b"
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

// shelters lists the roofs, porches, awnings and bridges that keep flakes out of covered areas.
func shelters() []shelter {
	var out []shelter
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

// Each cell is based on Prairie Crossing's original animated studio model. The
// flake positions and roof masks are re-built specifically for this street plan.
type crossingSnowCell struct {
	name string
	data []byte
}

func (g *gen) weatherSnow() error {
	if err := checkCrossingRig(); err != nil {
		return err
	}
	masks := shelters()
	const (
		cols, rows = 8, 4
		dx, dy     = (xe - xw) / cols, (yn - ys) / rows
	)
	for col := range uint64(cols) {
		for row := range uint64(rows) {
			origin := mapkit.V3{xw + (float64(col)+0.5)*dx, ys + (float64(row)+0.5)*dy, 496}
			modelName := fmt.Sprintf("c%d%d.mdl", col, row)
			cell := crossingCell(modelName, origin, dx, dy, 410111+59*col+row, masks)
			g.snowModels = append(g.snowModels, crossingSnowCell{modelName, cell})
			g.point("env_sprite", origin[0], origin[1], origin[2], "model", snowDir+"/"+modelName,
				"targetname", "pcs_flakes", "framerate", 1, "rendermode", 5, "renderamt", 184,
				"rendercolor", "237 246 255", "spawnflags", 1)
		}
	}
	// Prairie Crossing's fade-up / hold / fade-down cycle. env_render retains
	// model FX, mode and colour; only translucency changes during a gust.
	for i, alpha := range []int{184, 197, 211, 226, 240, 252} {
		g.point("env_render", 0, 0, 530, "targetname", fmt.Sprintf("pcs_snow%d", i), "target", "pcs_flakes",
			"renderamt", alpha, "spawnflags", 13)
	}
	for _, pair := range [][2]string{{stormA, stormB}, {stormB, stormA}} {
		g.point("multi_manager", 0, 0, 530, "targetname", pair[0], "pcs_snow0", 0, "pcs_snow1", 5,
			"pcs_snow2", 6.5, "pcs_snow3", 8, "pcs_snow4", 9.5, "pcs_snow5", 11,
			"pcs_snow4#2", 18, "pcs_snow3#2", 19.5, "pcs_snow2#2", 21, "pcs_snow1#2", 22.5,
			"pcs_snow0#2", 24, pair[1], 32)
	}
	g.point("trigger_auto", 0, 0, 530, "target", stormA, "triggerstate", 1, "spawnflags", 1)
	return nil
}

func (g *gen) writeSnow(valve string) error {
	for _, cell := range g.snowModels {
		if err := os.WriteFile(filepath.Join(valve, snowDir, cell.name), cell.data, 0o644); err != nil {
			return err
		}
	}
	// Packaging includes every asset under valve/. Clear the previous generator's
	// numbered flake models when rebuilding in place, keeping snowmen and props.
	oldModels, err := filepath.Glob(filepath.Join(valve, snowDir, "snow[0-9][0-9].mdl"))
	if err != nil {
		return err
	}
	for _, path := range oldModels {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
