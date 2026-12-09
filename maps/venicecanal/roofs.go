package main

import "halflifemaps/tools/mapkit"

// roofOf is the pitched terracotta roof of a building and the stone cornice under its eaves. It is decoration (the
// caller puts it in a func_illusionary with no collision) standing on the flat top of the building: the ridge runs
// along the canal, 56 units over the roof, and the eaves overhang the front and the alleys by 6 units. The tallest
// building is 512, so the ridge (568) stays under the lid (640).
func roofOf(s float64, b building) []string {
	d := func(depth float64) float64 { return s * (quayEdge + depth) }
	const front, ridge, back, rise = -6.0, 150.0, 440.0, 56.0
	x0, x1 := b.x0-6, b.x1+6
	prism := mk.Hull([]mapkit.V3{
		{x0, d(front), b.h},
		{x1, d(front), b.h},
		{x0, d(ridge), b.h + rise},
		{x1, d(ridge), b.h + rise},
		{x0, d(back), b.h},
		{x1, d(back), b.h},
	}, texRoof, texRoof)
	cornice := box(b.x0-4, min(d(-10), d(6)), b.h-10, b.x1+4, max(d(-10), d(6)), b.h, texStone)
	return []string{prism, cornice}
}

// bridgeRoof is a shallow pitched roof over a covered bridge (decoration): the ridge runs along the bridge and
// stands 30 units over the flat roof at deckTop+128.
func bridgeRoof(bx float64) string {
	z := deckTop + 128
	x0, x1 := bx-bridgeHalf-10, bx+bridgeHalf+10
	return mk.Hull([]mapkit.V3{
		{x0, -128, z},
		{x0, 128, z},
		{bx, -128, z + 30},
		{bx, 128, z + 30},
		{x1, -128, z},
		{x1, 128, z},
	}, texRoof, texRoof)
}
