package main

import (
	"math"

	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// A four-frame winter postcard for the gallery. The tiny windows, rigging
// and snow are painted at twice the final resolution before WAD conversion.
func exposureMural(f int) tx.Draw {
	return func() *paint.Canvas {
		m := nightFlight{paint.NewCanvas(1024, 512, col{}), math.Pi / 2 * float64(f)}
		m.sky()
		m.valley()
		m.town()
		m.fly()
		m.flurries()
		return m.im.ResizeLanczos(512, 256)
	}
}

type nightFlight struct {
	im    *paint.Canvas
	phase float64
}

var (
	flightInk   = col{16, 18, 55}
	flightSnow  = col{217, 248, 255}
	flightIce   = col{121, 184, 228}
	flightRose  = col{255, 65, 62}
	flightBerry = col{136, 17, 53}
	flightAmber = col{255, 180, 68}
	flightLit   = col{255, 247, 184}
)

func (m nightFlight) poly(c col, xy ...float64) {
	for i := range xy {
		xy[i] *= 2
	}
	m.im.Polygon(xy, c)
}

func (m nightFlight) line(c col, width int, xy ...float64) {
	for i := range xy {
		xy[i] *= 2
	}
	m.im.Line(xy, c, width)
}

func (m nightFlight) oval(c col, x, y, rx, ry float64) {
	m.im.Ellipse(2*(x-rx), 2*(y-ry), 2*(x+rx), 2*(y+ry), c)
}

func (m nightFlight) box(c col, x, y, w, h float64) {
	m.im.Rect(2*x, 2*y, 2*(x+w), 2*(y+h), c)
}

func (m nightFlight) star(x, y, r float64, c col) {
	m.poly(c, x-r, y, x-r*.2, y-r*.2, x, y-r*1.4, x+r*.2, y-r*.2, x+r, y, x+r*.2, y+r*.2, x, y+r*1.4, x-r*.2, y+r*.2)
}

func (m nightFlight) sky() {
	const mx, my = 422., 56.
	for i := range m.im.W {
		x := float64(i) * .5
		hem := 50 + 19*math.Sin(x/45) + 10*math.Cos(x/23) + 2*math.Sin(m.phase+x/16)
		folds := .8 + .14*math.Sin(.43*x) + .06*math.Cos(1.53*x)
		glint := tx.Mix(col{118, 116, 239}, col{58, 253, 181}, .65+.35*math.Cos(x/47))
		for j := range 354 {
			y := float64(j) * .5
			c := tx.Mix(col{10, 14, 51}, col{54, 66, 155}, tx.Smooth(0, 110, y))
			c = tx.Mix(c, col{251, 159, 160}, tx.Smooth(100, 176, y))
			d := hem - y
			k := folds * tx.Smooth(-3, 3, d) * math.Exp(-math.Abs(d)/24)
			k += .18*math.Exp(-math.Abs(d+7)/3) + .26*math.Exp(-math.Abs(d-9)/6)
			c = tx.Mix(c, glint, min(.91, k))
			glow := math.Exp(-((x-mx)*(x-mx) + (y-my)*(y-my)) / 2300)
			c = tx.Mix(c, col{255, 196, 128}, glow*.87)
			m.im.Set(i, j, c)
		}
	}
	rng := tx.Seeded("Slosh stars")
	for i := range 160 {
		x, y := rng.Float64()*512, rng.Float64()*135
		if i%13 == 0 {
			m.star(x, y, 2.1+.45*math.Sin(m.phase+x), flightLit)
		} else {
			m.oval(flightSnow, x, y, .45, .4)
		}
	}
	m.oval(flightLit, mx, my, 32, 32)
	m.oval(col{255, 254, 211}, mx+2, my-2, 29, 29)
	ochre := col{255, 235, 173}
	m.oval(ochre, 402, 54, 6, 7)
	m.oval(ochre, 413, 73, 4, 4)
	m.oval(ochre, 406, 68, 2, 2)
	m.oval(ochre, 428, 38, 3, 2)
	m.poly(col{238, 219, 213}, 389, 72, 464, 72, 476, 74, 459, 75, 373, 75)
	m.poly(col{197, 175, 205}, 406, 81, 462, 81, 449, 83, 394, 83)
}

func (m nightFlight) valley() {
	rng := tx.Seeded("winter ridge")
	for layer := range 3 {
		base := []col{{117, 106, 177}, {67, 78, 146}, {40, 54, 110}}[layer]
		for x := 0.; x <= 512; x++ {
			a := float64(layer)
			h := 124 + 11*a + 9*math.Sin(x/41+a) + 6*math.Sin(x/25-a)
			m.line(base, 2, x, h, x, 204)
			if layer > 0 && rng.Float64() < .4 {
				tree := rng.Float64()*11 + 1
				m.poly(base, x-2, h+3, x, h-tree, x+2, h+3)
			}
		}
	}
	for i := 0.; i < 512; i += 6 {
		y := 148 + 8*math.Sin(i/42) + rng.Float64()*12
		m.box(flightInk, i, y, 8, 30)
		m.box(flightAmber, i+2, y+3, 1, 1)
	}
	// The tower stands clear of the far row.
	for _, x := range []float64{48, 65} {
		m.box(flightInk, x, 128, 2, 39)
	}
	m.line(flightInk, 3, 48, 136, 66, 157, 66, 136, 48, 157)
	m.box(flightInk, 44, 114, 26, 18)
	m.oval(flightInk, 57, 131, 13, 4)
	m.oval(flightIce, 57, 114, 14, 4)
	m.line(flightSnow, 2, 43, 114, 56, 110, 70, 114)
	m.box(flightAmber, 44, 122, 26, 1)
	m.oval(flightRose, 57, 108, 1, 1)
	m.poly(flightIce, 0, 149, 90, 166, 170, 176, 343, 174, 433, 161, 512, 147, 512, 256, 0, 256)
	m.poly(col{164, 211, 245}, 0, 166, 140, 179, 351, 184, 482, 165, 512, 157, 512, 256, 0, 256)
}

// Tiny alternating bulbs on the eaves and in the spruces.
func (m nightFlight) bulbs(x, y, span, sag float64, n int) {
	for i := 0; i <= n; i++ {
		f := float64(i) / float64(n)
		c := []col{flightLit, flightRose, {85, 250, 226}, flightAmber}[i%4]
		m.oval(c, x+f*span, y+sag*4*f*(1-f), 1.4, 1.2)
	}
}

func (m nightFlight) pine(x, y, h float64, lit bool) {
	m.box(flightInk, x-h*.03, y-h*.4, h*.06, h*.4)
	for i := range 4 {
		ty := y - h + float64(i)*h*.18
		r := h * (.095 + .032*float64(i))
		m.poly(flightInk, x, ty, x+r, ty+h*.35, x, ty+h*.30, x-r, ty+h*.35)
		m.poly(col{35, 86, 113}, x, ty, x, ty+h*.28, x-r, ty+h*.35)
		m.poly(flightIce, x, ty, x+r*.65, ty+h*.23, x-r*.17, ty+h*.18, x-r*.8, ty+h*.28)
		m.line(flightSnow, 2, x-r*.58, ty+h*.20, x, ty, x+r*.45, ty+h*.16)
		if lit {
			m.bulbs(x-r*.72, ty+h*.245, r*1.44, h*.055, 4+i)
		}
	}
	if lit {
		m.star(x, y-h, 4, flightLit)
	}
}

func (m nightFlight) house(x, y, w float64, front col) {
	h := w * .49
	m.poly(col{126, 158, 211}, x, y+h, x+w, y+h, x+w+22, y+h+8, x-20, y+h+5)
	m.box(flightInk, x, y, w, h)
	m.box(front, x+1, y+1, w*.77, h-2)
	m.box(col{60, 54, 102}, x+w*.76, y-12, w*.09, 15)
	m.box(flightSnow, x+w*.75, y-13, w*.11, 3)
	m.box(flightInk, x-4, y-1, w+8, 6)
	m.box(flightSnow, x-4, y-4, w+8, 5)
	m.bulbs(x, y+4, w, 2, 13)
	for _, dx := range []float64{.07, .49, .82} {
		px, py := x+dx*w, y+h*.3
		r := min(w*.18, (.95-dx)*w)
		m.box(flightInk, px-1, py-1, r+2, h*.39+2)
		m.box(flightAmber, px, py, r, h*.39)
		m.box(flightLit, px+1, py+1, r-2, h*.28)
		m.line(flightBerry, 2, px+r/2, py, px+r/2, py+h*.39)
		m.line(flightBerry, 2, px, py+h*.18, px+r, py+h*.18)
		m.box(flightSnow, px-1, py+h*.4, r+2, 1)
	}
	d := x + w*.36
	m.box(flightInk, d-w*.075, y+h*.36, w*.15, h*.65)
	m.box(flightAmber, d-w*.053, y+h*.39, w*.106, h*.47)
	m.oval(flightLit, d, y+h*.43, 1.7, 1.7)
	m.poly(flightInk, d-w*.145, y+h*.39, d, y+h*.13, d+w*.145, y+h*.39)
	m.line(flightSnow, 4, d-w*.145, y+h*.39, d, y+h*.13, d+w*.145, y+h*.39)
	m.poly(flightLit, d-w*.052, y+h, d+w*.052, y+h, d+12, y+h+6, d-17, y+h+6)
}

func (m nightFlight) town() {
	m.pine(24, 180, 50, false)
	m.pine(128, 180, 44, false)
	m.pine(362, 184, 46, false)
	m.pine(475, 175, 46, false)
	m.house(44, 167, 74, col{26, 89, 137})
	m.house(386, 164, 69, col{153, 68, 83})
	m.house(108, 180, 65, col{115, 60, 96})
	m.house(331, 181, 61, col{30, 105, 137})
	m.poly(flightSnow, 0, 202, 109, 213, 192, 211, 371, 217, 456, 201, 512, 219, 512, 256, 0, 256)
	m.hall()
	m.pine(95, 233, 65, false)
	m.pine(434, 225, 64, false)
	m.pine(32, 252, 109, true)
	m.pine(489, 254, 114, true)
	m.poly(flightIce, 0, 232, 113, 243, 208, 250, 321, 250, 429, 233, 512, 236, 512, 256, 0, 256)
	m.poly(flightSnow, 0, 240, 130, 249, 224, 255, 0, 255)
	m.poly(flightSnow, 369, 256, 512, 240, 512, 256)
}

// A cutaway through the snowbank shows two teams, eight CRTs and a stage.
func (m nightFlight) hall() {
	pink, blue := col{254, 77, 173}, col{53, 229, 255}
	m.box(flightInk, 134, 198, 242, 49)
	m.box(col{66, 43, 118}, 141, 203, 228, 39)
	m.poly(flightInk, 129, 202, 148, 188, 364, 188, 383, 202)
	m.box(flightIce, 128, 193, 256, 5)
	m.box(flightSnow, 127, 190, 258, 4)
	for _, v := range []struct {
		x float64
		c col
	}{{143, pink}, {269, blue}} {
		m.box(v.c, v.x, 201, 100, 2)
		m.box(v.c, v.x, 237, 100, 2)
		for i := range 4 {
			x := v.x + 10 + float64(i)*20
			m.box(flightInk, x-1, 212, 18, 13)
			m.box(v.c, x+1, 213, 14, 9)
			m.box(flightSnow, x+3, 214, 10, 6)
			m.box(flightInk, x-3, 225, 22, 3)
			m.oval(flightInk, x+8, 226, 4, 5)
			m.oval(flightInk, x+8, 236, 7, 6)
		}
	}
	m.oval(flightInk, 256, 215, 16, 16)
	m.oval(flightLit, 256, 215, 12, 12)
	m.oval(flightInk, 260, 211, 11, 11)
	m.star(262, 217, 4, pink)
	m.bulbs(151, 197, 210, 1, 26)
	m.poly(flightSnow, 115, 200, 158, 246, 111, 249)
	m.poly(flightSnow, 394, 196, 355, 247, 405, 247)
}

func (m nightFlight) fly() {
	m.prop()
	// Rudder, tailplane and undercarriage.
	m.poly(flightInk, 103, 122, 102, 86, 115, 84, 145, 119, 146, 129)
	m.poly(flightRose, 105, 121, 104, 88, 114, 87, 140, 118)
	m.line(flightAmber, 5, 106, 94, 119, 93)
	m.poly(flightBerry, 82, 129, 103, 120, 160, 111, 173, 119, 118, 132)
	m.line(flightRose, 6, 83, 126, 122, 118, 162, 112)
	for _, x := range []float64{249, 291} {
		m.line(flightInk, 6, x-18, 122, x, 151, x+12, 116)
		m.oval(flightInk, x, 151, 10, 10)
		m.oval(flightIce, x, 151, 6, 6)
		m.oval(flightBerry, x, 151, 4, 4)
		m.oval(flightLit, x+1, 150, 1.5, 1.5)
	}
	m.pilot()
	// Red enamel, a tapered gold stripe and a snowflake roundel.
	m.poly(flightInk, 102, 120, 190, 94, 248, 89, 252, 81, 305, 72, 328, 78, 338, 93, 330, 116, 284, 130, 197, 136, 105, 129)
	m.poly(flightBerry, 106, 122, 193, 96, 249, 91, 254, 83, 306, 75, 327, 80, 332, 112, 282, 127, 205, 134, 106, 127)
	m.poly(flightRose, 106, 122, 191, 96, 250, 91, 254, 83, 305, 75, 315, 99, 214, 122, 159, 126)
	m.line(col{255, 149, 92}, 4, 121, 117, 190, 96, 249, 91, 255, 84, 309, 76)
	m.poly(flightAmber, 110, 124, 211, 106, 298, 87, 304, 93, 215, 111, 149, 122)
	m.oval(flightInk, 189, 115, 15, 15)
	m.oval(flightLit, 189, 115, 12, 12)
	for i := range 6 {
		a := math.Pi * float64(i) / 3
		dx, dy := math.Sin(a), math.Cos(a)
		m.line(flightBerry, 3, 189, 115, 189+9*dx, 115+9*dy)
		m.line(flightBerry, 2, 189+6*dx-2*dy, 115+6*dy+2*dx, 189+4*dx, 115+4*dy, 189+6*dx+2*dy, 115+6*dy-2*dx)
	}
	// Ribbed engine and polished spinner.
	m.poly(flightInk, 299, 74, 322, 71, 337, 81, 343, 103, 336, 115, 311, 124)
	for x := 303.; x < 325; x += 5 {
		m.line(col{106, 101, 129}, 4, x, 76-(x-303)/6, x+11, 120-(x-303)/3)
	}
	m.poly(flightRose, 322, 74, 332, 74, 345, 82, 349, 100, 341, 112, 333, 115)
	m.line(flightAmber, 6, 325, 75, 336, 111)
	m.oval(flightAmber, 350, 91, 10, 7)
	m.oval(flightLit, 354, 89, 5, 3)
	// Struts and the pair of foreshortened wings, seen from slightly above.
	m.line(flightInk, 5, 272, 117, 268, 59, 297, 110, 307, 54)
	m.line(flightSnow, 1, 270, 111, 304, 56)
	m.line(flightIce, 1, 270, 59, 300, 105)
	m.poly(flightInk, 243, 56, 266, 43, 344, 31, 349, 36, 324, 55, 250, 66)
	m.poly(flightBerry, 244, 55, 268, 44, 344, 32, 346, 37, 322, 54, 250, 64)
	m.poly(flightRose, 244, 55, 268, 44, 344, 32, 323, 47, 246, 59)
	m.line(flightAmber, 5, 255, 59, 276, 45)
	m.line(flightLit, 3, 245, 55, 268, 44, 343, 32)
	m.poly(flightInk, 264, 113, 312, 105, 283, 136, 201, 151, 198, 142)
	m.poly(flightBerry, 264, 115, 308, 107, 282, 134, 202, 149, 200, 143)
	m.poly(flightRose, 264, 114, 308, 107, 277, 128, 201, 144)
	m.line(flightAmber, 8, 221, 138, 273, 114)
	m.line(flightLit, 3, 201, 143, 264, 114, 303, 108)
}

func (m nightFlight) pilot() {
	x, y := 209., 64.
	// A mitten waving out of the open cockpit, scarf tails in the slipstream.
	s := 2 * math.Sin(m.phase)
	m.poly(flightBerry, 203, 79, 146, 69, 110, 75+s, 70, 57-s, 54, 64-s, 102, 85+s, 144, 83, 202, 94)
	m.poly(flightRose, 203, 79, 153, 71, 113, 73+s, 75, 55-s, 51, 58-s, 112, 80+s, 145, 76, 198, 87)
	m.poly(flightRose, 180, 80, 146, 93-s, 114, 86+s, 97, 89+s, 147, 99-s, 202, 84)
	m.line(flightAmber, 4, 85, 61-s, 73, 68-s)
	m.line(flightInk, 7, 203, 92, 166, 76, 149, 53)
	m.oval(flightBerry, 146, 49, 8, 10)
	m.oval(flightRose, 144, 47, 7, 9)
	m.oval(flightRose, 154, 47, 3, 5)
	m.line(flightLit, 6, 144, 59, 155, 54)
	m.oval(flightIce, x, 98, 28, 23)
	m.oval(flightSnow, x+6, 96, 20, 17)
	m.oval(flightInk, x, y, 28, 28)
	m.oval(flightIce, x, y, 26, 26)
	m.oval(flightSnow, x+4, y-2, 22, 24)
	m.oval(col{255, 255, 243}, x+7, y-1, 19, 20)
	// The familiar tilted top hat, bright band and crooked smile.
	m.poly(flightInk, 180, 19, 215, 12, 225, 40, 189, 48)
	m.poly(col{57, 62, 117}, 182, 20, 191, 19, 201, 45, 191, 46)
	m.line(flightRose, 10, 188, 39, 222, 31)
	m.line(flightLit, 2, 181, 18, 215, 11, 223, 31)
	m.line(flightInk, 11, 176, 49, 233, 35)
	m.line(flightIce, 2, 176, 45, 233, 31)
	m.oval(flightInk, 205, 58, 3, 4)
	m.oval(flightInk, 223, 55, 3, 4)
	m.oval(flightSnow, 206, 57, 1, 1)
	m.oval(flightSnow, 224, 54, 1, 1)
	m.oval(col{255, 169, 137}, 197, 67, 5, 3)
	m.poly(flightBerry, 215, 59, 247, 56, 218, 68)
	m.poly(flightAmber, 215, 59, 247, 56, 216, 65)
	m.line(col{240, 109, 32}, 2, 222, 59, 223, 63)
	for i := range 6 {
		a := .35 + .45*float64(i)
		m.oval(flightInk, 215+13*math.Cos(a), 67+9*math.Sin(a), 1.4, 1.4)
	}
	m.line(flightBerry, 17, 184, 85, 198, 89, 218, 87, 231, 82)
	m.line(flightRose, 8, 184, 83, 198, 87, 218, 85, 231, 80)
	m.line(flightAmber, 5, 192, 86, 191, 91)
	m.poly(flightIce, 238, 95, 235, 79, 245, 74, 255, 86, 254, 94)
	m.line(flightSnow, 3, 235, 92, 234, 78, 245, 74, 254, 85)
}

func (m nightFlight) prop() {
	// The two blades exchange places in four steps. The narrow axis is
	// foreshortened because the disk is almost edge on.
	for _, sign := range []float64{-1, 1} {
		a := m.phase/2 + .26
		dy := sign * math.Cos(a)
		dx := sign*.26*math.Sin(a) + .23*dy
		m.line(flightIce, 7, 350, 91, 350+44*dx, 91+44*dy)
		m.line(flightLit, 5, 350+37*dx, 91+37*dy, 350+44*dx, 91+44*dy)
		for i := range 9 {
			t := a - .1*float64(i)
			y := sign * 44 * math.Cos(t)
			x := sign*13*math.Sin(t) + .23*y
			m.oval(flightSnow, 350+x, 91+y, .5, .65)
		}
	}
}

func (m nightFlight) flurries() {
	r := tx.Seeded("Slosh flurries")
	for i := range 220 {
		x, y := r.Float64()*512, r.Float64()*250
		if x > 175 && x < 245 && y < 100 {
			continue
		}
		// Shrink each flake to a pinprick as its short flight wraps.
		d := math.Mod(12*r.Float64()+6*m.phase/math.Pi, 12)
		x, y = x-d*.3, y+d
		size := (.7 + r.Float64()*.65) * math.Sin(d*math.Pi/12)
		if i%17 == 0 {
			m.star(x, y, size*2, flightSnow)
		} else {
			m.oval(flightSnow, x, y, size, size)
		}
	}
}
