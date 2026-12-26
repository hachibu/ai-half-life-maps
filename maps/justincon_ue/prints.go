package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Seven small screen prints. Andy and the hockey player have real objects
// hanging here. The colors under the glass pick up the room's own lighting.
var homePrints = [...]struct {
	id   string
	draw func(nightFlight)
}{
	{"N0", arcadePrint},
	{"N1", transitPrint},
	{"N2", dialPrint},
	{"N3", bloomPrint},
	{"S0", airPrint},
	{"S2", cocoaPrint},
	{"E", vinylPrint},
}

func init() {
	register(feature{name: "parlour prints", views: []mapkit.View{
		homeView(houseNamed("N2"), "linked", -138, 73, 70, -236, 61, 73),
	}, build: func(g *gen) {
		for _, p := range homePrints {
			k := houseKit{g, houseNamed(p.id)}
			k.s("UE_ART_"+p.id, -240, 12, 40, -236, 110, 111, "e", &g.decor, texStep)
		}
	}, textures: func(add func(string, tx.Draw)) {
		for _, p := range homePrints {
			add("UE_ART_"+p.id, func() *paint.Canvas {
				m := nightFlight{im: paint.NewCanvas(512, 384, printIvory)}
				p.draw(m)
				// Mitered wooden frame, gold liner and cream mount.
				for i, c := range []col{{35, 22, 28}, {131, 75, 50}, {188, 120, 72}, {95, 46, 38}, flightAmber, {68, 38, 30}, printIvory, printIvory, printIvory, printIvory, {218, 184, 142}} {
					v := 2 * float64(i)
					m.im.RectOutline(v, v, 511-v, 383-v, c, 2)
				}
				return m.im.ResizeLanczos(256, 192)
			})
		}
	}})
}

var (
	printIvory = col{255, 236, 188}
	printSea   = col{15, 94, 98}
	printMint  = col{94, 234, 196}
	printPink  = col{235, 49, 126}
	printRed   = col{215, 55, 40}
)

func arcadePrint(m nightFlight) {
	plum := col{52, 16, 100}
	m.box(plum, 0, 0, 256, 192)
	for i := range 11 {
		y := float64(i * 9)
		m.box(tx.Mix(printPink, plum, y/90), 0, 106-y, 256, 9)
	}
	m.oval(flightAmber, 129, 85, 61, 61)
	for i := range 7 {
		y := 58 + float64(i*8)
		m.box(tx.Mix(plum, printPink, (y-50)/60), 0, y, 256, float64(i+1))
	}
	m.poly(flightInk, 0, 108, 12, 79, 39, 90, 58, 68, 107, 109, 173, 106, 206, 69, 222, 76, 239, 57, 256, 92, 256, 192, 0, 192)
	for i := -8.; i <= 8; i++ {
		m.line(printPink, 2, 128+i*8, 110, 128+i*60, 192)
	}
	for _, y := range []float64{110, 114, 120, 129, 142, 164} {
		m.line(printPink, 2, 0, y, 256, y)
	}
	m.poly(flightInk, 29, 163, 70, 125, 197, 125, 226, 163, 226, 192, 29, 192)
	m.poly(flightIce, 40, 160, 74, 129, 193, 129, 216, 160)
	m.oval(flightInk, 126, 143, 31, 10)
	m.oval(plum, 125, 139, 21, 8)
	m.oval(flightInk, 125, 137, 15, 7)
	m.line(flightInk, 36, 106, 95, 125, 135)
	m.line(flightIce, 19, 106, 95, 125, 135)
	m.line(flightSnow, 5, 106, 102, 123, 135)
	m.oval(flightInk, 103, 80, 36, 35)
	m.oval(printRed, 103, 80, 29, 28)
	m.oval(flightRose, 99, 74, 23, 21)
	m.oval(printIvory, 92, 65, 9, 6)
	m.box(col{71, 58, 118}, 43, 166, 169, 8)
	for j := range 3 {
		m.box([]col{flightRose, flightAmber, printMint}[j], 175+float64(j*12), 168, 7, 3)
	}
	for i, x := range []float64{74, 174, 199} {
		y := []float64{145, 138, 151}[i]
		m.oval(flightInk, x, y+4, 12, 7)
		m.oval([]col{flightRose, flightAmber, printMint}[i], x, y, 10, 6)
		m.oval(printIvory, x-3, y-2, 4, 1)
	}
	for _, x := range []float64{33, 62, 190, 214} {
		m.star(x, 20+math.Mod(x, 33), 4, flightSnow)
	}
}

