package main

import (
	"fmt"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

const (
	boardLaneX = 45.0
	boardNow   = "BOARD_NOW"
)

// The path nodes on either side of each pad toggle that station once on arrival and once on departure.
func (g *gen) planeTrack() {
	for k := range layout.FlightNodes {
		x, y := layout.FlightTrackPoint(k)
		kv := []any{"targetname", fmt.Sprintf("plane_p%d", k), "target", fmt.Sprintf("plane_p%d", (k+1)%layout.FlightNodes)}
		switch k {
		case 23, 1:
			kv = append(kv, "message", "board_s_dispatch")
		case 11, 13:
			kv = append(kv, "message", "board_n_dispatch")
		}
		g.point("path_track", x, y, planeAlt, kv...)
		// The non-solid rotor train follows the same positions without firing the boarding gates.
		g.point("path_track", x, y, planeAlt, "targetname", fmt.Sprintf("rotor_p%d", k), "target", fmt.Sprintf("rotor_p%d", (k+1)%layout.FlightNodes))
	}
}

func (g *gen) boarding() {
	g.boardingStation("board_n", 1, 180)
	g.boardingStation("board_s", -1, 0)
	// The plane spawns halfway through the south window. Allow the masters to register first.
	g.point("trigger_auto", 0, -330, 48, "target", "board_s_dispatch", "delay", 0.4, "spawnflags", 1)
}

func (g *gen) boardingStation(name string, side float64, yaw int) {
	const r = 28.0
	y := 330 * side
	signY := y + 34*side
	face := "s"
	if side < 0 {
		face = "n"
	}
	g.decor = append(g.decor, g.box(-3, signY-2, 0, 3, signY+2, 128, texMetal),
		g.sign(texBoardSign, -56, signY-2, 76, 56, signY+2, 132, face))
	for i, x := range []float64{-boardLaneX, boardLaneX} {
		const scale = 2 * r / 64
		pad := mapkit.T(texBoardPad).WithScale(scale, scale).WithOU(-(x - r) / scale).WithOV((y + r) / scale)
		g.decor = append(g.decor, g.box(x-r, y-r, 0, x+r, y+r, 2, texTelepad, mapkit.Sides{Top: pad}))
		dst := fmt.Sprintf("%s_arrival%d", name, i+1)
		g.bent("trigger_teleport", []string{g.box(x-r+4, y-r+4, 2, x+r-4, y+r-4, 72, "AAATRIGGER")}, "target", dst, "master", name)
		// The two arrivals fit side by side along the aisle. Drop above the
		// start of the cockpit ramp with headroom beneath the closed canopy.
		arrivalX := float64(2*i-1) * 19
		g.point("info_teleport_destination", arrivalX, side*layout.FlightOffset, plZ0+30, "targetname", dst, "angles", fmt.Sprintf("0 %d 0", yaw))
	}
	g.point("multi_manager", 0, y, 40, "targetname", name+"_dispatch", name, 0, name+"_light", 0)
	g.point("multisource", 0, y, 44, "targetname", name)
	g.point("env_sprite", 0, signY, 150, "targetname", name+"_light", "model", "sprites/justincon_2026_board.spr", "rendermode", 5, "renderamt", 255, "scale", 0.5)
	g.bent("func_wall_toggle", []string{g.sign(boardNow, -46, signY-2, 134, 46, signY+2, 150, face)}, "targetname", name+"_light", "spawnflags", 1)
	g.light(0, y, 64, [3]int{150, 235, 166}, 70)
}

func init() {
	register(feature{name: "plane boarding", textures: func(add func(string, tx.Draw)) {
		add(boardNow, plate("BOARD NOW", col{235, 255, 226}, col{22, 110, 66}, 18))
	}, views: []mapkit.View{
		view("southBoarding", 120, -198, 78, 0, -348, 79),
		view("northBoarding", -130, 192, 76, 0, 350, 82),
		view("transportNose", -800, -1320, 1084, 0, -475, 890),
	}})
}
