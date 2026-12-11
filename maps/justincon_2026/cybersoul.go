package main

import (
	"math"
	"path/filepath"
	"slices"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

// Cyber Soul Warriors: the arcade's newest machine (an invented game) at the north end of the west bank, and its
// big poster on the south wall, west of the door. The art is drawn here rather than in arcade_art/cabinet_faces.png.

const (
	texCSWGame = "ARC_CSW_GAME"
	texCSWLogo = "ARC_CSW_LOGO"
	cswX, cswY = -240.0, 102.0 // the cabinet, house-local, back to the west wall
)

var (
	cswPink   = col{255, 60, 190}
	cswCyan   = col{60, 230, 255}
	cswGold   = col{255, 215, 80}
	cswNight  = col{12, 6, 30}
	cswPurple = col{90, 30, 160}
)

// cswTitle draws the title in two lines centred at (cx, cy): CYBER SOUL above WARRIORS, with a drop shadow.
func cswTitle(im *paint.Canvas, cx, cy, size float64) {
	top, bottom := tx.Bold(size*0.8), tx.Bold(size)
	for _, d := range []float64{2, 1} {
		im.Text(cx+d, cy-size*0.55+d, "CYBER SOUL", cswPurple, top, "mm")
		im.Text(cx+d, cy+size*0.4+d, "WARRIORS", cswPurple, bottom, "mm")
	}
	im.Text(cx, cy-size*0.55, "CYBER SOUL", cswCyan, top, "mm")
	im.Text(cx, cy+size*0.4, "WARRIORS", cswPink, bottom, "mm")
}

// cswSkyline is a neon city along the bottom of a canvas, from y0 down.
func cswSkyline(im *paint.Canvas, y0 float64) {
	r := tx.Seeded("cyber-soul-city")
	w := float64(im.W)
	for x := 0.0; x < w; {
		bw := 6 + float64(r.IntN(10))
		bh := 8 + float64(r.IntN(int(float64(im.H)-y0)/2+8))
		im.Rect(x, float64(im.H)-bh, x+bw, float64(im.H), col{58, 26, 96})
		im.Rect(x, float64(im.H)-bh, x+bw, float64(im.H)-bh+1, col{120, 60, 170}) // a lit roof edge
		for wy := float64(im.H) - bh + 3; wy < float64(im.H)-2; wy += 4 {
			for wx := x + 2; wx < x+bw-2; wx += 3 {
				if r.IntN(3) == 0 {
					im.Set(int(wx), int(wy), []col{cswPink, cswCyan, cswGold}[r.IntN(3)])
				}
			}
		}
		x += bw + 1
	}
}

// cswFighter is a fighter silhouette standing at (x, foot), facing right when dir is 1, with a glowing sword.
func cswFighter(im *paint.Canvas, x, foot, h, dir float64, body, blade col) {
	u := h / 10
	if h > 30 { // big enough for a rim of light from the blade's side
		cswFigure(im, x+dir*0.6, foot, u, dir, blade, blade)
	}
	cswFigure(im, x, foot, u, dir, body, blade)
}

// cswFigure is the fighter's shape: legs apart, a coat, shoulders, a head, the sword arm out front.
func cswFigure(im *paint.Canvas, x, foot, u, dir float64, body, blade col) {
	im.Polygon([]float64{x - 2*u, foot, x - 0.8*u, foot, x, foot - 3.6*u, x + 0.8*u, foot, x + 2*u, foot, x + 0.8*u, foot - 4.4*u, x - 0.8*u, foot - 4.4*u}, body) // legs apart
	im.Polygon([]float64{x - 2*u, foot - 3.4*u, x + 2*u, foot - 3.4*u, x + 1.6*u, foot - 7.4*u, x - 1.6*u, foot - 7.4*u}, body)                                    // the coat
	im.Polygon([]float64{x - 1.8*u, foot - 7.2*u, x + 1.8*u, foot - 7.2*u, x + 1*u, foot - 8*u, x - 1*u, foot - 8*u}, body)                                        // shoulders
	im.Ellipse(x-0.8*u, foot-9.6*u, x+0.8*u, foot-7.9*u, body)                                                                                                     // head
	im.Line([]float64{x + dir*0.8*u, foot - 7*u, x + dir*3*u, foot - 6*u}, body, int(math.Max(1, u*0.8)))
	im.Line([]float64{x + dir*3*u, foot - 6*u, x + dir*6.5*u, foot - 10.5*u}, blade, int(math.Max(1, u*0.6)))
}

// cswGame is the attract screen: two warriors facing off over the city, health bars, INSERT COIN.
func cswGame() *paint.Canvas {
	im := paint.NewCanvas(80, 64, cswNight)
	im.Ellipse(28, 6, 52, 30, col{120, 30, 110})
	cswSkyline(im, 40)
	im.Rect(0, 52, 80, 64, col{22, 10, 44})
	cswFighter(im, 24, 54, 26, 1, col{10, 4, 20}, cswCyan)
	cswFighter(im, 56, 54, 26, -1, col{10, 4, 20}, cswPink)
	im.Rect(4, 4, 34, 7, cswGold)
	im.Rect(46, 4, 76, 7, cswGold)
	im.Rect(24, 4, 34, 7, col{200, 40, 40})
	im.Text(40, 6, "VS", col{255, 255, 255}, tx.Bold(7), "mm")
	im.Text(40, 59, "INSERT COIN", col{255, 255, 255}, tx.Mono(5), "mm")
	return im
}

// cswLogo is the marquee.
func cswLogo() *paint.Canvas {
	im := paint.NewCanvas(128, 32, cswNight)
	im.RectOutline(1, 1, 126, 30, cswPink, 1)
	cswTitle(im, 64, 16, 13)
	return im
}

// cswPoster is the wall poster: the title over the two warriors crossing glowing blades in front of the city.
func cswPoster() *paint.Canvas {
	im := paint.NewCanvas(128, 96, cswNight)
	for y := range 96 { // a purple dusk
		k := float64(y) / 95
		im.Rect(0, float64(y), 128, float64(y)+1, col{12 + 70*k, 6 + 10*k, 30 + 50*k})
	}
	im.Ellipse(44, 26, 84, 66, col{255, 90, 150})
	im.Ellipse(48, 30, 80, 62, col{255, 140, 120})
	cswSkyline(im, 60)
	cswFighter(im, 38, 92, 46, 1, col{8, 2, 18}, cswCyan)
	cswFighter(im, 90, 92, 46, -1, col{8, 2, 18}, cswPink)
	cswTitle(im, 64, 17, 15)
	im.RectOutline(0, 0, 127, 95, cswGold, 2)
	im.Text(64, 89, "NOW PLAYING", cswGold, tx.Bold(6), "mm")
	return im
}

func cyberSoulTextures(add func(string, tx.Draw)) {
	add(texCSWGame, cswGame)
	add(texCSWLogo, cswLogo)
}

// cyberSoul places the machine's screen and marquee (on the model's cabinet) and the poster.
func (g *gen) cyberSoul(k houseKit) {
	x, y := cswX, cswY
	k.s(texCSWGame, x+23, y-11, bf+36, x+25, y+11, bf+62, "e", &g.decor, texMetal)
	k.s(texCSWLogo, x+24, y-14, bf+66, x+26, y+14, bf+76, "e", &g.decor, texMetal)
	// The poster is a studio model, not a sign brush: a 120 x 90 sign in the open room cost 19 leafs.
	px, py := k.world(cswPosterX, cswPosterY)
	g.point("env_sprite", mapkit.Round(px), mapkit.Round(py), bf+cswPosterZ, "model", cswPosterModel,
		"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
}

// The poster model hangs on the south wall (house-local; z above the basement floor), its face 1 unit off it,
// between the west bank of cabinets and the door.
const (
	cswPosterModel                     = "models/justincon_2026/cybersoul_poster.mdl"
	cswPosterX, cswPosterY, cswPosterZ = -120.0, -207.0, 20.0
	cswPosterW, cswPosterH             = 120.0, 90.0
)

// paletted is the canvas as a studio model's 8-bit texture: its 256 most used colours, every pixel mapped to the
// nearest of them.
func paletted(name string, im *paint.Canvas) mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: name, W: im.W, H: im.H, Pix: make([]byte, im.W*im.H), Flags: mapkit.MDLFullbright}
	at := func(i int) [3]uint8 { return [3]uint8{im.Pix[4*i], im.Pix[4*i+1], im.Pix[4*i+2]} }
	count := map[[3]uint8]int{}
	for i := range im.W * im.H {
		count[at(i)]++
	}
	cols := make([][3]uint8, 0, len(count))
	for c := range count {
		cols = append(cols, c)
	}
	slices.SortFunc(cols, func(a, b [3]uint8) int {
		if d := count[b] - count[a]; d != 0 {
			return d
		}
		return slices.Compare(a[:], b[:])
	})
	cols = cols[:min(len(cols), 256)]
	copy(t.Pal[:], cols)
	nearest := map[[3]uint8]byte{}
	for i := range im.W * im.H {
		c := at(i)
		idx, ok := nearest[c]
		if !ok {
			best := math.MaxFloat64
			for j, p := range cols {
				d := 0.0
				for k := range 3 {
					d += math.Pow(float64(c[k])-float64(p[k]), 2)
				}
				if d < best {
					best, idx = d, byte(j)
				}
			}
			nearest[c] = idx
		}
		t.Pix[i] = idx
	}
	return t
}