func transitPrint(m nightFlight) {
	cobalt := col{30, 64, 123}
	m.box(flightInk, 0, 0, 256, 192)
	rng := tx.Seeded("Greg's ephemeris")
	for range 55 {
		m.star(256*rng.Float64(), 150*rng.Float64(), .5+1.5*rng.Float64(), flightSnow)
	}
	// Painted back-to-front so the ring passes behind the northern hemisphere.
	for i := range 2 {
		for j, c := range []col{flightIce, printIvory, flightAmber, cobalt} {
			for k := range 260 {
				a := math.Pi * (float64(k)/259 + 1 - float64(i))
				u, v := (111-float64(j)*6)*math.Cos(a), (28-float64(j)*3)*math.Sin(a)
				m.oval(c, 129+u+.35*v, 90-.35*u+v, 2, 2)
			}
		}
		if i == 0 {
			m.oval(col{237, 118, 63}, 129, 90, 57, 57)
			m.oval(flightAmber, 123, 84, 51, 51)
			m.oval(printIvory, 116, 79, 42, 43)
			m.line(flightAmber, 10, 85, 55, 116, 58, 157, 44)
			m.line(flightAmber, 5, 78, 68, 111, 70, 166, 52)
			m.line(flightIce, 6, 98, 129, 138, 122, 171, 108)
		}
	}
	for _, v := range [][3]float64{{46, 60, 18}, {214, 120, 10}, {204, 36, 7}} {
		x, y, r := v[0], v[1], v[2]
		m.oval(cobalt, x, y, r, r)
		m.oval(flightIce, x-r*.3, y-r*.3, r*.69, r*.69)
	}
	m.poly(cobalt, 0, 105, 75, 166, 126, 150, 174, 162, 224, 142, 256, 106, 256, 192, 0, 192)
	m.poly(flightIce, 0, 165, 45, 143, 70, 161, 93, 173, 177, 169, 206, 155, 238, 159, 256, 152, 256, 192, 0, 192)
	for i, x := range []float64{20, 39, 70, 197, 218, 237} {
		m.pine(x, 188, []float64{84, 57, 37, 31, 54, 94}[i], false)
	}
}

func dialPrint(m nightFlight) {
	m.box(col{68, 49, 120}, 0, 0, 256, 192)
	for y := 15.; y < 192; y += 16 {
		for x := 15.; x < 256; x += 16 {
			m.box(flightIce, x, y, 1, 1)
		}
	}
	for i, x := range []float64{31, 146} {
		c := []col{flightRose, printMint}[i]
		m.box(flightInk, x+6, 70, 81, 73)
		m.box(printIvory, x, 64, 80, 65)
		m.box(flightIce, x, 121, 80, 8)
		m.box(flightInk, x+8, 71, 64, 43)
		m.box(c, x+11, 74, 58, 37)
		for _, u := range []float64{28, 52} {
			m.box(flightInk, x+u, 82, 5, 10)
		}
		m.line(flightInk, 6, x+31, 97, x+31, 101, x+50, 101, x+50, 97)
		m.box(c, x+66, 117, 6, 3)
		m.poly(flightInk, x-3, 154, x+8, 134, x+77, 134, x+88, 154, x+88, 159, x-3, 159)
		m.poly(printIvory, x-3, 154, x+8, 134, x+77, 134, x+88, 154)
		for j := range 9 {
			m.box(flightInk, x+10+float64(j)*7, 139, 5, 4)
		}
		m.box(flightInk, x+24, 147, 34, 3)
	}
	m.line(flightAmber, 5, 70, 64, 70, 37, 183, 37, 183, 64)
	for j, s := range []string{"01100110", "11111111", "11111111", "01111110", "00111100", "00011000"} {
		for i, c := range s {
			if c == '1' {
				m.box(printPink, 100+7*float64(i), 21+7*float64(j), 7, 7)
			}
		}
	}
	m.box(printIvory, 109, 29, 8, 6)
}

