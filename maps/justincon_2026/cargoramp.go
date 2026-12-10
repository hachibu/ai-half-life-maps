package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
)

const (
	cargoRampRun       = 112.0
	cargoRampDrop      = 20.0
	cargoRampHalfWidth = 54.0
	cargoRampTipWidth  = 48.0
	cargoHeader        = plZ0 + 94
	texCargoRamp       = "AIR_CARGO_RAMP"
)

// Only the upper part of the original tail sections remains over the opening.
// Insert the two points where the cut intersects the outline to give the underside a flat lip.
func cargoTailRing(x, width, height, center float64) []mapkit.V3 {
	outline := aircraftRing(x, width, height, center)
	if center-height >= cargoHeader {
		return outline
	}
	upper := outline[:0]
	for _, p := range outline {
		if p[2] >= cargoHeader {
			upper = append(upper, p)
		}
	}
	intersect := planeAlt + (cargoHeader-center)*76/height
	cutWidth := math.Round(width * fuselageWidth(intersect) / 80)
	return append(upper, mapkit.V3{x, -cutWidth, cargoHeader}, mapkit.V3{x, cutWidth, cargoHeader})
}

func (g *gen) cargoRamp() {
	const tip = plX0 - cargoRampRun
	var pts []mapkit.V3
	for _, side := range []float64{-1, 1} {
		// A short flared jamb on either side supports the raised tail spine.
		g.decor = append(g.decor, g.Hull([]mapkit.V3{
			{plX0, side * cargoRampHalfWidth, plZ0},
			{plX0, side * 64, plZ0},
			{plX0, side * cargoRampHalfWidth, cargoHeader + 1},
			{plX0, side * 69, cargoHeader + 1},
			{plX0 - 52, side * 53, plZ0 + 39},
			{plX0 - 52, side * 62, plZ0 + 39},
			{plX0 - 52, side * 53, cargoHeader + 1},
			{plX0 - 52, side * 62, cargoHeader + 1},
		}, texPlaneSkin, ""))
		for _, dz := range []float64{0, -6} {
			pts = append(pts, mapkit.V3{plX0, side * cargoRampHalfWidth, plZ0 + dz}, mapkit.V3{tip, side * cargoRampTipWidth, plZ0 - cargoRampDrop + dz})
		}
	}
	var faces []mapkit.Face
	for _, p := range mapkit.HullPlanes(pts) {
		t := mapkit.T(texPlaneBelly)
		if p.N[2] > .9 {
			// U points across the ramp. V increases toward the hinge, so the arrows point aft.
			t = mapkit.T(texCargoRamp).WithAxes(mapkit.V3{0, 1, 0}, mapkit.V3{1, 0, 0}).
				WithScale(2*cargoRampHalfWidth/128, cargoRampRun/128).
				WithOU(64).WithOV(-tip * 128 / cargoRampRun)
		}
		faces = append(faces, mapkit.Face{N: p.N, D: p.D, Tex: t})
	}
	g.decor = append(g.decor, g.Brush(faces))
}

func cargoRampDeck() *paint.Canvas {
	im := paint.NewCanvas(128, 128, col{55, 64, 65})
	for y := 10.; y < 128; y += 16 {
		im.Rect(8, y, 120, y+2, col{36, 44, 45})
		im.Rect(8, y+2, 120, y+3, col{97, 106, 102})
	}
	yellow := col{242, 186, 51}
	for _, x := range []float64{9, 111} {
		im.Rect(x, 0, x+8, 127, yellow)
		for y := -8.; y < 128; y += 18 {
			im.Polygon([]float64{x, y + 7, x + 8, y, x + 8, y + 8, x, y + 15}, col{38, 43, 43})
		}
	}
	for _, y := range []float64{28, 55, 82} {
		im.Line([]float64{48, y + 11, 64, y, 80, y + 11}, yellow, 4)
	}
	return im
}
