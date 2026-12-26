package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// A nonzero-life env_beam picks a random entity with its LightningEnd name
// on EACH strike (HL SDK CLightning::StrikeThink). Trace one point of damage
// through exactly one stationary button. All four traces are in the sealed
// void below the earth, well clear of the arcade, the sky shell and players.
// No client clocks, mods, player activators or per-frame polling required.
const (
	drawFront   = "ue_draw"
	drawStart   = "ue_origin"
	drawEnd     = "ue_pick"
	flakeGroup  = "pcs_flakes"
	driftGroup  = "ue_drift"
	driftOn     = "ue_drift_in"
	driftOff    = "ue_drift_out"
	auroraGroup = "ue_ribbon"
	gust        = "ue_gust"
	peal        = "ue_thunder"
	lightning   = "ue_bolt"
	iceFront    = "ue_ice"
	clearFront  = "ue_clear"
	lightSnow   = "ue_flurry"
	heavySnow   = "ue_blow"
	skyArc      = "sprites/justincon_ue_arc.spr"
	skyGreen    = "+0UE_SKY"
	calm        = "ue_calm"
	veil        = "ue_veil"
	swirl       = "ue_swirl"
	blizzard    = "ue_peak"
	glow        = "ue_glow"
	shimmer     = "ue_shimmer"
	fade        = "ue_fade"
	xfmr        = "street_transformer"
)

type front struct {
	name     string
	duration int
	events   []any
}

// Each manager stops the selector after a successful draw and restarts
// it after a lull. A missed trace retries after 70 s. Even a repeat of the
// same front starts after its manager has gone idle.
var forecast = [...]front{
	{lightSnow, 36, []any{swirl, 3, gust, 4, blizzard, 7, swirl + "#2", 13, calm, 19, veil, 24, calm + "#2", 31}},
	{heavySnow, 53, []any{swirl, 2, driftOn, 5, gust, 6, blizzard, 9, swirl + "#2", 15, gust + "#2", 18, blizzard + "#2", 20, swirl + "#3", 29, driftOff, 32, calm, 36}},
	{iceFront, 61, []any{swirl, 2, gust, 3, driftOn, 5, blizzard, 7, lightning, 9, xfmr, 10, peal, 10.3, lightning + "#2", 11, swirl + "#2", 21, driftOff, 26, calm, 31}},
	{clearFront, 44, []any{veil, 2, glow, 4, shimmer, 9, glow + "#2", 21, fade, 29, calm, 32}},
}

func (g *gen) fronts() {
	const z = -1080
	g.point("info_target", 0, 0, z, "targetname", drawStart)
	g.point("env_beam", 0, 0, z, "targetname", drawFront, "LightningStart", drawStart, "LightningEnd", drawEnd,
		"life", 0.2, "StrikeTime", 70, "texture", skyArc, "BoltWidth", 1, "renderamt", 0, "damage", 1, "spawnflags", 2)
	g.point("trigger_auto", 0, 0, z, "target", drawFront, "triggerstate", 1, "delay", 5, "spawnflags", 1)
	for i, f := range forecast {
		x := float64(i*80 - 120)
		g.point("info_target", x, 200, z, "targetname", drawEnd)
		g.bent("func_button", []string{g.box(x-24, 164, z-16, x+24, 172, z+16, texMetal)},
			"target", f.name, "health", 1, "wait", 2, "spawnflags", 1, "rendermode", 2, "renderamt", 0)
		keys := []any{"targetname", f.name, drawFront, 1, drawFront + "#2", f.duration}
		g.point("multi_manager", x, 120, z, append(keys, f.events...)...)
	}
	// env_render flag 13 changes only opacity. Use explicit on/off for
	// the second band so the six extra paired models disappear between storms.
	for _, v := range []struct {
		event, group string
		alpha        int
	}{
		{veil, flakeGroup, 52},
		{calm, flakeGroup, 132},
		{swirl, flakeGroup, 193},
		{blizzard, flakeGroup, 250},
		{fade, auroraGroup, 0},
		{glow, auroraGroup, 100},
		{shimmer, auroraGroup, 228},
	} {
		g.point("env_render", 0, 0, z, "targetname", v.event, "target", v.group, "spawnflags", 13, "renderamt", v.alpha)
	}
	for i, event := range []string{driftOff, driftOn} {
		g.point("trigger_relay", 0, 0, z, "targetname", event, "target", driftGroup, "triggerstate", i)
	}
	g.northernSky()
	for _, x := range []float64{-1950, 0, 1270} {
		g.point("ambient_generic", x, 0, 210, "targetname", gust, "message", name+"/squall.wav", "health", 6, "spawnflags", 4|16|32, "pitch", 100, "pitchstart", 100)
	}
	g.point("ambient_generic", 0, 710, 318, "targetname", peal, "message", name+"/thunder.wav", "health", 5, "spawnflags", 8|16|32, "pitch", 100, "pitchstart", 100)
}

