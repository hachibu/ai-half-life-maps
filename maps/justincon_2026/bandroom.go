package main

import (
	"fmt"
	"math"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The band room: the east house's basement is where Boy Meets Moog (the owner's band; the name is theirs to use) rehearse.
// A carpeted stage along the west wall under the band's banner holds a drum kit, a wall of synthesisers with a keyboard,
// a guitar amp and a bass amp, a mic and four blocky band members; the PA stands at the stage front, a sofa faces it, a
// merch table stands by the door and the far wall is foam-panelled. Use the PLAY button on the PA to start the band's song
// (an invented synth-pop loop); an amp hums all the time and the stage lights flicker. The switch by the door turns the
// stage lights off and on. References (look only, nothing copied) are in the PR description.

const (
	bandStageX1 = -120.0 // the stage's front edge (house-local)
	bandStageZ  = 14.0   // the stage riser's height
)

// Textures.
const (
	texBandBanner = "BMM_BANNER"
	texBandPoster = "BMM_POSTER"
	texBandTee    = "BMM_TEE"
	texBandPlay   = "BMM_PLAY"
	texBandFoam   = "BMM_FOAM"
	texBandStage  = "BMM_STAGE"
	texBandRug    = "BMM_RUG"
	texMuse       = "THE_MUSE"
)

func init() {
	register(feature{
		name:     "band room",
		textures: bandTextures,
		models:   writeBandModel,
		build:    (*gen).bandRoom,
		views: []mapkit.View{
			eView("bandDoor", 0, -250, 70, -100, 0, 40),
			eView("bandStage", 140, -150, 70, -190, -20, 40),
			eView("bandKit", -70, -20, 66, -205, -8, 40),
			eView("bandSynths", -80, 20, 70, -215, 80, 55),
			eView("bandBanner", 60, -40, 72, -240, -35, 90),
			eView("bandMerch", -60, 80, 70, 120, -170, 30),
			eView("bandMuse", 40, -50, 64, 108, -84, 2),
		},
	})
}

// eHouse is the east house.
func eHouse() layout.House {
	for _, h := range layout.Houses {
		if h.Name == "E" {
			return h
		}
	}
	panic("no east house")
}

// eView is a preview shot given in the east house's local coordinates (z is height above the basement floor).
func eView(name string, ex, ey, ez, tx, ty, tz float64) mapkit.View {
	h := eHouse()
	ax, ay := layout.L2W(h, ex, ey)
	bx, by := layout.L2W(h, tx, ty)
	return view(name, ax, ay, bf+ez, bx, by, bf+tz)
}

func bandTextures(add func(string, tx.Draw)) {
	add(texBandBanner, bandBanner)
	add(texBandPoster, bandPoster)
	add(texBandTee, bandTee)
	add(texBandPlay, bandPlay)
	add(texMuse, museCover)
	add(texBandFoam, bandFoam)
	add(texBandStage, noiseTex(32, 32, 1.5, 0.2, 0.6, col{40, 26, 60}, col{85, 55, 115}))
	add(texBandRug, noiseTex(64, 64, 1.5, 0.3, 0.55, col{90, 25, 45}, col{160, 55, 80}))
}

// bandBanner is the band's name over a synth waveform: neon on night purple.
func bandBanner() *paint.Canvas {
	im := paint.NewCanvas(192, 64, col{18, 8, 38})
	for _, w := range []struct {
		y, amp, ph float64
		c          col
	}{{44, 10, 0, col{60, 220, 255}}, {44, 7, 2, col{255, 70, 200}}} {
		var pts []float64
		for x := 0.0; x <= 191; x += 3 {
			pts = append(pts, x, w.y+w.amp*math.Sin(x/9+w.ph))
		}
		im.Line(pts, w.c, 1)
	}
	im.RectOutline(1, 1, 190, 62, col{255, 70, 200}, 2)
	im.Text(96, 15, "BOY MEETS", col{255, 255, 255}, tx.Bold(17), "mm")
	im.Text(96, 36, "MOOG", col{60, 225, 255}, tx.Bold(22), "mm")
	return im
}

