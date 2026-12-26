package main

import (
	"strconv"
	"strings"
	"testing"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

func afterHoursEntities() []bspfile.Entity {
	sizes := map[string][2]int{}
	for _, tex := range textureList() {
		sizes[tex.Name] = [2]int{128, 128}
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	g.fronts()
	g.bypass()
	g.gadgets()
	g.exposure()
	g.visitors()
	g.neighborhoodGrid()
	es := bspfile.ParseEntities(strings.Join(g.ents, ""))
	for _, ent := range g.bents {
		head, _, _ := strings.Cut(ent, "\n{")
		es = append(es, bspfile.ParseEntities(head+"\n}")...)
	}
	return es
}

func TestFrontSelector(t *testing.T) {
	es := afterHoursEntities()
	requireArmoryEntities(t, es, 1, "classname", "env_beam", "targetname", drawFront, "damage", "1", "LightningStart", drawStart, "LightningEnd", drawEnd)
	requireArmoryEntities(t, es, 4, "classname", "info_target", "targetname", drawEnd)
	for _, f := range forecast {
		requireArmoryEntities(t, es, 1, "classname", "func_button", "target", f.name, "health", "1")
		requireArmoryEntities(t, es, 1, "classname", "multi_manager", "targetname", f.name, drawFront, "1", drawFront+"#2", strconv.Itoa(f.duration))
		if len(f.events)/2+2 > 16 {
			t.Fatalf("%s exceeds the stock multi_manager limit", f.name)
		}
		last := ""
		drift := false
		for i := 0; i < len(f.events); i += 2 {
			target, ok := f.events[i].(string)
			if !ok {
				t.Fatal("invalid target")
			}
			key, _, _ := strings.Cut(target, "#")
			var time float64
			switch v := f.events[i+1].(type) {
			case int:
				time = float64(v)
			case float64:
				time = v
			default:
				t.Fatal("unexpected timing")
			}
			if time >= float64(f.duration) {
				t.Fatalf("%s leaks into the next front", key)
			}
			switch key {
			case swirl, blizzard, veil, calm:
				last = key
			case driftOn:
				drift = true
			case driftOff:
				drift = false
			}
		}
		if last != calm || drift {
			t.Fatalf("weather was not reset by %s", f.name)
		}
	}
}

func TestBackupRelaysAndPhotoExits(t *testing.T) {
	es := afterHoursEntities()
	requireArmoryEntities(t, es, 1, "classname", "func_button", "targetname", xfmr, "wait", "31")
	requireArmoryEntities(t, es, 1, "classname", "multi_manager", "targetname", "transformer_trip", gridOff, "0", restoreRequest, "30")
	requireArmoryEntities(t, es, 1, "classname", "game_counter", "targetname", restoreRequest, "master", backupMaster, "target", gridOn, "health", "1", "spawnflags", "2")
	requireArmoryEntities(t, es, 1, "target", gridOn)
	requireArmoryEntities(t, es, 1, "classname", "multisource", "targetname", backupMaster, "globalstate", backupState)
	requireArmoryEntities(t, es, 2, "classname", "func_button", "target", restoreRequest, "master", backupMaster)
	requireArmoryEntities(t, es, 4, "classname", "func_wall", "targetname", backupStatus)
	for _, id := range []string{"N1", "S1"} {
		requireArmoryEntities(t, es, 1, "classname", "trigger_teleport", "target", "ue_lab_"+id, "master", backupMaster)
		requireArmoryEntities(t, es, 1, "classname", "trigger_teleport", "target", "ue_yard_"+id, "master", "")
		for _, prefix := range []string{"ue_lab_", "ue_yard_"} {
			requireArmoryEntities(t, es, 1, "classname", "info_teleport_destination", "targetname", prefix+id)
		}
	}
}

func TestGuestAndKitchenUse(t *testing.T) {
	es := afterHoursEntities()
	for _, h := range layout.Houses {
		name := boxPrefix + h.Name
		requireArmoryEntities(t, es, 1, "classname", "func_button", "targetname", name, "wait", "5", "spawnflags", "1", "target", name+"_click")
		requireArmoryEntities(t, es, 1, "classname", "game_text", "targetname", name+"_click", "spawnflags", "")
	}
	requireArmoryEntities(t, es, 1, "classname", "game_counter", "targetname", boxPrefix+"N2_click", "target", guestJoined, "health", "3", "spawnflags", "")
	requireArmoryEntities(t, es, 1, "classname", "func_wall", "targetname", guestJoined)
	for _, id := range gardens {
		requireArmoryEntities(t, es, 1, "classname", "env_sprite", "targetname", visitor+id, "spawnflags", "")
		requireArmoryEntities(t, es, 1, "classname", "multi_manager", "targetname", knock+id, visitor+id, "0", visitor+id+"#2", "11")
	}
}
