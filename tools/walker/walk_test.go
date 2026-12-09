package walker

import "testing"

// pool is a flat world: ground at z = 0, with a pool across x in [100, 300] whose bed is at z = -100 and whose
// water reaches up to surface. A pier of the given height stands on the bed at x in [180, 220] (0: none), and a
// wall across x in [400, 410] (0: none) stands that high on the ground. The player box is 32 x 32 x 72.
type pool struct{ surface, pier, wall float64 }

func (w pool) solid(x, y, z float64) bool {
	_ = y
	switch {
	case x >= 400 && x <= 410 && w.wall > 0:
		return z < w.wall
	case x >= 180 && x <= 220 && w.pier > 0:
		return z < -100+w.pier
	case x >= 100 && x <= 300:
		return z < -100
	}
	return z < 0
}

func (w pool) PlayerFree(p [3]float64) bool {
	for _, dx := range []float64{-16, 16} {
		for _, dy := range []float64{-16, 16} {
			for _, dz := range []float64{-36, 0, 36} {
				if w.solid(p[0]+dx, p[1]+dy, p[2]+dz) {
					return false
				}
			}
		}
	}
	return true
}

func (w pool) wet(p [3]float64) bool {
	return p[0] >= 100 && p[0] <= 300 && p[2] >= -100 && p[2] < w.surface
}

func (w pool) WaterLevel(p [3]float64) int {
	level := 0
	for i, dz := range []float64{-35, -4, 28} {
		if !w.wet([3]float64{p[0], p[1], p[2] + dz}) {
			break
		}
		level = i + 1
	}
	return level
}

func (w pool) WaterSurface(p [3]float64, _ int) float64 {
	if w.wet(p) {
		return w.surface
	}
	return p[2]
}

func walk(w pool, to float64) (bool, string) {
	ok, why, _ := Walker{M: w}.Walk(0, [][2]float64{{0, 0}, {to, 0}})
	return ok, why
}

func TestSwimOutOfThePool(t *testing.T) {
	// the far bank is 2 units above the water: a swimmer climbs out
	if ok, why := walk(pool{surface: -2}, 360); !ok {
		t.Errorf("surface -2: want a way out, got %q", why)
	}
	// 10 units above the water is past WaterExit: no way out without steps
	if ok, _ := walk(pool{surface: -10}, 360); ok {
		t.Error("surface -10: the bank is too high to climb onto, but the route passed")
	}
}

func TestSwimOverAPier(t *testing.T) {
	// a 60-unit pier on the bed is far more than a step, but a swimmer goes over it
	if ok, why := walk(pool{surface: -2, pier: 60}, 360); !ok {
		t.Errorf("pier: want a way over, got %q", why)
	}
}

func TestDryWallStillBlocks(t *testing.T) {
	if ok, _ := walk(pool{surface: -2, wall: 40}, 440); ok {
		t.Error("a 40-unit wall on dry land is not a step, but the route passed")
	}
	if ok, why := walk(pool{surface: -2, wall: 12}, 440); !ok {
		t.Errorf("a 12-unit kerb is a step, got %q", why)
	}
}
