package main

import (
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

const (
	knock    = "ue_knock_"
	visitor  = "ue_visit_"
	guestWav = name + "/knocks.wav"
)

// All four spots are outside, on the far side of a rear window. A second
// lottery in the sealed void does not depend on which front is playing.
var gardens = [...]string{"N0", "N3", "S0", "S2"}

func guestModel(id string) string {
	return snowDir + "/slosh_" + frontFacing(houseNamed(id)) + ".mdl"
}

func (g *gen) visitors() {
	const z = -880
	g.point("info_target", 0, 0, z, "targetname", "ue_hint_origin")
	g.point("env_beam", 0, 0, z, "targetname", "ue_guest_draw", "LightningStart", "ue_hint_origin", "LightningEnd", "ue_hint_pick",
		"life", 0.2, "StrikeTime", 33, "texture", skyArc, "BoltWidth", 1, "renderamt", 0, "damage", 1, "spawnflags", 2)
	g.point("trigger_auto", 0, 0, z, "target", "ue_guest_draw", "triggerstate", 1, "delay", 17, "spawnflags", 1)
	for i, id := range gardens {
		a := float64(i*80 - 120)
		g.point("info_target", a, 200, z, "targetname", "ue_hint_pick")
		g.bent("func_button", []string{g.box(a-24, 164, z-16, a+24, 172, z+16, texMetal)},
			"target", knock+id, "health", 1, "wait", 2, "spawnflags", 1, "rendermode", 2, "renderamt", 0)
		// The model starts off. Toggle twice in eleven seconds, well before
		// the next draw. Each house hears only its own three little taps.
		k := houseKit{g, houseNamed(id)}
		x, y := k.world(-97, 267)
		g.point("multi_manager", x, y, 62, "targetname", knock+id, visitor+id, 0, visitor+id+"#2", 11)
		g.point("ambient_generic", x, y, 66, "targetname", knock+id, "message", guestWav, "health", 6, "spawnflags", 2|16|32, "pitch", 100, "pitchstart", 100)
		g.point("env_sprite", x, y, 1, "targetname", visitor+id, "model", guestModel(id), "rendermode", 0, "renderamt", 255, "framerate", 1)
	}
}

func knocks(valve string) error {
	const sr = 22050
	s := loopNoise(sr, 310, 2800, 73)
	for j, n := range s {
		t := float64(j) / sr
		s[j] = 0
		for _, d := range []float64{0, 0.21, 0.55} {
			if t >= d {
				u := t - d
				s[j] += min(1, 500*u) * (math.Exp(-31*u)*(0.72*math.Sin(1560*u)+0.35*math.Sin(2590*u)) + math.Exp(-116*u)*n)
			}
		}
	}
	if err := mapkit.WriteWAVOnce(filepath.Join(valve, "sound", guestWav), normalise(s, 0.6), sr); err != nil {
		return err
	}
	for _, id := range []string{"N0", "S0"} {
		if err := wavingGuest(frontFacing(houseNamed(id))).WriteMDL(filepath.Join(valve, guestModel(id))); err != nil {
			return err
		}
	}
	return nil
}

func wavingGuest(facing string) *mapkit.StudioModel {
	m := newProp(facing)
	m.ball(mapkit.V3{0, 0, 19}, 23)
	m.ball(mapkit.V3{0, 0, 45}, 18)
	m.cyl(17, 52, 60, smScarf)
	m.sbox(-12, -4, -19, -16, 30, 56, smScarf)
	m.ball(mapkit.V3{0, 0, 72}, 18)
	m.cyl(21, 84, 87, smCoal)
	m.cylCaps(14, 87, 105, smCoal, false)
	m.cyl(14.6, 92, 97, smScarf)
	m.cone(mapkit.V3{0, -15, 72}, mapkit.V3{11, -28, 73}, 3.5, smCarrot)
	for _, x := range []float64{-6, 6} {
		m.ball2(mapkit.V3{x, -16, 77}, 2.4, smCoal)
	}
	for j := -2; j <= 2; j++ {
		m.ball2(mapkit.V3{float64(j * 4), -16, 65 + float64(j*j)}, 1.8, smCoal)
	}
	m.stick(mapkit.V3{-12, 0, 47}, mapkit.V3{-32, -2, 33}, 3)
	m.stick(mapkit.V3{13, 0, 47}, mapkit.V3{29, -1, 54}, 3)
	m.piece()
	// Slide the wrist up the twig, with a gloved hand waving above the sill.
	m.stick(mapkit.V3{28, -1, 53}, mapkit.V3{32, -4, 72}, 3)
	m.piece()
	m.sbox(26, 39, -10, -1, 70, 84, smScarf)
	m.sbox(22, 27, -9, -2, 72, 80, smScarf)
	m.sbox(26, 39, -10, -1, 68, 71, smSnow)
	m.piece()
	for _, strip := range m.parts[len(m.parts)-1] {
		for i := range strip {
			strip[i].Bone = 1
		}
	}
	const frames = 41
	still, wave := make([]mapkit.V3, frames), make([]mapkit.V3, frames)
	for i := range wave {
		t := 2 * math.Pi * float64(i) / (frames - 1)
		wave[i] = m.turn(mapkit.V3{3 * math.Sin(2*t), 0, 1.9 * math.Sin(4*t)})
	}
	tex := snowmanTexture()
	tex.Flags = 4
	return &mapkit.StudioModel{Name: "slosh_" + facing + ".mdl", FPS: 22, Frames: frames, Bones: [][]mapkit.V3{still, wave}, Tex: tex, Parts: m.parts}
}

func init() {
	var views []mapkit.View
	for _, id := range gardens {
		views = append(views, homeView(houseNamed(id), "guestWindow", -82, 86, 66, -97, 266, 72))
	}
	register(feature{name: "three taps", build: (*gen).visitors, models: knocks, views: views})
}