func bloomPrint(m nightFlight) {
	m.box(col{249, 196, 118}, 0, 0, 256, 192)
	m.oval(printIvory, 140, 83, 73, 72)
	m.box(printSea, 0, 147, 256, 50)
	m.oval(flightInk, 138, 161, 64, 8)
	for _, x := range []float64{46, 60, 74, 90, 170, 186, 202, 218} {
		m.oval(printRed, x, 27-6*math.Cos(x/13), 2, 2)
	}
	for _, d := range []float64{-1, 1} {
		for j := range 3 {
			y := 95 + float64(j*19)
			x := 128 + d*(63+float64(j*11))
			m.oval(printSea, x, y, 26, 8)
			m.poly(printSea, 128, y+12, x, y-8, x, y+8)
			m.line(printMint, 2, 128, y+12, x+d*16, y)
		}
	}
	for i, v := range [][2]float64{{63, 65}, {125, 46}, {191, 66}} {
		x, y := v[0], v[1]
		m.line(printSea, 8, x, y, 126, 129)
		for j := range 9 {
			a := float64(j) * math.Pi * 2 / 9
			m.oval([]col{printRed, printPink, printRed}[i], x+19*math.Sin(a), y+19*math.Cos(a), 10, 10)
		}
		m.oval(flightInk, x, y, 14, 14)
		m.oval(flightAmber, x, y, 8, 8)
		m.oval(printIvory, x-2, y-2, 3, 3)
	}
	m.oval(printRed, 128, 134, 41, 31)
	m.box(printRed, 98, 102, 60, 14)
	for _, x := range []float64{103, 128, 153} {
		m.oval(printIvory, x, 133, 9, 17)
		m.oval(flightAmber, x, 131, 5, 9)
	}
}

func airPrint(m nightFlight) {
	m.box(printSea, 0, 0, 256, 192)
	m.oval(flightAmber, 145, 84, 71, 70)
	m.poly(col{195, 87, 43}, 0, 166, 145, 108, 256, 161, 256, 192, 0, 192)
	m.poly(flightInk, 0, 153, 48, 136, 98, 151, 153, 130, 220, 124, 256, 143, 256, 192, 0, 192)
	// Landing lights and the control tower.
	m.poly(printSea, 22, 187, 195, 147, 227, 147, 189, 187)
	for i := range 6 {
		t := float64(i*i) / 25
		m.line(printIvory, 3, 202-94*t, 151+28*t, 206-86*t, 149+26*t)
		m.oval(flightAmber, 218-31*t, 151+27*t, 1.5, 1.5)
	}
	m.box(flightInk, 214, 101, 9, 29)
	m.poly(flightInk, 204, 97, 232, 97, 224, 115, 214, 115)
	m.box(flightIce, 209, 100, 18, 3)
	m.oval(flightRose, 218, 94, 2, 2)
	for i, x := range []float64{26, 57, 174, 207} {
		y := []float64{55, 121, 117, 79}[i]
		m.poly(printIvory, x-29, y+4, x+3, y-5, x+30, y+3)
		m.oval(printIvory, x, y, 11, 8)
	}
	// A twin prop climbing into the light, in the house model's livery.
	m.poly(printIvory, 0, 190, 0, 156, 107, 95, 111, 100)
	m.poly(printRed, 0, 164, 0, 151, 107, 95)
	m.poly(flightIce, 126, 83, 80, 25, 96, 24, 174, 70)
	m.poly(printRed, 86, 34, 80, 25, 96, 24, 110, 32)
	m.poly(flightIce, 48, 100, 41, 73, 52, 73, 76, 91)
	m.poly(printRed, 44, 84, 41, 73, 52, 73, 62, 80)
	m.poly(flightInk, 41, 110, 167, 51, 196, 46, 209, 51, 204, 62, 165, 86, 74, 109)
	m.poly(printIvory, 41, 108, 165, 49, 192, 44, 207, 49, 162, 73, 68, 106)
	m.line(printRed, 10, 74, 101, 198, 55)
	m.poly(flightInk, 180, 48, 192, 44, 204, 48, 190, 53)
	for i := range 8 {
		m.oval(flightInk, 96+float64(i*10), 88-float64(i*4), 3, 3)
	}
	m.poly(flightIce, 119, 91, 159, 76, 113, 155, 90, 165)
	m.poly(printIvory, 119, 91, 147, 81, 103, 156, 90, 165)
	m.poly(printRed, 96, 150, 123, 139, 113, 155, 90, 165)
	for _, v := range [][2]float64{{121, 45}, {168, 97}} {
		x, y := v[0], v[1]
		m.line(flightInk, 25, x-23, y+9, x+3, y)
		m.line(printRed, 17, x-21, y+6, x+3, y-3)
		m.line(flightInk, 6, x-5, y-19, x+12, y+19)
		m.oval(flightAmber, x+6, y-2, 6, 6)
	}
}

