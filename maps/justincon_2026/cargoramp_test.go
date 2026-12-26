package main

import (
	"math"
	"strings"
	"testing"

	"halflifemaps/tools/mapkit"
)

// Both central lanes have to stay open from the cabin bulkhead through the end of
// the ramp. In particular, a solid tail cone in front of the ramp would block both.
func TestCargoRampStandingLanes(t *testing.T) {
	g := &gen{Maker: &mapkit.Maker{Scale: scale}}
	g.planeOutside()
	var deck int
	for _, brush := range g.decor {
		lo, hi := mapkit.BrushBBox(brush)
		if strings.Contains(brush, texCargoRamp) {
			deck++
			if math.Abs(lo[0]-(plX0-cargoRampRun)) > .01 || math.Abs(hi[0]-plX0) > .01 || math.Abs(hi[2]-plZ0) > .01 {
				t.Fatalf("ramp does not meet the cabin floor or extend to its tip: %v to %v", lo, hi)
			}
			continue
		}
		for _, y := range []float64{-18, 18} {
			checkCargoLane(t, y, lo, hi)
		}
	}
	if deck != 1 {
		t.Fatalf("found %d ramp decks", deck)
	}
}

// The aft jambs and overhead tail spine remain clear of each standing hull.
// Ignore the forward half of the aircraft and parts under the descending floor.
func checkCargoLane(t *testing.T, y float64, lo, hi mapkit.V3) {
	t.Helper()
	if hi[1] < y-16 || lo[1] > y+16 {
		return
	}
	for d := 0.; d <= cargoRampRun+32; d += 4 {
		x := plX0 - d
		floor := plZ0 - math.Min(d, cargoRampRun)*cargoRampDrop/cargoRampRun
		if lo[0] < x+16 && hi[0] > x-16 && lo[2] < floor+72 && hi[2] > floor+1 {
			t.Fatalf("aft exit blocked at (%g,%g,%g) by %v to %v", x, y, floor, lo, hi)
		}
	}
}
