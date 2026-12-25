package main

import (
	"strings"
	"testing"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

// Multiplayer keeps the last touched friction modifier, including while airborne.
// Test the emitted entities with both player hulls at the doors, boards and corners.
func TestFrictionEndsAtRink(t *testing.T) {
	sizes := make(map[string][2]int)
	for _, texture := range textureList() {
		sizes[texture.Name] = [2]int{64, 64}
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	g.rinkFloor()
	g.fun()
	type volume struct {
		lo, hi  mapkit.V3
		percent string
	}
	var zones []volume
	slick := 0
	for _, ent := range g.bents {
		head, brushes, _ := strings.Cut(ent, "\n{")
		e := bspfile.ParseEntities(head + "\n}")[0]
		if e.Get("classname") != "func_friction" {
			continue
		}
		if strings.Contains(brushes, "\n{") {
			t.Fatal("each friction entity needs one contiguous trigger volume")
		}
		lo, hi := mapkit.BrushBBox(brushes)
		v := volume{lo, hi, e.Get("modifier")}
		zones = append(zones, v)
		if v.percent != "100" {
			slick++
			if v.percent != "10" || lo[0] < -384 || lo[1] < -192 || hi[0] > 384 || hi[1] > 192 {
				t.Errorf("unexpected slippery volume: %+v", v)
			}
		}
	}
	if slick != 1 {
		t.Fatalf("found %d slippery volumes, want only the rink", slick)
	}
	check := func(x, y, feet, height float64, want string) {
		t.Helper()
		touched := false
		for _, v := range zones {
			if x+16 < v.lo[0] || x-16 > v.hi[0] || y+16 < v.lo[1] || y-16 > v.hi[1] || feet+height < v.lo[2] || feet > v.hi[2] {
				continue
			}
			touched = true
			if v.percent != want {
				t.Errorf("at (%g, %g, %g) height %g: touched %s%%, want %s%%", x, y, feet, height, v.percent, want)
			}
		}
		if !touched {
			t.Errorf("at (%g, %g, %g) height %g: no %s%% friction volume", x, y, feet, height, want)
		}
	}
	for _, height := range []float64{36, 72} {
		check(0, 0, 2, height, "10")
		check(0, 0, 96, height, "100")
		for _, y := range []float64{ldY0 + 18, ldCentre, ldY1 - 18} {
			check(-382, y, 2, height, "10")
			check(-386, y, 2, height, "100")
		}
		for _, dx := range []float64{-1, 0, 1} {
			for _, dy := range []float64{-1, 0, 1} {
				if dx == 0 && dy == 0 {
					continue
				}
				check(dx*382, dy*190, 2, height, "10")
				for _, feet := range []float64{2, 40, 96, 200} {
					check(dx*386, dy*194, feet, height, "100")
				}
			}
		}
	}
}
