package main

import (
	"strings"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

const (
	gridCase        = "STREET_XFMR"
	gridLamps       = "building_mains"
	gridOff         = "building_power_out"
	gridOn          = "building_power_back"
	blackoutSeconds = 30
)

func (g *gen) gridLight(x, y, z float64, rgb [3]int, brightness int) {
	g.lightNamed(x, y, z, rgb, brightness, gridLamps)
}

// Use the same calibrated RGB values as the ordinary texture lights. SDHLT bakes
// light_surface into a named style, including light emitted by the fixture itself.
func switchedTexlights(info string) string {
	var styled strings.Builder
	for _, ent := range bspfile.ParseEntities(info) {
		for _, glow := range emissive() {
			if intensity := ent.Get(glow.Name); intensity != "" {
				styled.WriteString(mapkit.Point("light_surface", 0, 0, hf+90, "_tex", glow.Name, "_light", intensity, "targetname", gridLamps))
			}
		}
	}
	return styled.String()
}

func (g *gen) neighborhoodGrid() {
	const x, y = -835, 410
	point := func(class string, keys ...any) { g.point(class, x, y, 80, keys...) }
	live := "+0" + gridCase
	g.bent("func_button", []string{g.box(x-35, y-30, 0, x+35, y+30, 72, live,
		mapkit.Sides{Top: mapkit.T(texMetal)})}, "targetname", "street_transformer", "target", "transformer_trip", "health", 1, "wait", blackoutSeconds, "spawnflags", 1)
	point("multi_manager", "targetname", "transformer_trip", gridOff, 0, "transformer_flash", 0, gridOn, blackoutSeconds)
	point("env_explosion", "targetname", "transformer_flash", "iMagnitude", 90, "spawnflags", 3)
	point("env_global", "targetname", gridOff, "globalstate", "jc_mains", "initialstate", 1, "triggermode", 0, "spawnflags", 1)
	point("env_global", "targetname", gridOn, "globalstate", "jc_mains", "triggermode", 1)
	point("multisource", "targetname", "grid_online", "globalstate", "jc_mains")
	relay := func(name, target string, state int) {
		point("trigger_relay", "targetname", name, "target", target, "triggerstate", state)
	}
	g.bent("func_illusionary", g.tvScreens, "targetname", "tv_blackout", "zhlt_noclip", 1, "rendermode", 2, "renderamt", 0)
	point("env_render", "targetname", gridOff, "target", "tv_blackout", "spawnflags", 13, "renderamt", 255)
	point("env_render", "targetname", gridOn, "target", "tv_blackout", "spawnflags", 13, "renderamt", 0)
	relay(gridOff, gridLamps, 0)
	relay(gridOn, gridLamps, 1)
	relay(gridOff, emergencyCircuit, 1)
	relay(gridOn, emergencyCircuit, 0)
	// A switch remembers its mechanical position even during an outage. It can
	// change the actual light only on live mains. Restore only switches left on.
	circuit := func(sw string) {
		lamps, pref := sw+"_lamps", "jc_"+sw
		point("env_global", "targetname", sw, "globalstate", pref, "initialstate", 1, "triggermode", 3, "spawnflags", 1)
		point("multisource", "targetname", sw+"_wanted", "globalstate", pref)
		point("game_counter", "targetname", sw, "master", "grid_online", "health", 1, "spawnflags", 2, "target", lamps)
		relay(gridOff, lamps, 0)
		point("game_counter", "targetname", gridOn, "master", sw+"_wanted", "health", 1, "spawnflags", 2, "target", lamps)
	}
	for _, h := range layout.Houses {
		circuit("lights_" + h.Name)
		if h.HasBasement() {
			circuit("bsmt_" + h.Name)
		}
	}
}

func burnedTransformer() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{42, 39, 40})
	for i := range 7 {
		x := float64(6 + i*8)
		im.Line([]float64{x, 0, x - 4, 12, x + 1, 19}, col{22, 23, 24}, 2)
	}
	im.Rect(2, 24, 62, 48, col{25, 23, 23})
	im.Text(32, 30, "OFFLINE", col{246, 157, 65}, tx.Bold(12), "mm")
	im.Text(32, 43, "AUTO RESET 30s", col{200, 177, 142}, tx.Bold(6), "mm")
	return im
}

func init() {
	register(feature{name: "street transformer", textures: func(add func(string, tx.Draw)) {
		for _, f := range []string{"+0", "+1"} {
			add(f+gridCase, transformer)
		}
		for _, f := range []string{"+A", "+B"} {
			add(f+gridCase, burnedTransformer)
		}
	}})
}
