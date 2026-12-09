package main

import (
	"slices"
	"strings"
	"testing"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
)

func TestRetiredBasementFloors(t *testing.T) {
	// Fitting signs needs texture dimensions; the dimensions don't affect floor geometry.
	sizes := make(map[string][2]int)
	for _, texture := range textureList() {
		sizes[texture.Name] = [2]int{64, 64}
	}
	for _, name := range []string{"N1", "N3", "S0", "S1", "S2", "S3"} {
		t.Run(name, func(t *testing.T) {
			g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
			h := houseNamed(name)
			g.house(h)
			// Collect walkable wood surfaces at street level. Adjacent slabs are fine.
			top := g.FaceLine(mapkit.V3{0, 0, 1}, 0, mapkit.T(texWoodfloor))
			var floors [][4]float64
			for _, brush := range g.w {
				if strings.Contains(brush, top) {
					lo, hi := mapkit.BrushBBox(brush)
					floors = append(floors, [4]float64{lo[0], lo[1], hi[0], hi[1]})
				}
			}
			// Sample across the former opening (local x -40..200, y 128..208).
			for x := -36.0; x < 200; x += 8 {
				for y := 132.0; y < 208; y += 8 {
					wx, wy := layout.L2W(h, x, y)
					if !slices.ContainsFunc(floors, func(r [4]float64) bool { return inRect(r, wx, wy) }) {
						t.Fatalf("missing level wood floor at local (%.0f, %.0f)", x, y)
					}
				}
			}
		})
	}
}

func TestRetiredTunnelRingIsFilled(t *testing.T) {
	hs := holes()
	// Sample each old ring arm, outside the three approaches. Also sample the blue house's old second door.
	for _, pt := range []mapkit.V2{{0, 576}, {0, -576}, {-1024, 280}, {-1024, -280}, {1024, 280}, {1024, -280}, {304, 736}} {
		earth := cellSig(hs, pt[0], pt[0], pt[1], pt[1])
		if !slices.ContainsFunc(earth, func(s solid) bool { return s.z0 <= bf && s.z1 >= bc }) {
			t.Errorf("old tunnel still open at (%.0f, %.0f)", pt[0], pt[1])
		}
	}
}

func TestWeaponPickupPositionsAreDistinct(t *testing.T) {
	g := &gen{}
	g.weaponsAndSpawns()
	placed := map[mapkit.V3]string{}
	for _, it := range g.items {
		if !strings.HasPrefix(it.cls, "weapon_") {
			continue
		}
		pos := mapkit.V3{it.x, it.y, it.z}
		if other, ok := placed[pos]; ok {
			t.Errorf("%s and %s share a pickup position at %v", other, it.cls, pos)
		}
		placed[pos] = it.cls
	}
}
