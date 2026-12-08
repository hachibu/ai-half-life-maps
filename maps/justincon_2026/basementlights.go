package main

import (
	"fmt"

	"halflifemaps/tools/mapkit"
)

// Every basement has its own colours, a light switch by the door (like the upstairs one) and a quiet ambient loop. The
// basements' lights are named bsmt_<house>, so the switch turns them off and on.

// roomLight is one of the room's switchable lights (z is absolute).
func (g *gen) roomLight(k houseKit, x, y, z float64, rgb [3]int, i int) {
	px, py := k.world(x, y)
	g.lightNamed(px, py, z, rgb, i, "bsmt_"+k.h.Name)
}

// roomSwitch puts the room's light switch on the basement's front wall, beside the door at local x.
func (g *gen) roomSwitch(k houseKit, x float64) {
	k.s(anim(0, texLSwitch), x, -208, bf+50, x+6, -206, bf+62, "n", &g.scratch, texTrim)
	g.bent("func_button", g.takeScratch(), "target", "bsmt_"+k.h.Name, "spawnflags", 1+32, "wait", -1, "sounds", 0)
}

// roomSound is a quiet looping sound at local (x, y) in the room; volume 1 to 10, a small radius so the next room doesn't hear it.
func (g *gen) roomSound(k houseKit, x, y float64, name string, volume int) {
	px, py := k.world(x, y)
	g.point("ambient_generic", px, py, bf+50, "message", fmt.Sprintf("justincon_2026/%s.wav", name),
		"health", volume, "spawnflags", 2, "pitch", 100, "pitchstart", 100)
}

// basementMood is a basement's colours, switch and sound: house name -> two light colours, the ambient loop, and whether one
// fluorescent tube flickers.
var basementMoods = map[string]struct {
	a, b    [3]int
	sound   string
	flicker bool
}{
	"N1": {[3]int{255, 150, 60}, [3]int{255, 90, 40}, "boiler", false},
	"N2": {[3]int{120, 170, 255}, [3]int{255, 110, 210}, "", false}, // the blue house keeps its fans
	"N3": {[3]int{170, 255, 220}, [3]int{90, 200, 255}, "fluoro", true},
	"S0": {[3]int{170, 110, 255}, [3]int{255, 100, 190}, "cooler", false},
	"S1": {[3]int{255, 70, 70}, [3]int{255, 170, 90}, "boiler", false},
	"S2": {[3]int{60, 220, 230}, [3]int{80, 130, 255}, "fluoro", true},
	"S3": {[3]int{255, 210, 90}, [3]int{110, 230, 120}, "cooler", false},
}

func (g *gen) basementMood(k houseKit) {
	m, ok := basementMoods[k.h.Name]
	if !ok {
		return
	}
	g.roomLight(k, -120, -60, bf+116, m.a, 170)
	g.roomLight(k, 120, -120, bf+116, m.b, 130)
	g.roomLight(k, 0, 60, bf+116, m.a, 90)
	x := 56.0
	if k.h.Blue {
		x = 0 // the blue house's doors take the wall either side
	}
	g.roomSwitch(k, x)
	if m.flicker { // a tube that stutters (a fixed lightstyle: it ignores the switch)
		fx, fy := k.world(120, 60)
		g.point("light", mapkit.Round(fx), mapkit.Round(fy), bf+120, "_light", "230 255 240 160", "style", 10)
	}
	if m.sound != "" {
		g.roomSound(k, 0, 0, m.sound, 3)
	}
}
