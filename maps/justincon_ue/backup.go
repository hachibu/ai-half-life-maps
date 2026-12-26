package main

import (
	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

const (
	restoreRequest = "ue_restore"
	backupMaster   = "ue_isdark"
	backupState    = "ue_battery"
	backupStatus   = "ue_meter"
	backupButton   = "UE_BYPASS"
	backupMeter    = "UE_METER"
)

// Both panels and the 30-second timer pass through the same interlock.
// Duplicate On events would toggle the remembered room lights off again.
// gridOn drops the master synchronously, before a second Use can fire.
// The transformer stays latched for 31 s even after an early restoration,
// so an old automatic reset cannot spill into a subsequent blackout.
func (g *gen) bypass() {
	point := func(cls string, args ...any) { g.point(cls, -835, 410, 88, args...) }
	point("env_global", "targetname", gridOff, "globalstate", backupState, "initialstate", 0, "triggermode", 1, "spawnflags", 1)
	point("env_global", "targetname", gridOn, "globalstate", backupState, "triggermode", 0)
	point("multisource", "targetname", backupMaster, "globalstate", backupState)
	point("game_counter", "targetname", restoreRequest, "health", 1, "master", backupMaster, "target", gridOn, "spawnflags", 2)
	point("trigger_relay", "targetname", gridOff, "target", backupStatus, "triggerstate", 1)
	point("trigger_relay", "targetname", gridOn, "target", backupStatus, "triggerstate", 0)
	point("game_text", "targetname", gridOff, "message", "POWER CUT   /   USE bypass in the blue or white kitchen. Auto reset in 30s.",
		"channel", 4, "x", -1, "y", 0.17, "color", "255 193 100", "fadein", 0.2, "fadeout", 0.6, "holdtime", 4, "spawnflags", 1)
	for _, id := range []string{"N2", "S2"} {
		k := houseKit{g, houseNamed(id)}
		// The TV ends at x=40 through the thin partition. This cabinet
		// puts a standing user at x>=108, beyond its 64-unit Use radius.
		k.b(56, -191, 0, 88, -141, 92, texMetal, nil)
		k.s(backupButton, 88, -191, 42, 93, -141, 76, "e", &g.scratch, texMetal)
		g.bent("func_button", g.takeScratch(), "target", restoreRequest, "master", backupMaster, "spawnflags", 1, "sounds", 21, "wait", 1)
		k.s("+0"+backupMeter, 88, -191, 76, 92, -141, 92, "e", &g.scratch, texMetal)
		g.bent("func_wall", g.takeScratch(), "targetname", backupStatus)
		x, y := layout.L2W(k.h, 124, -166)
		// Independent pilot lamp: players can read the labels with both
		// the mains and the kitchen light switch off.
		g.light(x, y, 87, [3]int{217, 240, 255}, 96)
	}
}

func bypassPlate() *paint.Canvas {
	im := noiseTex(192, 128, 1, 0.4, 0.75, col{39, 51, 65}, col{76, 93, 99})()
	yellow := col{255, 207, 69}
	coal := col{24, 30, 34}
	im.Rect(4, 4, 187, 123, coal)
	for i := range 10 {
		x := float64(5 + 18*i)
		im.Polygon([]float64{x, 6, x + 8, 6, x + 16, 16, x + 8, 16}, yellow)
	}
	im.Text(96, 35, "GRID BYPASS", yellow, tx.Bold(22), "mm")
	im.Rect(22, 52, 169, 96, col{116, 37, 24})
	im.Rect(27, 54, 164, 87, col{215, 65, 37})
	im.Line([]float64{27, 55, 163, 55}, col{255, 165, 103}, 3)
	im.Text(96, 70, "USE", col{255, 253, 227}, tx.Bold(25), "mm")
	im.Text(96, 109, "DURING BLACKOUT", col{230, 237, 228}, tx.Bold(14), "mm")
	return im
}

func init() {
	register(feature{
		name: "kitchen bypass", build: (*gen).bypass,
		textures: func(add func(string, tx.Draw)) {
			add(backupButton, bypassPlate)
			for _, s := range []string{"+0", "+1"} {
				add(s+backupMeter, breakerTile("ONLINE", true))
			}
			for _, s := range []string{"+A", "+B"} {
				add(s+backupMeter, plate("ON BATTERY", col{255, 187, 58}, col{93, 26, 10}, 18))
			}
		},
		views: []mapkit.View{view("blueBypass", 550, 890, 67, 476, 890, 68), view("southBypass", 218, -890, 67, 292, -890, 68)},
	})
}
