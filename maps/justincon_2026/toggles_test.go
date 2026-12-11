package main

import (
	"reflect"
	"strings"
	"testing"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

// A toggling button with wait=-1 sets GoldSrc's stay-pushed flag on spawn. Its
// first use works, but ButtonUse then ignores every subsequent press.
func TestReusableControls(t *testing.T) {
	sizes := make(map[string][2]int)
	for _, texture := range textureList() {
		sizes[texture.Name] = [2]int{64, 64}
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	want := map[string]int{"": len(layout.Houses) - 2, "battleaxe_tv_N0": 1, "battleaxe_tv_N2": 1, "band_music": 1, "juke_music": 1}
	for _, h := range layout.Houses {
		g.house(h)
		want["lights_"+h.Name] = 1
		if h.HasBasement() {
			want["bsmt_"+h.Name] = 1
		}
	}
	g.arcadeRoom()
	g.bandRoom()
	g.jukebox()
	got := make(map[string]int)
	for _, brush := range g.bents {
		head, _, _ := strings.Cut(brush, "\n{")
		entity := bspfile.ParseEntities(head + "\n}")[0]
		if entity.Get("classname") != "func_button" || entity.Get("spawnflags") != "33" {
			continue
		}
		target := entity.Get("target")
		if entity.Get("wait") == "-1" {
			t.Errorf("control for %q stays pushed after the first use", target)
		}
		got[target]++
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("reusable controls by target: got %v, want %v", got, want)
	}
}

// GoldSrc's env_global mode 3 toggles a stored preference. Mode 2 permanently
// kills it, which only becomes apparent after a second switch press and outage.
func TestBlackoutRetainsReusableRoomSwitches(t *testing.T) {
	g := &gen{Maker: &mapkit.Maker{Scale: scale}}
	g.neighborhoodGrid()
	prefs := 0
	for _, block := range g.ents {
		for _, e := range bspfile.ParseEntities(block) {
			if e.Get("classname") != "env_global" || e.Get("globalstate") == "jc_mains" {
				continue
			}
			prefs++
			if e.Get("triggermode") != "3" || e.Get("initialstate") != "1" || e.Get("spawnflags") != "1" {
				t.Errorf("switch %q does not retain a reusable, initially on state", e.Get("targetname"))
			}
		}
	}
	if prefs != 12 {
		t.Errorf("wanted 9 house and 3 basement switches, found %d", prefs)
	}
}

// The battery circuit must be dark on a fresh map and accept an explicit
// inverse of mains on every trip and restoration, including consecutive outages.
func TestBasementEmergencyCircuit(t *testing.T) {
	g := &gen{Maker: &mapkit.Maker{Scale: scale}}
	g.emergencyLights()
	g.neighborhoodGrid()
	relays := map[string]string{}
	lamps := 0
	for _, entity := range bspfile.ParseEntities(strings.Join(g.ents, "")) {
		switch {
		case entity.Get("classname") == "light" && entity.Get("targetname") == emergencyCircuit:
			lamps++
			if entity.Get("spawnflags") != "1" {
				t.Errorf("battery lamp at %s starts on", entity.Get("origin"))
			}
		case entity.Get("classname") == "trigger_relay" && entity.Get("target") == emergencyCircuit:
			relays[entity.Get("targetname")] = entity.Get("triggerstate")
		}
	}
	if lamps == 0 || !reflect.DeepEqual(relays, map[string]string{gridOff: "1", gridOn: "0"}) {
		t.Errorf("found %d battery lamps and transformer relays %v", lamps, relays)
	}
}
