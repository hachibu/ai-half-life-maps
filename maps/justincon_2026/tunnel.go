package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The ring tunnel was a bare corridor. Now it has painted murals (six pictures, our own), glowing neon arrows that point
// the way to the hall (pink on BattleAxe's half, cyan on Crescent's), a lit sign opposite every house's doorway that names
// the house, and pipes along the ceiling (studio models, so they cost no leafs or clipnodes). Signs hang above head height
// where they can; nothing narrows the 128-wide corridor, and the doorways stay open.

const (
	texTunMural   = "TUNMURAL" // + 0..5
	texTunArrow   = "TUNARROW" // + P (pink) or C (cyan), + L or R
	texTunSign    = "TUNSIGN_" // + house name
	tunSignZ0     = bf + 50.0  // name signs: z -126..-102
	tunSignZ1     = bf + 74.0
	tunMuralZ0    = bf + 6.0 // murals: z -170..-98
	tunMuralZ1    = bf + 78.0
	tunArrowZ0    = bf + 26.0
	tunArrowZ1    = bf + 46.0
	tunMuralCount = 6
)

func init() {
	register(feature{
		name:     "ring tunnel",
		textures: tunnelTextures,
		models:   writeTunnelModels,
		build:    (*gen).ringTunnel,
		views: []mapkit.View{
			view("tunnelNorth", -700, 576, -104, -100, 576, -120),
			view("tunnelSigns", 160, 600, -112, 304, 512, -112),
			view("tunnelWest", -1024, 380, -116, -1024, -300, -124),
			view("tunnelPipes", -520, 548, -128, 120, 600, -66),
			view("tunnelSouth", 700, -576, -104, 100, -576, -120),
		},
	})
}

func tunnelTextures(add func(string, tx.Draw)) {
	for i, f := range []func() *paint.Canvas{muralSynthwave, muralAliens, muralWelcome, muralStart, muralLAN, muralSnowman} {
		add(fmt.Sprintf("%s%d", texTunMural, i), f)
	}
	for _, c := range []struct {
		tag string
		col col
	}{{"P", col{255, 70, 190}}, {"C", col{60, 225, 255}}} {
		for _, dir := range []string{"L", "R"} {
			add(texTunArrow+c.tag+dir, tunnelArrow(c.col, dir == "L"))
		}
	}
	for _, h := range layout.Houses {
		add(texTunSign+h.Name, tunnelSign(h))
	}
}

func tunnelSign(h layout.House) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(64, 16, col{14, 10, 30})
		c := col{255, 70, 190}
		if h.CX > 0 {
			c = col{60, 225, 255}
		}
		im.RectOutline(0, 0, 63, 15, c, 1)
		label := "HOUSE " + h.Name
		switch {
		case h.Blue:
			label = "N2 BLUE HOUSE"
		case h.Name == "E":
			label = "E  BAND ROOM"
		case h.Name == "N0":
			label = "N0  ARCADE"
		}
		im.Text(32, 8, label, col{255, 255, 255}, tx.Bold(8), "mm")
		return im
	}
}

// tunnelArrow is a neon arrow (pointing left when left is set) on a dark panel.
func tunnelArrow(c col, left bool) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(64, 32, col{12, 8, 24})
		pts := []float64{6, 16, 26, 4, 26, 11, 58, 11, 58, 21, 26, 21, 26, 28}
		if !left {
			for i := 0; i < len(pts); i += 2 {
				pts[i] = 64 - pts[i]
			}
		}
		im.PolygonOutline(pts, c, 2)
		return im
	}
}

// mural helpers: a 128 x 64 picture.
func muralCanvas(bg col) *paint.Canvas { return paint.NewCanvas(128, 64, bg) }

func muralFrame(im *paint.Canvas) *paint.Canvas {
	im.RectOutline(0, 0, 127, 63, col{255, 255, 255}, 1)
	return im
}

// muralSynthwave is a striped sunset over a grid.
func muralSynthwave() *paint.Canvas {
	im := muralCanvas(col{30, 10, 60})
	for i := range 8 {
		y := 4 + 4*float64(i)
		im.Rect(0, y, 127, y+3, col{float64(60 + 25*i), 20, float64(110 - 6*i)})
	}
	im.Ellipse(40, 6, 88, 54, col{255, 190, 70})
	im.Rect(0, 38, 127, 63, col{20, 6, 40})
	for i := -6; i <= 6; i++ {
		im.Line([]float64{64, 38, 64 + float64(i)*22, 63}, col{255, 70, 190}, 1)
	}
	for _, y := range []float64{42, 47, 54} {
		im.Line([]float64{0, y, 127, y}, col{255, 70, 190}, 1)
	}
	im.Polygon([]float64{0, 38, 18, 24, 34, 38}, col{20, 6, 40})
	im.Polygon([]float64{94, 38, 112, 22, 127, 38}, col{20, 6, 40})
	return muralFrame(im)
}