func bandPoster() *paint.Canvas {
	im := paint.NewCanvas(64, 96, col{30, 12, 50})
	im.RectOutline(0, 0, 63, 95, col{60, 225, 255}, 2)
	im.Text(32, 14, "BOY MEETS", col{255, 255, 255}, tx.Bold(11), "mm")
	im.Text(32, 29, "MOOG", col{255, 90, 200}, tx.Bold(17), "mm")
	var pts []float64
	for x := 4.0; x <= 60; x += 2 {
		pts = append(pts, x, 52+9*math.Sin(x/4))
	}
	im.Line(pts, col{60, 225, 255}, 2)
	im.Text(32, 74, "LIVE", col{255, 220, 90}, tx.Bold(12), "mm")
	im.Text(32, 87, "IN THE BASEMENT", col{255, 255, 255}, tx.Mono(6), "mm")
	return im
}

func bandTee() *paint.Canvas {
	im := paint.NewCanvas(32, 32, col{26, 14, 40})
	im.Polygon([]float64{9, 4, 14, 4, 18, 8, 22, 4, 27, 4, 31, 11, 26, 14, 24, 12, 24, 29, 7, 29, 7, 12, 5, 14, 0, 11}, col{210, 45, 85})
	im.Text(16, 18, "BMM", col{255, 240, 220}, tx.Bold(7), "mm")
	return im
}

// museCover is the cover of The Muse, a magazine (our own cover: a title over a wavy sun and a note).
func museCover() *paint.Canvas {
	im := paint.NewCanvas(32, 48, col{240, 226, 196})
	im.Rect(0, 0, 31, 11, col{190, 35, 75})
	im.Text(16, 6, "THE MUSE", col{255, 245, 225}, tx.Bold(8), "mm")
	im.Ellipse(7, 15, 25, 33, col{245, 175, 60})
	var pts []float64
	for x := 0.0; x <= 31; x += 2 {
		pts = append(pts, x, 36+2.5*math.Sin(x/3))
	}
	im.Line(pts, col{40, 110, 150}, 2)
	im.Ellipse(11, 20, 17, 25, col{30, 20, 40}) // a note
	im.Line([]float64{16, 22, 16, 10 + 8}, col{30, 20, 40}, 1)
	im.Text(16, 43, "MUSIC ISSUE", col{60, 45, 70}, tx.Bold(5), "mm")
	return im
}

func bandPlay() *paint.Canvas {
	im := paint.NewCanvas(32, 16, col{16, 16, 18})
	im.RoundedRect(1, 1, 30, 14, 3, col{45, 205, 95})
	im.Text(16, 8, "PLAY", col{10, 40, 20}, tx.Bold(9), "mm")
	return im
}

// bandFoam is egg-crate acoustic foam.
func bandFoam() *paint.Canvas {
	im := paint.NewCanvas(32, 32, col{28, 28, 32})
	for y := 4.0; y < 32; y += 8 {
		for x := 4.0; x < 32; x += 8 {
			im.Ellipse(x-3, y-3, x+3, y+3, col{62, 62, 70})
		}
	}
	return im
}

