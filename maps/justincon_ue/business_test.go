package main

import (
	"strings"
	"testing"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

// Exercise the actual generator. A threaded manager, a missing return pulse,
// or another input can silently break a multisource in multiplayer.
func TestSloshTrail(t *testing.T) {
	sizes := make(map[string][2]int)
	for _, tex := range textureList() {
		sizes[tex.Name] = [2]int{64, 64}
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	g.snowmanTrail()
	es := bspfile.ParseEntities(strings.Join(g.ents, ""))
	for _, brush := range g.bents {
		head, _, _ := strings.Cut(brush, "\n{")
		es = append(es, bspfile.ParseEntities(head+"\n}")...)
	}

	for _, shop := range []string{"comic", "tape", "pit", "taco"} {
		id := sloshPrefix + shop
		requireArmoryEntities(t, es, 1, "classname", "func_button", "targetname", id, "target", id+"_start",
			"spawnflags", "1", "wait", "60.5")
		requireArmoryEntities(t, es, 1, "classname", "multi_manager", "targetname", id+"_start", "spawnflags", "",
			sloshGate, "0", sloshGate+"#2", "60", id+"_clue", "0")
		requireArmoryEntities(t, es, 1, "classname", "game_text", "targetname", id+"_clue", "spawnflags", "")
	}
	requireArmoryEntities(t, es, 4, "classname", "multi_manager", sloshGate, "0")
	requireArmoryEntities(t, es, 0, "target", sloshGate)
	requireArmoryEntities(t, es, 1, "classname", "multisource", "targetname", sloshGate, "target", sloshOnce)
	requireArmoryEntities(t, es, 1, "classname", "game_counter", "targetname", sloshOnce, "health", "1", "spawnflags", "", "target", sloshShow)
	requireArmoryEntities(t, es, 1, "target", sloshShow)
	requireArmoryEntities(t, es, 2, "classname", "func_wall", "targetname", sloshShow)
	requireArmoryEntities(t, es, 1, "classname", "game_text", "targetname", sloshShow, "spawnflags", "1")
	requireArmoryEntities(t, es, 1, "classname", "env_sprite", "targetname", sloshPrefix+"pit_clue", "spawnflags", "2")
}