func (g *gen) northernSky() {
	// One translucent ribbon with NULL back and edges, beyond the north fence.
	const y = 2450
	g.bent("func_illusionary", []string{g.Sign(skyGreen, -2360, y, 440, 2360, y+4, 1088, "s", "NULL")},
		"targetname", auroraGroup, "zhlt_noclip", 1, "rendermode", 5, "renderamt", 0)
	// The visible, harmless discharge uses independent, randomly chosen
	// endpoints. Turn it off before the next restrike. No screen fade.
	g.point("info_target", 0, 2160, 1060, "targetname", "ue_cloud")
	for _, x := range []float64{-1600, 300, 1470} {
		g.point("info_target", x, 1950, 195, "targetname", "ue_ridge")
	}
	g.point("env_beam", 0, 2060, 680, "targetname", lightning, "LightningStart", "ue_cloud", "LightningEnd", "ue_ridge",
		"life", 0.5, "StrikeTime", 7, "texture", skyArc, "BoltWidth", 26, "NoiseAmplitude", 62, "TextureScroll", 26,
		"rendercolor", "164 200 255", "renderamt", 235, "spawnflags", 2)
}

// The north curtain has two folded bands with fine vertical shafts. Taper
// both axes to black so an additive face has no visible rectangular edge.
func northernLights(frame int) tx.Draw {
	return func() *paint.Canvas {
		const w, h = 512, 128
		im := paint.NewCanvas(w, h, col{})
		phase := float64(frame) * math.Pi / 5
		for x := range w {
			u := float64(x) / w
			a := u * 2 * math.Pi
			fold := a*3 + 0.8*math.Sin(a*4+0.19*math.Cos(phase))
			hem := 78 + 14*math.Sin(fold) + 8*math.Cos(a*7+0.12*math.Sin(phase))
			edge := math.Pow(math.Sin(a/2), 0.65)
			ray := 0.7 + 0.19*math.Cos(87*a+fold) + 0.11*math.Sin(143*a+math.Cos(phase))
			for y := range h {
				d := hem - float64(y)
				k := edge * ray * math.Exp(-math.Abs(d)/26) * tx.Smooth(-6, 4, d) * tx.Smooth(0, 26, float64(y))
				b := edge * math.Exp(-math.Abs(d-28-12*math.Sin(a*3))/13) * tx.Smooth(0, 32, float64(y))
				im.Set(x, y, col{50*k + 77*b, 255*k + 42*b, 160*k + 142*b})
			}
		}
		return im
	}
}

// Two short, non-looping local effects. No persistent sound state to drift
// when a client joins in the middle of a weather cycle.
func weatherMedia(valve string) error {
	const sr = 22050
	for i, file := range []string{"squall", "thunder"} {
		n := sr * 7
		bass := loopNoise(n, 38, 155, 120+uint64(i))
		mid := loopNoise(n, 310, 1050, 221)
		high := loopNoise(n, 1800, 5000, 222)
		for j := range bass {
			t := float64(j) / sr
			env := math.Pow(math.Sin(math.Pi*t/7), 2)
			if i == 0 {
				bass[j] = env * (0.55*bass[j] + 0.32*mid[j] + 0.2*high[j]*env)
			} else {
				r := math.Exp(-1.1*t) + 0.56*math.Exp(-2*math.Abs(t-1.15)) + 0.3*math.Exp(-1.5*math.Abs(t-2.9))
				bass[j] = min(1, t*90) * (r*bass[j] + 0.5*math.Exp(-12*t)*(mid[j]+high[j]))
			}
		}
		if err := mapkit.WriteWAVOnce(filepath.Join(valve, "sound", name, file+".wav"), normalise(bass, 0.74), sr); err != nil {
			return err
		}
	}
	var pal [256][3]uint8
	for i := range pal {
		pal[i] = [3]uint8{uint8(i), uint8(i), uint8(i)}
	}
	pixels := make([]byte, 32*32)
	for i := range pixels {
		pixels[i] = byte(255 * math.Exp(-math.Pow((float64(i/32)-15.5)/6, 2)))
	}
	return mapkit.WriteSPR(filepath.Join(valve, skyArc), 32, 32, [][]byte{pixels}, pal, 16)
}

func init() {
	register(feature{name: "winter fronts", models: weatherMedia, textures: func(add func(string, tx.Draw)) {
		for i := range 10 {
			add(fmt.Sprintf("+%dUE_SKY", i), northernLights(i))
		}
	}, views: []mapkit.View{view("winterSky", -260, -1100, 375, 0, 1860, 535), view("windOnIce", 385, -345, 68, -290, 102, 95)}})
}
