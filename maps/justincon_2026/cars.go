package main

import (
	"math"

	"halflifemaps/tools/mapkit"
)

// minivan is a 1990s one-box minivan parked at (x, y): short sloping nose, a long glass cabin with painted
// pillars, a sliding-door seam, grey lower cladding, roof rails and tall tail lights. Same frame and solidity
// rules as car.
func (g *gen) minivan(x, y float64, paint string, alongX bool) {
	at := func(u, v, z float64) mapkit.V3 {
		if alongX {
			return mapkit.V3{x + u, y + v, z}
		}
		return mapkit.V3{x + v, y + u, z}
	}
	box := func(u0, v0, z0, u1, v1, z1 float64, tex string) {
		a, b := at(u0, v0, z0), at(u1, v1, z1)
		g.decor = append(g.decor, g.box(min(a[0], b[0]), min(a[1], b[1]), z0, max(a[0], b[0]), max(a[1], b[1]), z1, tex))
	}
	hull := func(pts [][3]float64, tex, top string) {
		var vs []mapkit.V3
		for _, p := range pts {
			for _, sv := range []float64{-1, 1} {
				vs = append(vs, at(p[0], sv*p[1], p[2]))
			}
		}
		g.w = append(g.w, g.Hull(vs, tex, top))
	}
	// lower body: the nose slopes up from the bumper to the windshield
	hull([][3]float64{{96, 30, 14}, {96, 30, 36}, {88, 38, 14}, {86, 38, 42}, {56, 39, 52}, {-92, 39, 14}, {-92, 39, 52}, {-97, 33, 14}, {-97, 33, 52}},
		paint, texSnow)
	// glass cabin: steep windshield, long flat roof, near-vertical back
	hull([][3]float64{{56, 37, 51}, {18, 34, 90}, {-84, 34, 90}, {-95, 36, 51}}, texCarglass, "")
	hull([][3]float64{{17, 32, 89}, {17, 31, 95}, {-83, 32, 89}, {-83, 31, 95}}, paint, texSnow) // painted roof, snow on top
	// pillars (A, B behind the front door, C at the sliding door's rear, D) in body colour, and the door seams
	for _, sv := range []float64{-1, 1} {
		o0, o1 := sv*34, sv*38
		for _, p := range [][2]float64{{14, 22}, {-24, -18}, {-62, -56}} {
			box(p[0], min(o0, o1), 52, p[1], max(o0, o1), 89, paint)
		}
		box(-95, min(o0, o1), 52, -88, max(o0, o1), 89, paint)
		s0, s1 := sv*39, sv*40
		box(-19, min(s0, s1), 18, -18, max(s0, s1), 52, texTire) // front door / sliding door seam
		box(-60, min(s0, s1), 18, -59, max(s0, s1), 52, texTire) // sliding door's rear edge
		box(-50, min(s0, s1), 47, -18, max(s0, s1), 48, texTire) // sliding-door track under the window
		c0, c1 := sv*38, sv*41
		box(-92, min(c0, c1), 14, 86, max(c0, c1), 24, texCarsilver) // grey lower cladding
		r0, r1 := sv*24, sv*27
		box(-80, min(r0, r1), 95, 12, max(r0, r1), 99, texTire) // roof rails
		box(97, sv*12, 26, 98, sv*30, 34, texCarlamp)           // wide headlights
		l0, l1 := sv*26, sv*34
		box(-98, min(l0, l1), 38, -97, max(l0, l1), 74, texCartail) // tall tail lights
		m0, m1 := sv*38, sv*44
		box(38, min(m0, m1), 52, 42, max(m0, m1), 57, texTire) // mirror
	}
	box(97, -12, 26, 98, 12, 34, texTire) // grille between the lights
	box(96, -38, 12, 103, 38, 22, texCarsilver)
	box(-104, -38, 12, -97, 38, 22, texCarsilver)
	box(-99, -8, 28, -98, 8, 34, texCarplate)
	for _, wu := range []float64{-60, 58} {
		for _, sv := range []float64{-1, 1} {
			var wh []mapkit.V3
			for k := range 10 {
				a := 2 * math.Pi * (float64(k) + 0.5) / 10
				for _, v := range []float64{31, 41} {
					wh = append(wh, at(wu+14*math.Cos(a), sv*v, 14+14*math.Sin(a)))
				}
			}
			g.w = append(g.w, g.Hull(wh, texTire, ""))
		}
	}
}
