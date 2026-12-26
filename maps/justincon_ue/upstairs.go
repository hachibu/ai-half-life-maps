package main

import (
	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Two-story houses (layout.House.TwoStory): an upper floor from the walkable roof's level (roof) to an upper roof
// at layout.Roof2, up inside stairs along the back wall. The rooftop bridges come in through doors in the upper
// floor's side walls, so the roof loop runs through the bedroom; the old flat roof stays as a deep eave all round.

const (
	up0 = roof              // the upper floor
	up1 = layout.Roof2 - 16 // its ceiling (the upper roof slab is up1..Roof2)
)

// backWindow is the x span of the ground floor's back window: two-story houses move it off the stairs.
func backWindow(h layout.House) [2]float64 {
	if h.TwoStory {
		return [2]float64{64, 160}
	}
	return [2]float64{-160, -64}
}

// chimneyTop is the height of the chimney's top (it runs up past the upper roof on two-story houses).
func chimneyTop(h layout.House) float64 {
	if h.TwoStory {
		return layout.Roof2 + 52
	}
	return 196
}

// bridgeSides are the house-local x sides (-1 or +1) that a rooftop bridge reaches.
func bridgeSides(h layout.House) map[float64]bool {
	f := layout.Footprint(h)
	out := map[float64]bool{}
	for _, b := range bridges() {
		if b[3] <= f[1] || b[1] >= f[3] {
			continue
		}
		var wx float64
		switch {
		case b[2] >= f[0]-1 && b[2] <= f[0]+1:
			wx = f[0]
		case b[0] >= f[2]-1 && b[0] <= f[2]+1:
			wx = f[2]
		default:
			continue
		}
		for _, sx := range []float64{-1, 1} {
			if x, _ := layout.L2W(h, sx*256, 0); x > wx-1 && x < wx+1 {
				out[sx] = true
			}
		}
	}
	return out
}

// stairsUp are the inside stairs along the back wall, from the west wall up to the upper floor, under the
// stairwell cut out of the ceiling (houseWalls): a 40-unit bottom step, wide enough to step onto from the room's
// side, then 15 more of 9 units each.
func (g *gen) stairsUp(k houseKit) {
	k.b(-240, 128, 0, -200, 208, 9, texTrim, faces{sideTop: texStep})
	for j := 2.0; j <= 16; j++ {
		x0 := -200 + (j-2)*160/15
		k.b(x0, 128, 0, x0+160.0/15, 208, 9*j, texTrim, faces{sideTop: texStep})
	}
}

// upstairs builds a two-story house's upper floor: walls with windows and bridge doors, the upper roof and its
// eaves, the railing round the stairwell, a bedroom and a computer desk, lights.
func (g *gen) upstairs(k houseKit) {
	h := k.h
	sd := sideTex(h)
	g.stairsUp(k)
	wall := func(x0, x1, y0, y1 float64, openings [][4]float64, inner string) {
		ff := faces{inner: texWallpaper}
		cur := x0
		for _, o := range sortedOpenings(openings) {
			if o[0] > cur {
				k.b(cur, y0, up0, o[0], y1, up1, sd, ff)
			}
			if o[2] > up0 {
				k.b(o[0], y0, up0, o[1], y1, o[2], sd, ff)
			}
			k.b(o[0], y0, o[3], o[1], y1, up1, sd, ff)
			cur = o[1]
		}
		if cur < x1 {
			k.b(cur, y0, up0, x1, y1, up1, sd, ff)
		}
	}
	const w0, w1 = up0 + 40, up0 + 100 // window sill and head
	wins := [][4]float64{{-200, -104, w0, w1}, {104, 200, w0, w1}}
	if isTudor(h) {
		// The small diamond-light gable opens into the upper room.
		z := tudorTallGableSill
		wins = append(wins, [4]float64{-gablePaneHalfWidth, gablePaneHalfWidth, z, z + gablePaneHeight})
	}
	wall(-256, 256, -224, -208, wins, "n")
	bw := backWindow(h)
	wall(-256, 256, 208, 224, [][4]float64{{-200, -104, w0, w1}, {bw[0], bw[1], w0, w1}}, "s")
	doors := bridgeSides(h)
	for _, sx := range []float64{-1, 1} {
		x0, x1, inner := -256.0, -240.0, "e"
		if sx > 0 {
			x0, x1, inner = 240, 256, "w"
		}
		open := [4]float64{-60, 60, w0, w1} // a window, or the door the bridge comes in by
		if doors[sx] {
			open = [4]float64{-32, 32, up0, up0 + 112}
		}
		ff := faces{inner: texWallpaper}
		k.b(x0, -208, up0, x1, open[0], up1, sd, ff)
		if open[2] > up0 {
			k.b(x0, open[0], up0, x1, open[1], open[2], sd, ff)
		}
		k.b(x0, open[0], open[3], x1, open[1], up1, sd, ff)
		k.b(x0, open[1], up0, x1, 208, up1, sd, ff)
		side := "left"
		if sx > 0 {
			side = "right"
		}
		if doors[sx] { // door frame
			k.wallBox(side, -36, -32, 0, 3, up0, up0+112, texTrim, nil)
			k.wallBox(side, 32, 36, 0, 3, up0, up0+112, texTrim, nil)
			k.wallBox(side, -36, 36, 0, 3, up0+112, up0+118, texTrim, nil)
		} else {
			k.windowAt(side, -60, 60, w0, w1, false)
			g.glass = append(g.glass, k.pane(sx*246, -60, w0, sx*250, 60, w1))
		}
	}
	// glass and frames of the front and back windows
	for _, w := range [][2]float64{{-200, -104}, {104, 200}} {
		g.glass = append(g.glass, k.pane(w[0], -218, w0, w[1], -214, w1))
		k.windowAt("front", w[0], w[1], w0, w1, true)
	}
	for _, w := range [][2]float64{{-200, -104}, {bw[0], bw[1]}} {
		g.glass = append(g.glass, k.pane(w[0], 214, w0, w[1], 218, w1))
		k.windowAt("back", w[0], w[1], w0, w1, false)
	}
	// upper roof (not walkable: nothing reaches it) with its own eaves, and corner boards
	k.b(-256, -224, up1, 256, 224, layout.Roof2, texTrim, faces{sideTop: texRoofsnow, sideBottom: texCeiling})
	top := faces{sideTop: texRoofsnow, sideBottom: texTrim}
	for _, e := range [][4]float64{{-280, -248, 280, -224}, {-280, 224, 280, 248}, {-280, -224, -256, 224}, {256, -224, 280, 224}} {
		k.b(e[0], e[1], layout.Roof2-10, e[2], e[3], layout.Roof2, texTrim, top, &g.decor)
	}
	for _, c := range [][2]float64{{-258, -226}, {250, -226}, {-258, 218}, {250, 218}} {
		k.b(c[0], c[1], up0+12, c[0]+8, c[1]+8, up1, texTrim, nil, &g.decor)
	}
	// railing round the stairwell (solid: routes walk round it)
	k.b(-240, 124, up0, -48, 128, up0+36, texTrim, nil)
	g.bedroom(k)
}

// bedroom furnishes the upper floor, keeping the middle (local y -40..40, the bridges' way through) clear.
func (g *gen) bedroom(k houseKit) {
	z := up0
	// bed against the west wall: headboard, frame, quilted mattress, pillow
	k.b(-240, -200, z, -234, -120, z+46, texStep, nil)
	k.b(-234, -196, z, -150, -124, z+14, texStep, nil)
	k.b(-233, -195, z+14, -151, -125, z+24, texQuilt, nil)
	k.b(-231, -188, z+24, -215, -132, z+29, texTrim, nil, &g.decor)
	// nightstand and its lamp
	k.b(-236, -116, z, -214, -96, z+22, texStep, nil)
	k.b(-229, -110, z+22, -221, -102, z+34, texLamp, nil, &g.decor)
	k.light(-225, -106, z+40, [3]int{255, 214, 160}, 70)
	// Bookshelf along the east wall, away from the Tudor gable glazing.
	k.b(226, -202, z, 240, -102, z+72, texStep, faces{"w": texBooks})
	k.b(120, -206, z, 200, -186, z+36, texStep, nil)
	// computer desk under the back window: CRT, keyboard, chair
	k.b(110, 182, z, 230, 206, z+30, texDesk, nil)
	k.b(172, 190, z+30, 208, 206, z+60, texCrt, nil)
	k.s(texCrtTerm, 176, 186, z+34, 204, 190, z+56, "s", &g.decor, texCrt)
	k.b(168, 176, z+30, 212, 184, z+32, texMetal, nil, &g.decor)
	k.b(177, 146, z, 203, 170, z+16, texCouch, nil)
	k.b(177, 142, z, 203, 146, z+40, texCouch, nil)
	// rug, lights
	k.b(-130, -70, z, 70, 70, z+1, texRug, nil, &g.decor)
	k.lightNamed(-100, -100, up1-20, [3]int{255, 225, 185}, 110)
	k.lightNamed(120, 100, up1-20, [3]int{230, 235, 255}, 90)
}

// livingRoom: a sofa with arms and a back against the west wall, a coffee table, an armchair, the TV on a low
// stand, a picture. Kept to a few brushes: every house has one, and each brush costs BSP leafs nine times over.
// The way from the door to the kitchen and the stairs stays clear.
func (g *gen) livingRoom(k houseKit) {
	k.b(-236, -150, 0, -200, -30, 16, seatCloth+k.h.Name, nil)  // seat
	k.b(-240, -156, 0, -228, -24, 44, seatCloth+k.h.Name, nil)  // back
	k.b(-228, -156, 0, -204, -150, 28, seatCloth+k.h.Name, nil) // arms
	k.b(-228, -30, 0, -204, -24, 28, seatCloth+k.h.Name, nil)
	k.b(-150, -116, 0, -94, -64, 16, texStep, faces{"n": texShelf, "s": texShelf, "e": texShelf, "w": texShelf}) // coffee table
	k.b(24, -150, 0, 40, -70, 32, texStep, nil)                                                                  // TV stand
	k.b(-150, 10, 0, -112, 46, 16, seatCloth+k.h.Name, nil)                                                      // armchair facing the TV
	k.b(-156, 6, 0, -150, 50, 40, seatCloth+k.h.Name, nil)
	k.s(texPicture, 37, -140, 84, 39, -80, 120, "w", &k.g.decor, texStep)
}

// kitchen: a stove and a sink set into the counter, a dining table with a bench each side.
func (g *gen) kitchen(k houseKit) {
	k.fitTop(199, -150, 36, 239, -110, 37, texStove) // the burners / basin fit the counter-top exactly
	k.fitTop(201, -70, 36, 239, -40, 37, texSink)
	k.b(90, -110, 14, 150, -60, 30, texStep, faces{sideTop: texShoptable}) // dining table
	k.b(90, -128, 0, 150, -116, 16, texStep, nil)                          // benches
	k.b(90, -54, 0, 150, -42, 16, texStep, nil)
}

// quilt is a patchwork bedspread.
func quilt() *paint.Canvas {
	r := tx.Seeded(texQuilt)
	im := paint.NewCanvas(64, 64, col{200, 190, 170})
	pal := []col{{170, 60, 60}, {60, 90, 150}, {220, 200, 150}, {90, 130, 90}, {200, 120, 60}}
	for y := 0; y < 64; y += 16 {
		for x := 0; x < 64; x += 16 {
			c := pal[r.IntN(len(pal))]
			im.Rect(float64(x)+1, float64(y)+1, float64(x)+14, float64(y)+14, c)
			im.Rect(float64(x)+5, float64(y)+5, float64(x)+10, float64(y)+10, pal[r.IntN(len(pal))])
		}
	}
	return im
}

// books are shelves of book spines.
func books() *paint.Canvas {
	r := tx.Seeded(texBooks)
	im := paint.NewCanvas(64, 64, col{70, 45, 25})
	for shelf := range 4 {
		y0 := float64(shelf*16 + 2)
		for x := 2.0; x < 62; {
			w := float64(2 + r.IntN(4))
			c := col{60 + float64(r.IntN(160)), 40 + float64(r.IntN(120)), 40 + float64(r.IntN(120))}
			im.Rect(x, y0+float64(r.IntN(3)), x+w-1, y0+12, c)
			x += w
		}
		im.Rect(0, y0+13, 63, y0+15, col{90, 60, 35})
	}
	return im
}

// picture is a framed snowy landscape.
func picture() *paint.Canvas {
	im := paint.NewCanvas(64, 32, col{70, 45, 25})
	im.Rect(3, 3, 60, 28, col{150, 180, 220})
	im.Polygon([]float64{3, 28, 20, 12, 34, 24, 46, 10, 60, 28}, col{235, 240, 245})
	im.Polygon([]float64{10, 28, 14, 18, 18, 28}, col{40, 90, 50})
	return im
}

// stove is four burners; sink a basin with a tap.
func stove() *paint.Canvas {
	im := paint.NewCanvas(32, 32, col{40, 40, 44})
	for _, c := range [][2]float64{{9, 9}, {23, 9}, {9, 23}, {23, 23}} {
		im.EllipseOutline(c[0]-6, c[1]-6, c[0]+6, c[1]+6, col{120, 120, 125}, 2)
	}
	return im
}

func oven() *paint.Canvas {
	im := paint.NewCanvas(32, 32, col{200, 200, 205})
	im.Rect(4, 10, 27, 28, col{40, 40, 44})
	im.Rect(6, 12, 25, 26, col{70, 60, 50})
	im.Rect(4, 4, 27, 6, col{120, 120, 125})
	return im
}

// shelf is the side of a low table with a shelf of magazines.
func shelf() *paint.Canvas {
	im := paint.NewCanvas(32, 16, col{95, 60, 30})
	im.Rect(2, 6, 29, 14, col{50, 32, 18})
	for x := 3.0; x < 29; x += 4 {
		im.Rect(x, 8, x+2, 14, col{180 - x*3, 60 + x*4, 90})
	}
	return im
}

func sink() *paint.Canvas {
	im := paint.NewCanvas(32, 32, col{200, 200, 205})
	im.RoundedRect(5, 5, 27, 27, 4, col{150, 155, 165})
	im.Ellipse(14, 14, 18, 18, col{60, 60, 66})
	return im
}

// rug is a braided oval-ish rag rug, in rings.
func rug() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{120, 70, 50})
	rings := []col{{150, 60, 50}, {190, 160, 110}, {80, 90, 120}, {160, 110, 70}}
	for i := range 8 {
		f := float64(i * 4)
		im.RectOutline(f, f, 63-f, 63-f, rings[i%len(rings)], 4)
	}
	return im
}