// bandRoom builds the room in the east house's basement (house-local coordinates; floor at bf). The instruments, the
// band, the PA, the sofa and the merch table are one studio model (bandmodel.go), which costs no leafs; the brushes are
// the stage, the signs, the floor magazines and a few invisible clip boxes.
func (g *gen) bandRoom() {
	k := houseKit{g, eHouse()}
	z := func(f float64) float64 { return bf + f }
	deco := func(x0, y0, x1, y1, z0, z1 float64, t string) { k.b(x0, y0, z(z0), x1, y1, z(z1), t, nil, &g.decor) }
	clip := func(x0, y0, x1, y1, z0, z1 float64) { k.b(x0, y0, z(z0), x1, y1, z(z1), texClip, nil) }
	const sz = bandStageZ

	// walls: foam behind the stage, the banner and posters; a rug in front of the stage; the stage
	k.s(texBandFoam, -240, -204, z(0), -239, 124, z(150), "e", &g.decor, texMetal)
	k.s(texBandBanner, -239, -110, z(100), -238, 40, z(150), "e", &g.decor, texMetal)
	k.s(texBandPoster, -190, 204, z(70), -150, 208, z(130), "s", &g.decor, texMetal)
	k.s(texBandPoster, -130, 204, z(70), -90, 208, z(130), "s", &g.decor, texMetal)
	k.s(texBandFoam, 238, -204, z(0), 240, 124, z(150), "w", &g.decor, texMetal)
	deco(-118, -150, 30, 70, 0, 1, texBandRug)
	k.b(-240, -196, z(0), bandStageX1, 112, z(sz), texBandStage, faces{sideTop: texBandStage})
	k.s(texBandTee, 90, -208, z(50), 120, -206, z(80), "n", &g.decor, texMetal)
	k.s(texBandTee, 130, -208, z(50), 160, -206, z(80), "n", &g.decor, texMetal)
	k.s(texBandPoster, 90, -208, z(88), 114, -206, z(122), "n", &g.decor, texMetal)

	// copies of The Muse on the floor: by the sofa, on the rug in front of the stage
	for _, m := range [][2]float64{{104, -96}, {112, -78}, {98, -62}, {-100, -60}} {
		k.fitTop(m[0], m[1], z(1), m[0]+9, m[1]+12, z(1.5), texMuse)
	}

	// the model, and the clip boxes round what is solid in it
	g.point("env_sprite", mapkit.Round(k.h.CX), mapkit.Round(k.h.CY), bf, "model", "models/justincon_2026/bandstage.mdl",
		"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	clip(-232, -48, -184, 48, sz, sz+30)    // the kit
	clip(-236, 50, -210, 110, sz, sz+76)    // the synth wall
	clip(-168, 50, -140, 110, sz, sz+38)    // the keyboard
	clip(-236, -186, -212, -108, sz, sz+56) // the amps
	clip(-118, -196, -92, -170, 0, 70)      // the PA
	clip(-118, 86, -92, 112, 0, 70)
	clip(130, -130, 170, -40, 0, 42) // the sofa
	clip(80, -200, 170, -176, 0, 32) // the merch table

	// the PLAY button on the PA, and the song
	k.s(texBandPlay, -92, -186, z(34), -90, -174, z(42), "e", &g.scratch, texMetal)
	g.bent("func_button", g.takeScratch(), "target", "band_music", "spawnflags", 1+32, "wait", -1, "sounds", 0)
	px, py := layout.L2W(k.h, -150, -10)
	g.point("ambient_generic", px, py, z(60), "targetname", "band_music", "message", "justincon_2026/bandtune.wav",
		"health", 8, "spawnflags", 2+16, "pitch", 100, "pitchstart", 100)
	g.point("ambient_generic", px, py, z(30), "message", "justincon_2026/bandhum.wav",
		"health", 2, "spawnflags", 2, "pitch", 100, "pitchstart", 100)

	// lights: a coloured stage, flickering, on the switch by the door; a warm fill that stays on
	k.s(anim(0, texLSwitch), 56, -208, z(50), 62, -206, z(62), "n", &g.scratch, texTrim)
	g.bent("func_button", g.takeScratch(), "target", "lights_band", "spawnflags", 1+32, "wait", -1, "sounds", 0)
	for _, l := range []struct {
		x, y, f float64
		rgb     [3]int
	}{
		{-140, -150, 120, [3]int{255, 60, 200}},
		{-140, 10, 120, [3]int{60, 210, 255}},
		{-140, 90, 120, [3]int{255, 170, 60}},
		{-140, -70, 120, [3]int{140, 90, 255}},
	} {
		lx, ly := layout.L2W(k.h, l.x, l.y)
		g.point("light", mapkit.Round(lx), mapkit.Round(ly), z(l.f), "_light", fmt.Sprintf("%d %d %d 220", l.rgb[0], l.rgb[1], l.rgb[2]),
			"targetname", "lights_band")
	}
	k.light(60, -20, z(120), [3]int{255, 225, 190}, 140)
	k.light(180, 60, z(120), [3]int{255, 120, 90}, 100)
	// a lamp over the keyboard that flickers (a fixed lightstyle: it ignores the switch)
	fx, fy := layout.L2W(k.h, -150, 80)
	g.point("light", mapkit.Round(fx), mapkit.Round(fy), z(100), "_light", "255 170 60 160", "style", 10)
}
