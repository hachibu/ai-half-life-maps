package main

// Fight-night events players can set off: a walkout button in each locker room (pyro, strobes, a crowd roar, a
// shake and an announcement), a "lock the cage" button at the broadcast desk that slides both cage gates shut
// for a round, and the jumbotron turning slowly over the octagon.

import (
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

const (
	soundDir    = "bacl" // valve/sound/bacl/
	walkoutWait = 20     // seconds before a walkout button works again
	pyroTime    = 7.0    // seconds the walkout pyro burns
	roarTime    = 6.0    // seconds the walkout roar lasts
	gateHalf    = 35.0   // each cage gate half is this wide and slides this far
	gateWait    = 15     // seconds the cage stays locked
	bellTime    = 2.8    // seconds of the bell loop to play (just under its 3 s loop)
	jumboSpeed  = 12     // jumbotron spin, degrees per second
	jumboCap    = 24.0   // fixed crown over the turning screen that the tower cables hold
	btnDepth    = 6.0    // wall buttons stick out this far and press in btnDepth-btnLip
	btnLip      = 2.0    //
)

// corner is one side of the walkout: its button, its pyro, its lights.
type corner struct {
	name     string     // "red" / "blue": the targetname prefix
	msg      string     // announcement
	col      string     // announcement colour
	button   [6]float64 // button box x0 y0 z0 x1 y1 z1
	face     string     // the button's face toward the room
	push     string     // the angles it presses in along
	tex      string     // the button's face texture
	sprite   string     // the flame sprite
	pyro     [][3]float64
	flash    [][3]float64
	flashRGB [3]int
	shakeAt  [3]float64
}

func (g *gen) interactive() {
	ry1 := -ledA - 16 // red locker room's north wall (the back of the LED wall)
	brY0 := a0 + dep*roomK0
	var redPyro, bluePyro [][3]float64
	for y := -1250.0; y <= -450; y += 160 { // both sides of the red runway
		redPyro = append(redPyro, [3]float64{-84, y, 40}, [3]float64{84, y, 40})
	}
	for y := 470.0; y <= 860; y += 130 { // both sides of the blue walkway
		bluePyro = append(bluePyro, [3]float64{-84, y, 24}, [3]float64{84, y, 24})
	}
	for _, c := range []corner{
		{
			name: "red", msg: "THE RED CORNER IS WALKING OUT!", col: "255 60 50",
			button: [6]float64{80, ry1 - btnDepth, rz0 + 40, 128, ry1, rz0 + 64}, face: "s", push: "0 90 0", tex: texBtnRed,
			sprite: "sprites/" + name + "_fire.spr", pyro: append(redPyro, [3]float64{-180, -1330, 64}, [3]float64{180, -1330, 64}),
			flash: [][3]float64{{0, -1400, 260}, {0, -800, 220}}, flashRGB: [3]int{255, 40, 30}, shakeAt: [3]float64{0, -1000, 100},
		},
		{
			name: "blue", msg: "THE BLUE CORNER IS WALKING OUT!", col: "70 130 255",
			button: [6]float64{-128, brY0, 40, -80, brY0 + btnDepth, 64}, face: "n", push: "0 270 0", tex: texBtnBlue,
			sprite: "sprites/" + name + "_bfire.spr", pyro: bluePyro,
			flash: [][3]float64{{0, 700, 220}, {0, 1150, 110}}, flashRGB: [3]int{60, 110, 255}, shakeAt: [3]float64{0, 700, 100},
		},
	} {
		g.walkout(c)
	}
	g.cageGates()
	g.jumbotron()
}

// walkout is one corner's button and everything it sets off.
func (g *gen) walkout(c corner) {
	b := c.button
	face := g.FitBox(c.tex, c.face, b[0], b[1], b[3], b[4], b[2], b[5])
	g.bent("func_button", []string{g.box(b[0], b[1], b[2], b[3], b[4], b[5], texMetal, mapkit.SetSide(mapkit.Sides{}, c.face, face))},
		"target", c.name+"_mm", "angles", c.push, "lip", btnLip, "speed", 40, "wait", walkoutWait, "sounds", 9)
	n := func(s string) string { return c.name + "_" + s }
	g.point("multi_manager", b[0], b[1], b[5]+40, "targetname", n("mm"),
		n("pyro"), 0, n("flash"), 0, n("roar"), 0, n("text"), 0, n("shake"), 0.3,
		n("flash")+"#2", pyroTime, n("pyro")+"#2", pyroTime, n("roar")+"#2", roarTime)
	for _, p := range c.pyro { // start off; the walkout turns them on, and off again
		g.point("env_sprite", p[0], p[1], p[2], "targetname", n("pyro"), "model", c.sprite, "rendermode", 5, "renderamt", 255,
			"rendercolor", "255 255 255", "framerate", 16, "scale", 1.5)
	}
	for _, p := range c.flash { // strobes: dark until the walkout
		g.point("light", p[0], p[1], p[2], "targetname", n("flash"), "spawnflags", 1, "pattern", "zzzaaa",
			"_light", mapkit.Val(c.flashRGB[0])+" "+mapkit.Val(c.flashRGB[1])+" "+mapkit.Val(c.flashRGB[2])+" 450")
	}
	g.point("ambient_generic", c.shakeAt[0], c.shakeAt[1], c.shakeAt[2]+200, "targetname", n("roar"),
		"message", soundDir+"/roar.wav", "health", 10, "spawnflags", 1|16, "pitch", 100, "pitchstart", 100, "fadein", 1, "fadeout", 2)
	g.point("env_shake", c.shakeAt[0], c.shakeAt[1], c.shakeAt[2], "targetname", n("shake"),
		"amplitude", 4, "frequency", 40, "duration", 1.5, "radius", 2500)
	g.point("game_text", b[0], b[1], b[5]+50, "targetname", n("text"), "message", c.msg,
		"x", -1, "y", 0.25, "effect", 0, "color", c.col, "color2", "255 255 255", "fadein", 0.05, "fadeout", 0.6, "holdtime", 4,
		"channel", 1, "spawnflags", 1)
}

// cageGates are sliding double gates in the two fence openings (sides 2 and 6). They rest open, tucked inside the
// fence beside each opening, so the walkouts stay clear; the broadcast desk's button slides them shut for a round.
func (g *gen) cageGates() {
	const in0, in1 = ca - 6, ca - 2 // 2 units inside the fence, so the gate and the fence never share a plane
	for _, sy := range []float64{1, -1} {
		y0, y1 := min(sy*in0, sy*in1), max(sy*in0, sy*in1)
		for _, sx := range []float64{1, -1} {
			// rests at |x| gateHalf..2*gateHalf, closes to 0..gateHalf; the padded edge leads
			x0, x1 := sx*(gateHalf+3), sx*2*gateHalf
			px0, px1 := sx*gateHalf, sx*(gateHalf+3)
			ang := "0 180 0"
			if sx < 0 {
				ang = "0 0 0"
			}
			g.bent("func_door", []string{
				g.box(min(x0, x1), y0, pz, max(x0, x1), y1, pz+80, "{CAGEFENCE"),
				g.box(min(px0, px1), y0, pz, max(px0, px1), y1, pz+80, texCagepad),
			}, "targetname", "cage_gate", "angles", ang, "speed", 50, "lip", 0, "wait", gateWait,
				"movesnd", 1, "stopsnd", 1, "rendermode", 4, "renderamt", 255)
		}
	}
	// The lock buttons: a big one on the broadcast desk (side 1), in front of the monitors, and a glowing pedestal
	// beside each gate on the apron, where players walking up to the cage look for one. All three do the same.
	c := onoct(452, 1, 0.5)                                                                     // on the desk top, clear of its front edge and the monitors
	g.lockButton(c[0], c[1], 32, 48, 24, mapkit.V2{-c[0], -c[1]}.Mul(1/math.Hypot(c[0], c[1]))) // label reads from the cage side
	for _, sy := range []float64{1, -1} {
		px, py := 102.0, sy*322                                                       // on the apron (fa .. pa), between the gate opening (|x| < 70) and the corner post
		face := map[bool]string{true: "n", false: "s"}[sy > 0]                        // the side facing the walkway up to this gate
		panel := g.FitBox(texBtnLock, face, px-20, py-10, px+20, py+10, pz+20, pz+40) // 40 x 20: the label's 2:1
		g.w = append(g.w, g.box(px-20, py-10, pz, px+20, py+10, pz+20, texCagepad),
			g.box(px-20, py-10, pz+20, px+20, py+10, pz+40, texCagepad, mapkit.SetSide(mapkit.Sides{}, face, panel)))
		g.lockButton(px, py, pz+40, 32, 16, mapkit.V2{0, sy})
		g.light(px, py+sy*20, pz+90, [3]int{255, 200, 90}, 60)
	}
	g.point("multi_manager", c[0], c[1], 80, "targetname", "cage_mm", "cage_gate", 0, "cage_bell", 0, "cage_text", 0,
		"cage_bell#2", bellTime)
	g.point("ambient_generic", 0, 0, 300, "targetname", "cage_bell", "message", soundDir+"/bell.wav", "health", 10,
		"spawnflags", 1|16, "pitch", 100, "pitchstart", 100)
	g.point("game_text", c[0], c[1], 90, "targetname", "cage_text", "message", "THE CAGE IS LOCKED!  Gates open in 15 seconds.",
		"x", -1, "y", 0.25, "effect", 0, "color", "255 230 120", "color2", "255 255 255", "fadein", 0.05, "fadeout", 0.6,
		"holdtime", 4, "channel", 1, "spawnflags", 1)
}

// lockButton is a LOCK CAGE button lying on a surface at height z, centred at (x, y), w across and d deep, its
// label reading for a player standing on the side toward (reader is a unit vector pointing at them).
func (g *gen) lockButton(x, y, z, w, d float64, reader mapkit.V2) {
	if math.Abs(reader[0]) > math.Abs(reader[1]) { // the button is a box on the axes: label along its nearest axis
		reader = mapkit.V2{math.Copysign(1, reader[0]), 0}
	} else {
		reader = mapkit.V2{0, math.Copysign(1, reader[1])}
	}
	right := mapkit.V3{-reader[1], reader[0], 0} // the reader faces -reader; their right
	near := mapkit.V3{reader[0], reader[1], 0}   // down the image: towards the reader
	alongX := math.Abs(reader[1]) >= math.Abs(reader[0])
	hx, hy := w/2, d/2
	if !alongX {
		hx, hy = d/2, w/2
	}
	su, sv := w/128, d/64
	cu, cv := x*right[0]+y*right[1], x*near[0]+y*near[1]
	top := mapkit.T(texBtnLock).WithAxes(right, near).WithScale(su, sv).WithOU(-(cu - w/2) / su).WithOV(-(cv - d/2) / sv)
	g.bent("func_button", []string{g.box(x-hx, y-hy, z, x+hx, y+hy, z+btnDepth, texMetal, mapkit.Sides{Top: top})},
		"target", "cage_mm", "angles", "0 -2 0", "lip", btnLip, "speed", 20, "wait", gateWait+5, "sounds", 9)
}

// jumbotron is the centre-hung screen: it turns on its own (func_rotating) between a fixed crown, which the tower
// cables hold, and the fixed logo box under it, which the truss cables hold.
func (g *gen) jumbotron() {
	const mid = (jz0 + jz1) / 2
	screen := g.box(-128, -128, jz0, 128, 128, jz1, texMetal, mapkit.Sides{
		N: g.Fit(texJumbo2, -128, 128, jz0, jz1),
		S: g.Fit(texJumbo1, -128, 128, jz0, jz1), E: g.Fit(texJumbo1, -128, 128, jz0, jz1), W: g.Fit(texJumbo2, -128, 128, jz0, jz1),
	})
	g.bent("func_rotating", []string{screen, g.box(-4, -4, mid-4, 4, 4, mid+4, "ORIGIN")}, "targetname", "jumbotron",
		"speed", jumboSpeed, "spawnflags", 1|64)
	g.w = append(g.w, g.box(-136, -136, jz1, 136, 136, jz1+jumboCap, texMetal))
}

// makeSounds writes the walkout roar and the cage bell into valve/sound/bacl/. GoldSrc loops both (mapkit's WAVs
// carry a loop cue); the multi_managers stop them.
func makeSounds(valve string) error {
	const sr = 22050
	r := seeded(11)
	n := 4 * sr
	noise := func(k int) []float64 { // white noise smoothed over k samples, looped seamlessly
		x := make([]float64, n)
		for i := range x {
			x[i] = r.Float64()*2 - 1
		}
		out := make([]float64, n)
		s := 0.0
		for i := range n + k {
			s += x[i%n]
			if i >= k {
				s -= x[(i-k)%n]
			}
			if i >= k-1 {
				out[i%n] = s / float64(k)
			}
		}
		return out
	}
	low, mid, hi := noise(24), noise(6), noise(2)
	roar := make([]float64, n)
	for i := range roar {
		t := float64(i) / sr
		swell := 0.8 + 0.2*math.Sin(2*math.Pi*t/4)
		whoops := 0.5 + 0.5*math.Sin(2*math.Pi*t*3/4)*math.Sin(2*math.Pi*t*5/4)
		roar[i] = (low[i]*1.6 + mid[i]*0.9 + hi[i]*0.25*whoops) * swell
	}
	dir := filepath.Join(valve, "sound", soundDir)
	if err := mapkit.WriteWAV(filepath.Join(dir, "roar.wav"), normalise(roar, 0.8), sr); err != nil {
		return err
	}
	n = 3 * sr // three strikes of the round bell, one a second
	bell := make([]float64, n)
	for i := range bell {
		t := float64(i) / sr
		dt := math.Mod(t, 1)
		for _, p := range [][2]float64{{880, 1}, {2120, 0.5}, {3330, 0.3}, {4660, 0.15}} {
			bell[i] += p[1] * math.Sin(2*math.Pi*p[0]*t) * math.Exp(-dt*(3+p[0]/1500))
		}
		bell[i] *= min(1, dt/0.002)
	}
	return mapkit.WriteWAV(filepath.Join(dir, "bell.wav"), normalise(bell, 0.8), sr)
}

func normalise(x []float64, peak float64) []float64 {
	m := 0.0
	for _, v := range x {
		m = max(m, math.Abs(v))
	}
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = v / (m + 1e-9) * peak
	}
	return out
}

// bluePalette is the fire palette with red and blue swapped, for the blue corner's flames.
func bluePalette() [256][3]uint8 {
	p := mapkit.FirePalette()
	for i := range p {
		p[i][0], p[i][2] = p[i][2], p[i][0]
	}
	return p
}