// cswPosterMDL is the poster: one quad facing north (+y, into the room), its bottom edge at the model's origin.
// Seen from the room (looking south) +x is on the left, so the texture's left edge is at +x.
func cswPosterMDL() *mapkit.StudioModel {
	tex := paletted("cybersoul_poster.bmp", cswPoster())
	w, h := cswPosterW/2, cswPosterH
	v := func(x, z float64, s, t int) mapkit.MDLVert {
		return mapkit.MDLVert{Pos: mapkit.V3{x, 0, z}, S: s, T: t}
	}
	tl, tr := v(w, h, 0, 0), v(-w, h, tex.W-1, 0)
	bl, br := v(w, 0, 0, tex.H-1), v(-w, 0, tex.W-1, tex.H-1)
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{
		Name: "cybersoul_poster.mdl", FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: tex,
		Parts: []mapkit.MDLPart{{{tl, bl, tr}, {tr, bl, br}, {tl, tr, bl}, {tr, br, bl}}},
	}
}

func writeCyberSoulPoster(valve string) error {
	return cswPosterMDL().WriteMDL(filepath.Join(valve, cswPosterModel))
}

var cyberSoulViews = []mapkit.View{
	n0View("cyberSoul", -150, 60, 60, -218, 102, 52),
	n0View("cyberSoulPoster", -120, -40, 64, -120, -207, 64),
}
