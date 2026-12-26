package main

import (
	"math"
	"path/filepath"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

const (
	boxPrefix   = "ue_box_"
	guestJoined = "ue_joined"
	guestSign   = "UE_GUEST"
	machineFace = "UE_BOX_"
)

// Battery-powered countertop gadgets. The alternate animation lives on
// the button itself so a late joiner sees the same cycle as everyone else.
type gadget struct {
	title, idle, active, hint string
	sound                     int
}

var gadgets = map[string]gadget{
	"N0": {"COIN SORTER", "25 c", "FREE PLAY", "The change jar is empty. Someone played Snow Invaders three times.", 13},
	"N1": {"WEATHER FAX", "CHANNEL 9", "UV ALERT", "Night watch log. During a power cut, step on the film behind the fridge.", 9},
	"N2": {"LAN ROUTER", "32 / 32", "RETRY ...", "Help desk tip. Try rebooting three times, then check the LAN stage.", 4},
	"N3": {"MIST TIMER", "FERNS", "WATERING", "These ferns have had more showers than the entire LAN party.", 1},
	"S0": {"TOWER RADIO", "STANDBY", "GO AROUND", "Flight 33, please clear the roof. There is a snowman in your seat.", 3},
	"S1": {"FILM SCAN", "NEGATIVE", "EXPOSED", "Frame 33 only develops in the dark. Try the film by the back window.", 21},
	"S2": {"TOAST OVEN", "PREHEAT", "TOASTED", "32 cookies passed inspection. The sample size was 32.", 1},
	"S3": {"GOAL TIMER", "00 : 01", "OT   4 - 3", "Goal awarded to Slosh. Video review finds six skates and one carrot.", 11},
	"E":  {"TAPE DECK", "SIDE B", "REWIND", "A message from next door. We love the band. We also love sleep.", 2},
}

func (g *gen) gadgets() {
	for _, h := range layout.Houses {
		k := houseKit{g, h}
		id := h.Name
		item := gadgets[id]
		button := boxPrefix + id
		event := button + "_click"
		k.s("+0"+machineFace+id, 201, -198, 36, 237, -154, 68, "w", &g.scratch, texMetal)
		g.bent("func_button", g.takeScratch(), "targetname", button, "target", event, "spawnflags", 1, "wait", 5, "sounds", item.sound)
		x, y := k.world(175, -169)
		g.light(x, y, 77, [3]int{255, 227, 175}, 72)
		g.point("game_text", x, y, 60, "targetname", event, "channel", 3, "x", -1, "y", 0.72,
			"message", item.hint, "color", "255 235 182", "fadein", 0.15, "holdtime", 3.75, "fadeout", 0.35)
		switch id {
		case "N3", "S2":
			a, b := k.world(217, -177)
			g.point("env_sprite", a, b, 82, "targetname", event, "model", "sprites/"+name+"_steam.spr", "rendermode", 5,
				"renderamt", 175, "scale", 0.63, "rendercolor", map[string]string{"N3": "145 234 255", "S2": "255 184 110"}[id], "framerate", 10, "spawnflags", 2)
		case "N2":
			// A single map-wide counter can reach the threshold only once.
			g.point("game_counter", x, y, 64, "targetname", event, "health", 3, "target", guestJoined)
		}
		if _, ok := effects[id]; ok {
			g.point("ambient_generic", x, y, 62, "targetname", event, "message", name+"/box_"+id+".wav",
				"health", 5, "spawnflags", 2|16|32, "pitch", 100, "pitchstart", 100)
		}
	}
	g.bent("func_wall", []string{g.sign("+0"+guestSign, -128, iy0+2, -262, 128, iy0+5, -206, "n")}, "targetname", guestJoined)
	g.point("game_text", 0, iy0+24, -237, "targetname", guestJoined, "spawnflags", 1, "channel", 4, "x", -1, "y", 0.22,
		"message", "SLOSH connected from the driveway. Check the stage above the scoreboard!",
		"color", "134 239 255", "fadein", 0.1, "holdtime", 4, "fadeout", 0.4)
}

// Little mechanical effects, all transient and local to one kitchen.
var effects = map[string]func(t, noise float64) float64{
	"N0": func(t, n float64) float64 {
		u := math.Mod(t, 0.23)
		return math.Exp(-u*24) * (0.6*math.Sin(12900*u) + 0.35*math.Sin(18100*u) + 0.4*n)
	},
	"N3": func(t, n float64) float64 { return n * (0.6 + 0.4*math.Sin(t*19)) },
	"S0": func(t, n float64) float64 { return n*math.Pow(0.5+0.5*math.Cos(t*27), 2) + 0.06*math.Sin(2700*t) },
	"S2": func(t, n float64) float64 {
		return math.Exp(-t*4) * (math.Sin(7350*t) + 0.55*math.Sin(11140*t) + n*math.Exp(-t*20))
	},
	"S3": func(t, n float64) float64 { return math.Tanh(2*math.Sin(t*1430)+math.Sin(t*1830)) + 0.14*n },
	"E":  func(t, n float64) float64 { return 0.3*n + math.Sin(4900*t+3800*t*t)*(0.2+0.5*math.Sin(55*t)) },
}

func gadgetSounds(valve string) error {
	const rate = 22050
	for id, effect := range effects {
		s := loopNoise(rate, 265, 3700, 133)
		for j, n := range s {
			t := float64(j) / rate
			s[j] = min(1, t*140, (1-t)*9) * effect(t, n)
		}
		if err := mapkit.WriteWAVOnce(filepath.Join(valve, "sound", name, "box_"+id+".wav"), normalise(s, 0.48), rate); err != nil {
			return err
		}
	}
	return nil
}

func gadgetPanel(id string, active bool, frame int) tx.Draw {
	return func() *paint.Canvas {
		h, m := homes[id], gadgets[id]
		trim, ink := h.accent, col{15, 25, 34}
		im := paint.NewCanvas(176, 128, shade(h.fabric, 0.6))
		im.RectFillOutline(3, 3, 172, 123, h.paper, shade(h.fabric, 1.5), 3)
		im.Rect(8, 7, 167, 30, ink)
		im.Text(88, 18, m.title, col{255, 242, 206}, tx.Bold(17), "mm")
		im.RectFillOutline(8, 34, 126, 115, ink, h.fabric, 3)
		im.Rect(14, 42, 119, 106, col{22, 43, 53})
		label, c := m.idle, col{141, 221, 234}
		if active {
			label, c = m.active, col{254, 225, 102}
		}
		im.Text(67, 90, label, c, tx.Bold(15), "mm")
		icon(im, id, active, float64(frame), c)
		for j := range 4 {
			x := float64(135 + 8*j)
			im.Rect(x, 35, x+4, 51, h.fabric)
		}
		im.Ellipse(132, 57, 165, 90, ink)
		im.Ellipse(135, 58, 162, 83, trim)
		im.Ellipse(140, 61, 153, 65, shade(trim, 1.37))
		im.Rect(131, 93, 166, 115, ink)
		im.Text(148, 104, "USE", col{249, 246, 229}, tx.Bold(15), "mm")
		return im
	}
}

func icon(im *paint.Canvas, id string, active bool, f float64, c col) {
	ink := col{13, 25, 29}
	if !active {
		f = 0
	}
	switch id {
	case "N0":
		for i := range 3 {
			x := 36 + float64(i*30)
			y := 49 + math.Mod(f+float64(i), 3)*3
			im.Ellipse(x-10, y, x+10, y+19, c)
			im.Text(x, y+9, "c", ink, tx.Bold(16), "mm")
		}
	case "S0", "N1":
		for i := range 8 {
			x := float64(i*12 + 23)
			y := 58 + 9*math.Sin(float64(i)*1.3+f*1.57)
			im.Line([]float64{x, 69, x, y}, c, 5)
		}
	case "N3", "S2":
		for i := range 3 {
			x := float64(50 + i*18)
			a := math.Cos(f*1.57+float64(i)) * 4
			im.Line([]float64{x, 70, x + a, 62, x - a, 55, x, 48}, c, 3)
		}
		im.Line([]float64{34, 74, 100, 74}, c, 3)
	case "E", "S1":
		for _, x := range []float64{40, 93} {
			im.Ellipse(x-13, 48, x+13, 74, c)
			im.Ellipse(x-8, 53, x+8, 69, ink)
			im.Ellipse(x-4+4*math.Cos(f*1.57), 57+4*math.Sin(f*1.57), x+4+4*math.Cos(f*1.57), 65+4*math.Sin(f*1.57), c)
		}
		im.Line([]float64{39, 74, 94, 74}, c, 2)
	default:
		for i := range 5 {
			x := float64(23 + i*18)
			im.RectOutline(x, 52, x+13, 67, c, 2)
			if i == int(f) {
				im.Rect(x+3, 55, x+10, 64, c)
			}
		}
	}
}

func connection(active bool, frame int) tx.Draw {
	return func() *paint.Canvas {
		c := col{128, 241, 241}
		im := paint.NewCanvas(384, 80, col{16, 13, 41})
		im.RectOutline(2, 2, 381, 77, c, 3)
		if active {
			sloshFace(im, 47, 43, 26)
			im.Text(219, 29, "SLOSH   /   #33", c, tx.Bold(30), "mm")
			im.Text(221, 57, "PING  999     •     SITTING OUTSIDE", col{255, 190, 116}, tx.Bold(15), "mm")
		} else {
			im.Text(192, 30, "32 ONLINE", c, tx.Bold(29), "mm")
			im.Text(192, 56, "FOR A GUEST, RESET HOST ROUTER x3", col{255, 221, 143}, tx.Bold(16), "mm")
		}
		im.Rect(356, 12, 371, 27, []col{c, {250, 182, 50}}[frame])
		return im
	}
}

func applianceArt(add func(string, tx.Draw)) {
	for _, h := range layout.Houses {
		for f, c := range "01ABCD" {
			add("+"+string(c)+machineFace+h.Name, gadgetPanel(h.Name, f >= 2, max(0, f-2)))
		}
	}
	for f, c := range "01AB" {
		add("+"+string(c)+guestSign, connection(f >= 2, f%2))
	}
}

func init() {
	register(feature{
		name: "night shift", build: (*gen).gadgets, models: gadgetSounds, textures: applianceArt,
		views: []mapkit.View{view("guestList", 0, -220, -287, 0, iy0, -260)},
	})
}
