package main

import "fmt"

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
func (g *gen) roomSound(k houseKit, x, y, z float64, name string, volume int) {
	px, py := k.world(x, y)
	g.point("ambient_generic", px, py, z, "message", fmt.Sprintf("justincon_2026/%s.wav", name),
		"health", volume, "spawnflags", 2, "pitch", 100, "pitchstart", 100)
}
