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
	want := map[string]int{"": len(layout.Houses), "band_music": 1, "juke_music": 1}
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
