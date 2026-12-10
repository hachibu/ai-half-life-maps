package main

import (
	"math"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Animate the whole blade silhouette across its swept area. Black between the
// blades is transparent on the additive brush model. Keep the cabin opaque
// and solid by carrying the two rotor faces on a passable copy of its track.
const rotorFrames = 6

func (g *gen) planeRotors() {
	const z = plZ1 - 6
	parts := []string{g.box(-8, planeY-8, planeAlt-8, 8, planeY+8, planeAlt+8, "ORIGIN")}
	for _, y := range []float64{planeY - 230, planeY + 230} {
		t := mapkit.T(texProp).WithAxes(mapkit.V3{0, 1, 0}, mapkit.V3{0, 0, -1}).WithScale(1, 1).WithOU(64 - y).WithOV(z + 64)
		parts = append(parts, g.box(-165, y-64, z-64, -163, y+64, z+64, texNull, mapkit.Sides{E: t, W: t}))
	}
	g.bent("func_tracktrain", parts, "targetname", "plane_rotors", "target", "rotor_p0",
		"speed", planeSpeed+40, "startspeed", planeSpeed, "wheels", layout.FlightLookahead,
		"spawnflags", 3+8, "rendermode", 5, "renderamt", 255, "volume", 0)
}

func propFrame(frame int) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(128, 128, col{})
		for blade := range 3 {
			angle := 2 * math.Pi * (float64(blade)/3 + float64(frame)/(3*rotorFrames))
			draw := func(profile []mapkit.V2, color col) {
				var pts []float64
				for _, p := range profile {
					pts = append(pts, 64+p[0]*math.Cos(angle)-p[1]*math.Sin(angle), 64+p[0]*math.Sin(angle)+p[1]*math.Cos(angle))
				}
				im.Polygon(pts, color)
			}
			draw([]mapkit.V2{{6, -4}, {36, -7}, {58, -2}, {62, 6}, {54, 9}, {12, 7}}, col{163, 177, 190})
			draw([]mapkit.V2{{15, -4}, {36, -7}, {58, -2}, {58, 0}, {33, -2}}, col{239, 245, 249})
			draw([]mapkit.V2{{52, -3}, {58, -2}, {62, 6}, {54, 9}, {50, 8}}, col{249, 179, 39})
		}
		return im
	}
}