// muralAliens is rows of little pixel aliens of our own design.
func muralAliens() *paint.Canvas {
	im := muralCanvas(col{8, 8, 20})
	alien := func(x, y float64, c col) {
		im.Rect(x+2, y, x+10, y+6, c)
		im.Rect(x, y+2, x+12, y+5, c)
		im.Rect(x+3, y+2, x+5, y+4, col{8, 8, 20})
		im.Rect(x+7, y+2, x+9, y+4, col{8, 8, 20})
		im.Rect(x+1, y+6, x+3, y+9, c)
		im.Rect(x+9, y+6, x+11, y+9, c)
		im.Line([]float64{x + 3, y, x + 1, y - 3}, c, 1)
		im.Line([]float64{x + 9, y, x + 11, y - 3}, c, 1)
	}
	for r := range 3 {
		for c := range 6 {
			cc := []col{{80, 255, 120}, {255, 70, 190}, {60, 225, 255}}[r]
			alien(10+19*float64(c), 8+15*float64(r), cc)
		}
	}
	im.Rect(56, 54, 72, 58, col{255, 230, 90})
	im.Rect(62, 51, 66, 54, col{255, 230, 90})
	im.Text(64, 61, "GAME OVER?", col{255, 255, 255}, tx.Mono(6), "mm")
	return muralFrame(im)
}

// muralWelcome is the snowy town under the stars with the con's name.
func muralWelcome() *paint.Canvas {
	im := muralCanvas(col{14, 20, 56})
	for _, p := range [][2]float64{{12, 8}, {40, 14}, {70, 6}, {100, 12}, {118, 5}, {24, 22}, {90, 24}} {
		im.Rect(p[0], p[1], p[0]+1, p[1]+1, col{255, 255, 230})
	}
	im.Polygon([]float64{0, 50, 28, 26, 50, 50}, col{200, 215, 240})
	im.Polygon([]float64{40, 50, 74, 20, 110, 50}, col{225, 235, 252})
	im.Polygon([]float64{90, 50, 118, 30, 127, 40, 127, 50}, col{200, 215, 240})
	im.Rect(0, 48, 127, 63, col{238, 244, 255})
	for _, x := range []float64{8, 20, 108, 118} {
		im.Polygon([]float64{x, 52, x + 5, 36, x + 10, 52}, col{20, 70, 50})
	}
	im.Text(64, 14, "WELCOME TO", col{255, 255, 255}, tx.Bold(9), "mm")
	im.Text(64, 33, "JUSTINCON", col{255, 90, 200}, tx.Bold(14), "mm")
	return muralFrame(im)
}

// muralStart is a joystick and PRESS START.
func muralStart() *paint.Canvas {
	im := muralCanvas(col{20, 10, 40})
	im.Rect(40, 44, 88, 56, col{50, 50, 60})
	im.Rect(60, 24, 68, 44, col{170, 172, 180})
	im.Ellipse(52, 8, 76, 32, col{230, 40, 60})
	im.Ellipse(58, 12, 64, 18, col{255, 150, 150})
	im.Ellipse(46, 48, 52, 54, col{60, 225, 255})
	im.Ellipse(76, 48, 82, 54, col{255, 230, 90})
	im.Text(22, 16, "PRESS", col{255, 230, 90}, tx.Bold(10), "mm")
	im.Text(106, 16, "START", col{255, 230, 90}, tx.Bold(10), "mm")
	return muralFrame(im)
}

// muralLAN is a row of glowing monitors and a tangle of cables.
func muralLAN() *paint.Canvas {
	im := muralCanvas(col{12, 24, 36})
	for i := range 4 {
		x := 6 + 31*float64(i)
		im.Rect(x, 12, x+26, 34, col{200, 200, 205})
		im.Rect(x+2, 14, x+24, 32, []col{{60, 160, 255}, {80, 255, 140}, {255, 120, 200}, {255, 200, 80}}[i])
		im.Rect(x+10, 34, x+16, 38, col{150, 150, 155})
	}
	var pts []float64
	for x := 0.0; x <= 127; x += 4 {
		pts = append(pts, x, 46+4*math.Sin(x/6))
	}
	im.Line(pts, col{255, 220, 60}, 2)
	im.Text(64, 57, "LAN FOREVER", col{255, 255, 255}, tx.Bold(9), "mm")
	return muralFrame(im)
}

