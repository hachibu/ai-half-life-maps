package main

import (
	"math"

	"halflifemaps/tools/mapkit"
)

const (
	cockpitRoofEdge  = 156.0
	cockpitRampStart = 222.0
)

// Cut the upper half off the forward nose shell. Its top is the actual walkable
// floor of the windshield opening, not glass painted on a solid nose cone.
func cockpitNoseRing(x, width, height, center float64) []mapkit.V3 {
	outline := aircraftRing(x, width, height, center)
	const top = plZ0 + 64
	if top >= center+height {
		return outline
	}
	var lower []mapkit.V3
	for _, p := range outline {
		if p[2] < top {
			lower = append(lower, p)
		}
	}
	w := math.Round(width * fuselageWidth(planeAlt+(top-center)*76/height) / 80)
	return append(lower, mapkit.V3{x, -w, top}, mapkit.V3{x, w, top})
}

func (g *gen) cockpitAccess() {
	// The centre ramp climbs to the open windshield. The two broad sills run aft
	// to the canopy: jump onto either sill, then jump back onto the flat crown.
	const deck = plZ0 + 64
	g.w = append(g.w, g.Hull([]mapkit.V3{
		{cockpitRampStart, -32, plZ0 - 2},
		{cockpitRampStart, 32, plZ0 - 2},
		{cockpitRampStart, -32, plZ0},
		{cockpitRampStart, 32, plZ0},
		{300, -32, plZ0 - 2},
		{300, 32, plZ0 - 2},
		{300, -32, deck},
		{300, 32, deck},
	}, texPlaneWall, texPlaneFloor))
	for _, side := range []float64{-1, 1} {
		y0, y1 := side*31, side*69
		g.w = append(g.w, g.box(cockpitRoofEdge-10, min(y0, y1), deck+22, 346, max(y0, y1), deck+31, texPlaneSkin,
			mapkit.Sides{Top: mapkit.T(texPlaneFloor)}))
	}
}
