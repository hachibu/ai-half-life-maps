package main

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

type boardingEntities []bspfile.Entity

func generatedBoarding() boardingEntities {
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: map[string][2]int{texBoardSign: {128, 64}, boardNow: {128, 32}}}}
	g.planeTrack()
	g.boarding()
	var es boardingEntities
	for _, s := range append(g.ents, g.bents...) {
		if h, _, hasBrush := strings.Cut(s, "\n{\n"); hasBrush {
			s = h + "\n}"
		}
		es = append(es, bspfile.ParseEntities(s)...)
	}
	return es
}

// GoldSrc takes the first entity with the master's name, so the name must be unique.
func (es boardingEntities) named(t *testing.T, name, class string) bspfile.Entity {
	t.Helper()
	var found []bspfile.Entity
	for _, e := range es {
		if e.Get("targetname") == name {
			found = append(found, e)
		}
	}
	if len(found) != 1 || found[0].Get("classname") != class {
		t.Fatalf("expected unique %s named %s, found %v", class, name, found)
	}
	return found[0]
}

func (es boardingEntities) toggle(t *testing.T, dispatch string, state map[string]bool) {
	t.Helper()
	m := es.named(t, dispatch, "multi_manager")
	for gate := range state {
		if m.Has(gate) {
			if !m.Has(gate + "_light") {
				t.Fatalf("gate %s has no boarding signal", gate)
			}
			state[gate] = !state[gate]
			return
		}
	}
	t.Fatalf("%s does not toggle a station", dispatch)
}

func checkArrival(t *testing.T, dst bspfile.Entity, node int) float64 {
	t.Helper()
	var x, y, z float64
	if _, err := fmt.Sscan(dst.Get("origin"), &x, &y, &z); err != nil {
		t.Fatal(err)
	}
	if z < plZ0 || z+72 >= plZ1 {
		t.Fatalf("arrival height %g", z)
	}
	for _, j := range []int{node, (node + 1) % layout.FlightNodes} {
		px, py := layout.FlightTrackPoint(j)
		reach := math.Abs(x-px) + layout.FlightSpeed*.1 + 16
		rampHeight := plZ0 + max(0, reach-cockpitRampStart)*64/(plX1-cockpitRampStart)
		if z < rampHeight {
			t.Fatalf("arrival at %g intersects the cockpit ramp at %g during node %d", z, rampHeight, j)
		}
		if reach >= plX1 || math.Abs(y-py)+16 >= plY-22 {
			t.Fatalf("hull at (%g,%g) outside cabin aisle at node %d", x, y, j)
		}
	}
	return x
}

func (es boardingEntities) checkBoarders(t *testing.T, gate string, i int) {
	t.Helper()
	es.named(t, gate, "multisource")
	var xs []float64
	for _, portal := range es {
		if portal.Get("classname") == "trigger_teleport" && portal.Get("master") == gate {
			dst := es.named(t, portal.Get("target"), "info_teleport_destination")
			xs = append(xs, checkArrival(t, dst, i))
		}
	}
	if len(xs) != 2 || math.Abs(xs[0]-xs[1]) <= 32 {
		t.Fatalf("%s: arrivals %v do not fit two hulls", gate, xs)
	}
}

// Walk two laps through the emitted path messages. Allow for the path message firing one train tick early.
func TestPlaneBoardingWindows(t *testing.T) {
	es := generatedBoarding()
	state := map[string]bool{"board_n": false, "board_s": false}
	for _, e := range es {
		if e.Get("classname") == "trigger_auto" {
			es.toggle(t, e.Get("target"), state)
		}
	}
	for k := range 2 * layout.FlightNodes {
		i := k % layout.FlightNodes
		node := es.named(t, fmt.Sprintf("plane_p%d", i), "path_track")
		if dispatch := node.Get("message"); dispatch != "" {
			es.toggle(t, dispatch, state)
		}
		want := map[string]bool{"board_s": i == 23 || i == 0, "board_n": i == 11 || i == 12}
		for gate, open := range state {
			if open != want[gate] {
				t.Fatalf("segment %d: %s is open=%t", i, gate, open)
			}
			if open {
				es.checkBoarders(t, gate, i)
			}
		}
	}
}

func TestPlaneHasNoLoosePickups(t *testing.T) {
	sizes := make(map[string][2]int)
	for _, texture := range textureList() {
		sizes[texture.Name] = [2]int{64, 64}
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	g.jumpPlane()
	if len(g.items) != 0 {
		t.Errorf("aircraft placed loose pickups: %v", g.items)
	}
	for _, block := range g.ents {
		for _, e := range bspfile.ParseEntities(block) {
			class := e.Get("classname")
			if strings.HasPrefix(class, "weapon_") || strings.HasPrefix(class, "ammo_") || strings.HasPrefix(class, "item_") {
				t.Errorf("unexpected %s in the aircraft", class)
			}
		}
	}
}