// muralSnowman is a snowman in headphones in the falling snow.
func muralSnowman() *paint.Canvas {
	im := muralCanvas(col{40, 70, 120})
	for _, p := range [][2]float64{{10, 6}, {30, 20}, {52, 8}, {96, 10}, {118, 24}, {20, 44}, {108, 50}, {76, 28}} {
		im.Ellipse(p[0], p[1], p[0]+3, p[1]+3, col{255, 255, 255})
	}
	im.Ellipse(44, 34, 84, 66, col{245, 248, 255})
	im.Ellipse(50, 14, 78, 42, col{245, 248, 255})
	im.Ellipse(58, 22, 61, 25, col{20, 20, 24})
	im.Ellipse(67, 22, 70, 25, col{20, 20, 24})
	im.Polygon([]float64{63, 27, 76, 29, 63, 31}, col{250, 140, 40})
	im.Arc(48, 12, 80, 40, 180, 360, col{230, 40, 60}, 3) // headphones
	im.Ellipse(46, 22, 52, 32, col{230, 40, 60})
	im.Ellipse(76, 22, 82, 32, col{230, 40, 60})
	im.Rect(54, 46, 74, 54, col{50, 50, 60}) // a controller
	im.Text(22, 56, "WINTER", col{255, 255, 255}, tx.Bold(8), "mm")
	im.Text(106, 56, "STORM", col{255, 255, 255}, tx.Bold(8), "mm")
	return muralFrame(im)
}

// ------------------------------------------------------------------ pipes

// Bands of the tunnel models' texture (8 shades each; band 0 is unused).
const tpSteel, tpRed, tpBlue, tpYellow, tpIron = 8, 16, 24, 32, 40

func tunnelTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "tunnel.bmp", W: 64, H: 16, Pix: make([]byte, 64*16), Flags: mapkit.MDLFullbright}
	band := func(base int, dark, bright [3]float64) {
		for i := range 8 {
			k := float64(i) / 7
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	band(tpSteel, [3]float64{50, 54, 62}, [3]float64{170, 176, 188})
	band(tpRed, [3]float64{90, 14, 20}, [3]float64{200, 44, 52})
	band(tpBlue, [3]float64{20, 50, 100}, [3]float64{70, 130, 215})
	band(tpYellow, [3]float64{120, 96, 14}, [3]float64{245, 205, 50})
	band(tpIron, [3]float64{12, 12, 16}, [3]float64{60, 60, 68})
	for y := range 16 {
		for x := range 64 {
			t.Pix[y*64+x] = byte(x)
		}
	}
	return t
}

// pipeRun is 512 units of ceiling pipes along x (origin at the segment's centre, on the ceiling): a steel and a blue pipe
// with brackets every 64, a yellow gas pipe with a red valve wheel, and a conduit.
func pipeRun(m *smMesh) {
	const half = 256.0
	pipe := func(y, z, r float64, base int) {
		const n = 8
		p := func(j int, x float64) mapkit.V3 {
			a := 2 * math.Pi * float64(j) / n
			return mapkit.V3{x, y + r*math.Cos(a), z + r*math.Sin(a)}
		}
		for j := range n {
			a, b, c, d := p(j, -half), p(j+1, -half), p(j+1, half), p(j, half)
			mid := 2 * math.Pi * (float64(j) + 0.5) / n
			nm := mapkit.V3{0, math.Cos(mid), math.Sin(mid)}
			m.tri(a, b, c, nm, base)
			m.tri(a, c, d, nm, base)
		}
	}
	pipe(-22, -9, 5, tpSteel)
	pipe(-8, -8, 4, tpBlue)
	pipe(8, -8, 3, tpYellow)
	pipe(22, -6, 2, tpIron)
	m.piece()
	for x := -half + 32; x < half; x += 64 { // brackets
		m.box(x-2, x+2, -26, 26, -3, 0, tpIron)
		m.box(x-2, x+2, -26, -18, -11, -3, tpIron)
		m.box(x-2, x+2, 18, 26, -9, -3, tpIron)
	}
	m.piece()
	m.box(-4, 4, 6, 10, -12, -8, tpRed) // a valve wheel on the gas pipe
	m.box(-1, 1, 7, 9, -16, -12, tpRed)
	m.box(-8, 8, 7, 9, -18, -16, tpRed)
}

func tunnelModel(name string, alongY bool) *mapkit.StudioModel {
	turn := func(p mapkit.V3) mapkit.V3 { return p }
	if alongY {
		turn = func(p mapkit.V3) mapkit.V3 { return mapkit.V3{-p[1], p[0], p[2]} }
	}
	m := &smMesh{turn: turn}
	pipeRun(m)
	m.piece()
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{Name: name, FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: tunnelTexture(), Parts: m.parts}
}

func writeTunnelModels(valve string) error {
	for name, alongY := range map[string]bool{"pipes_x.mdl": false, "pipes_y.mdl": true} {
		if err := tunnelModel(name, alongY).WriteMDL(filepath.Join(valve, "models", "justincon_2026", name)); err != nil {
			return err
		}
	}
	return nil
}

// ------------------------------------------------------------------ placement

func (g *gen) ringTunnel() {
	sign := func(tex string, x0, y0, z0, x1, y1, z1 float64, facing string) {
		g.decor = append(g.decor, g.Sign(tex, x0, y0, z0, x1, y1, z1, facing, texTunnelwall))
	}
	// a sign on a wall along x (the wall at y, facing n or s) or along y (the wall at x, facing e or w)
	onX := func(tex string, x0, x1, y float64, facing string, z0, z1 float64) {
		y0, y1 := y, y+2
		if facing == "s" {
			y0, y1 = y-2, y
		}
		sign(tex, x0, y0, z0, x1, y1, z1, facing)
	}
	onY := func(tex string, y0, y1, x float64, facing string, z0, z1 float64) {
		x0, x1 := x, x+2
		if facing == "w" {
			x0, x1 = x-2, x
		}
		sign(tex, x0, y0, z0, x1, y1, z1, facing)
	}
	mural := func(i int) string { return fmt.Sprintf("%s%d", texTunMural, i%tunMuralCount) }

	// house names, opposite each doorway
	for _, h := range layout.Houses {
		cx := h.CX
		switch {
		case h.Rot == 1: // the east house: its spur leaves the east run's east wall; the sign hangs beside the doorway
			onY(texTunSign+h.Name, 56, 136, 1088, "w", tunSignZ0, tunSignZ1)
			continue
		case h.Blue:
			cx -= 80
		}
		if h.Rot == 0 {
			onX(texTunSign+h.Name, cx-40, cx+40, 512, "n", tunSignZ0, tunSignZ1)
		} else {
			onX(texTunSign+h.Name, cx-40, cx+40, -512, "s", tunSignZ0, tunSignZ1)
		}
	}

	// murals: between the doorways on the runs, and along the long walls of the two side runs
	for i, x := range []float64{-720, -150, 560} {
		onX(mural(i), x, x+144, 512, "n", tunMuralZ0, tunMuralZ1)
		onX(mural(i+3), x, x+144, -512, "s", tunMuralZ0, tunMuralZ1)
	}
	for i, x := range []float64{-760, -110, 600} {
		onX(mural(i+1), x, x+144, 640, "s", tunMuralZ0, tunMuralZ1)
		onX(mural(i+4), x, x+144, -640, "n", tunMuralZ0, tunMuralZ1)
	}
	for i, y := range []float64{-440, 200} {
		onY(mural(i+2), y, y+144, -1088, "e", tunMuralZ0, tunMuralZ1)
		onY(mural(i+5), y, y+144, 960, "e", tunMuralZ0, tunMuralZ1)
		onY(mural(i+3), y, y+144, -960, "w", tunMuralZ0, tunMuralZ1)
		onY(mural(i), y, y+144, 1088, "w", tunMuralZ0, tunMuralZ1)
	}

	// neon arrows to the hall: pink arrows point west on BattleAxe's half, cyan ones east on Crescent's
	for _, x := range []float64{-860, -560} {
		onX(texTunArrow+"PL", x, x+48, 512, "n", tunArrowZ0, tunArrowZ1)
		onX(texTunArrow+"PL", x, x+48, -512, "s", tunArrowZ0, tunArrowZ1)
		onX(texTunArrow+"CR", -x-48, -x, 512, "n", tunArrowZ0, tunArrowZ1)
		onX(texTunArrow+"CR", -x-48, -x, -512, "s", tunArrowZ0, tunArrowZ1)
	}

	// pipes along the north and south runs' outer walls and the side runs
	pipes := func(file string, x, y float64) {
		g.point("env_sprite", x, y, bc, "model", "models/justincon_2026/"+file, "spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	}
	for _, x := range []float64{-1024, -512, 0, 512, 1024} {
		pipes("pipes_x.mdl", x, 600)
		pipes("pipes_x.mdl", x, -600)
	}
	for _, y := range []float64{-256, 256} {
		pipes("pipes_y.mdl", -1024, y)
		pipes("pipes_y.mdl", 1024, y)
	}
}
