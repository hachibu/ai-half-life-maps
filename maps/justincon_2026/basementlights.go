package main

import (
	"fmt"
	"path/filepath"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
)

// roomLight is one of the room's switchable lights (z is absolute).
func (g *gen) roomLight(k houseKit, x, y, z float64, rgb [3]int, i int) {
	px, py := k.world(x, y)
	g.lightNamed(px, py, z, rgb, i, "bsmt_"+k.h.Name+"_lamps")
}

// roomSwitch puts the room's light switch on the basement's front wall, beside the door at local x.
func (g *gen) roomSwitch(k houseKit, x float64) {
	k.s(anim(0, texLSwitch), x, -208, bf+50, x+6, -206, bf+62, "n", &g.scratch, texTrim)
	g.bent("func_button", g.takeScratch(), "target", "bsmt_"+k.h.Name, "spawnflags", 1+32, "sounds", 0)
}

// roomSound is a quiet looping sound at local (x, y) in the room; volume 1 to 10, a small radius so the next room doesn't hear it.
func (g *gen) roomSound(k houseKit, x, y, z float64, name string, volume int) {
	px, py := k.world(x, y)
	g.point("ambient_generic", px, py, z, "message", fmt.Sprintf("justincon_2026/%s.wav", name),
		"health", volume, "spawnflags", 2, "pitch", 100, "pitchstart", 100)
}

// One battery circuit serves the three approaches and the LAN floor. Its named
// lightstyle is baked separately and starts dark until the transformer trips.
const emergencyCircuit = "basement_emergency"

func (g *gen) emergencyLights() {
	light := func(x, y, z float64, power int) {
		g.point("light", x, y, z, "targetname", emergencyCircuit, "spawnflags", 1,
			"_light", fmt.Sprintf("255 62 45 %d", dimBasement(z, power, basementEmergencyDim)))
	}
	// Ceiling fixtures in the low rooms and passages. The red lens is a matte
	// surface, so it reflects its own battery light only when that circuit runs.
	ceiling := func(x, y, z float64, power int) {
		g.point("env_sprite", x, y, z-4, "model", emergencyFixture, "spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
		light(x, y, z-12, power)
	}
	for _, h := range layout.Houses {
		if !h.HasBasement() {
			continue
		}
		x, y := layout.L2W(h, -54, 90)
		ceiling(x, y, -16, 108)
		x, y = layout.L2W(h, 10, -148)
		ceiling(x, y, -16, 105)
		x, y = layout.L2W(h, 72, 169)
		light(x, y, -26, 65)
	}
	for _, p := range [][2]float64{{-1152, 712}, {-1152, 432}, {-1152, 162}, {-1124, 0}, {-909, 0}, {919, 0}, {1148, 0}} {
		ceiling(p[0], p[1], bc, 96)
	}
	light(512, 734, -102, 87)
	light(512, 524, -224, 92)
	// Low level pools pick out the aisles, the three stair landings, and the
	// door to the server room between banks of otherwise dark monitors.
	for _, p := range [][3]float64{
		{-778, 4, bf + 68},
		{-783, 185, -242},
		{-761, 329, hf + 82},
		{778, -4, bf + 68},
		{783, -185, -242},
		{761, -329, hf + 82},
		{512, 334, -253},
		{330, 335, -342},
		{-647, -116, hf + 84},
		{-365, 42, hf + 92},
		{0, 45, hf + 92},
		{365, 42, hf + 92},
		{647, 115, hf + 84},
		{-432, 306, hf + 84},
		{0, 306, hf + 84},
		{-445, -288, hf + 84},
		{0, -265, hf + 100},
		{425, -288, hf + 84},
	} {
		light(p[0], p[1], p[2], 155)
	}
	ceiling((srvX0+srvX1)/2, (srvY0+srvY1)/2, srvZ1, 94)
	ceiling(slX, slY, slZ1, 96)
}

const emergencyFixture = "models/justincon_2026/emergency_lamp.mdl"

func writeEmergencyFixture(valve string) error {
	mdl := propModel("emergency_lamp.mdl", "s", func(m *smMesh) {
		m.sbox(-10, 10, -5, 5, 0, 4, sbGrey)
		m.sbox(-8, 8, -4, 4, -1, 0, sbRed)
		for x := -6.0; x <= 6; x += 4 {
			m.sbox(x-0.4, x+0.4, -4, 4, -1.4, -1, sbGrey)
		}
	})
	mdl.Tex = suburbTexture()
	return mdl.WriteMDL(filepath.Join(valve, emergencyFixture))
}

func init() {
	register(feature{
		name: "basement emergency lighting", build: (*gen).emergencyLights, models: writeEmergencyFixture,
		views: []mapkit.View{view("basementAisle", 28, 182, hf+64, -186, -238, hf+73)},
	})
}
