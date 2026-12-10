package main

import (
	"strings"
	"testing"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

func armoryEntities() []bspfile.Entity {
	sizes := make(map[string][2]int)
	for _, texture := range textureList() {
		sizes[texture.Name] = [2]int{64, 64}
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	g.restoreThePower()
	ents := bspfile.ParseEntities(strings.Join(g.ents, ""))
	for _, brush := range g.bents {
		header, _, _ := strings.Cut(brush, "\n{")
		ents = append(ents, bspfile.ParseEntities(header+"\n}")...)
	}
	return ents
}

// requireArmoryEntities matches the generated keyvalues, including an empty value for an absent flag.
func requireArmoryEntities(t *testing.T, es []bspfile.Entity, count int, kv ...string) {
	t.Helper()
	if len(kv)%2 != 0 {
		t.Fatal("armory entity matcher expects key/value pairs")
	}
	matches := 0
	for _, e := range es {
		matched := true
		for pairs := kv; len(pairs) >= 2; pairs = pairs[2:] {
			if e.Get(pairs[0]) != pairs[1] {
				matched = false
				break
			}
		}
		if matched {
			matches++
		}
	}
	if matches != count {
		t.Fatalf("%v: found %d matching entities, want %d", kv, matches, count)
	}
}

func TestArmoryRequiresThreeDifferentBreakers(t *testing.T) {
	es := armoryEntities()
	for _, key := range []string{"garage", "arcade", "street"} {
		credit, posted, badge := key+"_credit", key+"_posted", "board_"+key
		requireArmoryEntities(t, es, 1, "classname", "func_button", "target", credit)
		// A game_counter hits its limit on equality, so subsequent presses at a
		// credited breaker contribute nothing until the game_counter_set resets it.
		requireArmoryEntities(t, es, 1, "classname", "game_counter", "targetname", credit, "health", "1", "target", posted, "spawnflags", "")
		requireArmoryEntities(t, es, 1, "classname", "multi_manager", "targetname", posted, "breaker_credit", "0", badge, "0")
		requireArmoryEntities(t, es, 1, "classname", "func_wall", "targetname", badge)
		requireArmoryEntities(t, es, 1, "classname", "trigger_relay", "targetname", "breaker_reset", "target", badge, "triggerstate", "0")
		requireArmoryEntities(t, es, 1, "classname", "game_counter_set", "targetname", "breaker_reset", "target", credit, "frags", "0")
	}
	requireArmoryEntities(t, es, 1, "classname", "game_counter", "targetname", "breaker_credit", "target", "power_mm", "health", "3", "spawnflags", "2")
}

func TestArmoryWindowAndExit(t *testing.T) {
	es := armoryEntities()
	requireArmoryEntities(t, es, 1, "classname", "multi_manager", "targetname", "power_mm", "server_door", "1.5",
		"armory_live", "2.5", "armory_live#2", "22.5", "board_armory", "2.5", "board_armory#2", "22.5", "msg_power", "2.5", "breaker_reset", "45")
	requireArmoryEntities(t, es, 1, "classname", "func_wall", "targetname", "board_armory")
	requireArmoryEntities(t, es, 1, "classname", "func_door", "targetname", "server_door", "wait", "20")
	requireArmoryEntities(t, es, 0, "target", "server_door") // no inside switch can open the door for a player outside
	requireArmoryEntities(t, es, 1, "classname", "multisource", "targetname", "armory_live")
	requireArmoryEntities(t, es, 1, "target", "armory") // only the powered counter grants a full kit
	requireArmoryEntities(t, es, 1, "classname", "game_counter", "targetname", "armory_request", "master", "armory_live",
		"target", "armory", "health", "1", "spawnflags", "2")
	requireArmoryEntities(t, es, 1, "classname", "func_button", "target", "armory_request")
	requireArmoryEntities(t, es, 1, "classname", "game_player_equip", "targetname", "armory", "spawnflags", "1", weaponEgon, "1")
	requireArmoryEntities(t, es, 1, "classname", "game_player_equip", "targetname", "", weaponEgon, "", "weapon_crowbar", "1")
	requireArmoryEntities(t, es, 1, "classname", "trigger_teleport", "target", "armory_exit", "master", "")
	requireArmoryEntities(t, es, 1, "classname", "info_teleport_destination", "targetname", "armory_exit")
}
