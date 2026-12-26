package main

import (
	"path/filepath"

	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

const (
	eastGateHalf    = 48.0
	benchX          = 470.0
	benchY          = -120.0
	benchHalfLength = 60.0
	benchSign       = "RINK_PLAYERS"
	benchModel      = "rink_bench_legs.mdl"
)

// The seat and 44-unit backrest are solid to players and gunfire. The tubular
// supports between the snow and the seat only need one small scenery model.
func (g *gen) rinkBench() {
	y0, y1 := benchY-benchHalfLength, benchY+benchHalfLength
	front, rear := benchX+12, benchX+16
	backFace := func(side string) mapkit.Tex {
		return g.FitBox(benchSign, side, front, y0, rear, y1, 18, 44)
	}
	g.w = append(g.w,
		g.box(benchX-16, y0, 13, rear, y1, 18, texWoodfloor),
		g.box(front, y0, 18, rear, y1, 44, texTrim, mapkit.Sides{W: backFace("w"), E: backFace("e")}),
	)
	g.point("env_sprite", benchX, benchY, 0, "model", "models/justincon_2026/"+benchModel,
		"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
}

func writeBenchLegs(valve string) error {
	model := propModel(benchModel, "s", func(m *smMesh) {
		for _, y := range []float64{-44, 44} {
			m.box(-14, 14, y-2, y+2, 0, 3, prIron)
			m.box(-12, -9, y-2, y+2, 3, 13, prGalv)
			m.box(9, 12, y-2, y+2, 3, 13, prGalv)
		}
		m.box(-2, 2, -44, 44, 8, 11, prIron)
	})
	return model.WriteMDL(filepath.Join(valve, "models", "justincon_2026", benchModel))
}

func rinkBenchRoutes() []mapkit.Route {
	return []mapkit.Route{
		{Name: "east street -> behind players' bench -> east rink gate", Points: []mapkit.V2{
			{880, -110}, {640, -110}, {520, -110}, {520, -38}, {440, -38}, {420, -20}, {320, -20},
		}},
		{Name: "ice -> east rink gate -> dry bench aisle -> around bench", FloorZ: 2, Points: []mapkit.V2{
			{320, 20}, {422, 20}, {422, -214}, {520, -214}, {520, -110},
		}},
	}
}

func init() {
	register(feature{
		name: "east rink gate and players' bench",
		textures: func(add func(string, tx.Draw)) {
			add(benchSign, plate("PLAYERS", col{247, 242, 221}, col{26, 75, 65}, 22))
		},
		models: writeBenchLegs,
		build:  (*gen).rinkBench,
		views:  []mapkit.View{view("eastRinkGate", 215, 89, 86, 425, -53, 18)},
	})
}