func cocoaPrint(m nightFlight) {
	bean := col{94, 37, 35}
	m.box(printSea, 0, 0, 256, 192)
	for _, x := range []float64{32, 76, 165, 219} {
		m.star(x, 20+math.Mod(x, 47), 6, printIvory)
	}
	for i := range 7 {
		for j := range 21 {
			c := []col{printRed, {237, 116, 95}, printIvory}[(i%2)+(j%2)]
			m.box(c, float64(j*13), 120+float64(i*11), 13, 11)
		}
	}
	m.oval(bean, 123, 146, 97, 23)
	m.oval(printIvory, 123, 141, 96, 21)
	m.oval(printMint, 122, 141, 83, 15)
	m.oval(printRed, 56, 99, 27, 27)
	m.oval(printSea, 56, 99, 17, 17)
	m.box(printRed, 62, 76, 110, 39)
	m.oval(printRed, 117, 111, 55, 35)
	m.oval(printIvory, 117, 76, 55, 18)
	m.oval(bean, 117, 77, 48, 13)
	for _, x := range []float64{93, 117, 141} {
		m.line(printMint, 6, x, 55, x-6, 48, x-6, 42, x+5, 34, x+3, 27)
		m.oval(printIvory, x, 76, 9, 6)
	}
	for _, x := range []float64{88, 138} {
		m.line(bean, 6, x-8, 102, x-4, 106, x+4, 106, x+8, 102)
		m.oval(col{253, 147, 117}, x, 113, 7, 3)
	}
	m.line(printIvory, 5, 107, 111, 112, 115, 117, 115, 121, 111)
	for _, v := range [][2]float64{{183, 124}, {181, 96}, {154, 131}} {
		x, y := v[0], v[1]
		m.oval(bean, x, y, 31, 20)
		m.oval(flightAmber, x, y-4, 29, 18)
		m.line(printIvory, 4, x-18, y+1, x-11, y-9, x, y, x+10, y-10, x+16, y-6)
		for _, d := range [][2]float64{{-16, -12}, {4, 6}, {0, -14}, {17, 0}, {-11, 5}} {
			m.oval(bean, x+d[0], y+d[1], 3, 3)
		}
	}
}

func vinylPrint(m nightFlight) {
	m.box(flightAmber, 0, 0, 256, 192)
	m.poly(printRed, 0, 0, 144, 0, 256, 108, 256, 192, 168, 192, 0, 97)
	m.poly(printSea, 0, 13, 93, 107, 256, 15, 256, 48, 94, 154, 0, 72)
	for i := range 5 {
		x := float64(17*i + 157)
		m.line(printIvory, 5, x+43, 57, x-50, 172)
	}
	m.oval(flightInk, 101, 97, 71, 71)
	for r := 29.; r < 71; r += 6 {
		m.im.EllipseOutline(202-2*r, 194-2*r, 202+2*r, 194+2*r, col{83, 68, 124}, 2)
	}
	m.poly(col{129, 138, 173}, 39, 76, 51, 54, 155, 132, 130, 155)
	m.oval(flightInk, 101, 97, 30, 30)
	m.oval(flightAmber, 101, 97, 26, 26)
	m.oval(printRed, 101, 97, 17, 17)
	m.oval(flightInk, 101, 97, 6, 6)
	m.oval(flightInk, 207, 49, 20, 20)
	m.oval(printMint, 207, 49, 16, 16)
	m.oval(printSea, 207, 49, 10, 10)
	m.line(flightInk, 26, 207, 47, 209, 109, 148, 137)
	m.line(printIvory, 13, 206, 46, 207, 107, 148, 133)
	m.line(flightInk, 35, 134, 140, 159, 128)
	m.line(printMint, 24, 132, 137, 157, 125)
	m.line(flightInk, 6, 139, 133, 145, 130)
	for _, v := range [][2]float64{{29, 27}, {48, 142}, {170, 48}, {31, 119}} {
		m.star(v[0], v[1], 10, printIvory)
	}
}
