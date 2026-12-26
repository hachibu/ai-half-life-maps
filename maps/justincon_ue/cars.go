package main

import (
	"math"

	"halflifemaps/tools/mapkit"
)

// car is a parked car centred at (x, y), its length along x (alongX) or y. The body, cabin and wheels are solid
// (players use cars as cover); lights, bumpers, plate and mirrors are decoration.
//
// In the car's own frame u runs along its length (front at +u), v across it, z up.
func (g *gen) car(x, y float64, paint string, alongX bool) {
	defer g.breakable(len(g.w), len(g.decor))
	at := func(u, v, z float64) mapkit.V3 {
		if alongX {
			return mapkit.V3{x + u, y + v, z}
		}
		return mapkit.V3{x + v, y + u, z}
	}
	box := func(u0, v0, z0, u1, v1, z1 float64, tex string, dest *[]string) {
		a, b := at(u0, v0, z0), at(u1, v1, z1)
		*dest = append(*dest, g.box(min(a[0], b[0]), min(a[1], b[1]), z0, max(a[0], b[0]), max(a[1], b[1]), z1, tex))
	}
	// lower body: chamfered corners in plan, the hood lower than the trunk
	var body []mapkit.V3
	for _, c := range []struct{ u, v, top float64 }{{100, 32, 38}, {90, 42, 42}, {-90, 42, 46}, {-100, 32, 44}} {
		for _, sv := range []float64{-1, 1} {
			body = append(body, at(c.u, sv*c.v, 14), at(c.u, sv*c.v, c.top))
		}
	}
	g.w = append(g.w, g.Hull(body, paint, texSnow))
	// cabin: raked windshield and rear window, narrower at the roof
	var cab []mapkit.V3
	for _, c := range []struct{ u0, u1, v, z float64 }{{-66, 48, 36, 43}, {-44, 18, 30, 80}} {
		for _, u := range []float64{c.u0, c.u1} {
			for _, sv := range []float64{-1, 1} {
				cab = append(cab, at(u, sv*c.v, c.z))
			}
		}
	}
	g.w = append(g.w, g.Hull(cab, texCarglass, ""))
	var roofCap []mapkit.V3 // painted roof with snow on it
	for _, u := range []float64{-43, 17} {
		for _, sv := range []float64{-1, 1} {
			roofCap = append(roofCap, at(u, sv*29, 79), at(u, sv*28, 84))
		}
	}
	g.w = append(g.w, g.Hull(roofCap, paint, texSnow))
	// round wheels (ten-sided), flush with the body's sides
	for _, wu := range []float64{-62, 62} {
		for _, sv := range []float64{-1, 1} {
			var wh []mapkit.V3
			for k := range 10 {
				a := 2 * math.Pi * (float64(k) + 0.5) / 10
				for _, v := range []float64{31, 43} {
					wh = append(wh, at(wu+13*math.Cos(a), sv*v, 13+13*math.Sin(a)))
				}
			}
			g.w = append(g.w, g.Hull(wh, texTire, ""))
		}
	}
	// bumpers, lights, plate, mirrors
	box(98, -36, 16, 104, 36, 24, texTire, &g.decor)
	box(-104, -36, 18, -98, 36, 26, texTire, &g.decor)
	for _, sv := range []float64{-1, 1} {
		box(99, sv*18, 30, 101, sv*30, 36, texCarlamp, &g.decor)
		box(-101, sv*18, 34, -99, sv*30, 40, texCartail, &g.decor)
		box(42, sv*37, 46, 45, sv*42, 50, texTire, &g.decor) // mirror on the windshield pillar
	}
	box(-101, -8, 27, -99, 8, 33, texCarplate, &g.decor)
}

// minivan is an early-1990s family minivan parked at (x, y), modelled on the second-generation (1991-95) vans:
// a short rounded nose that runs into a steeply raked windshield, a long low roof, flush glass with blacked-out
// pillars, one sliding door on the passenger (right) side, two-tone paint with grey lower body and bumpers,
// wraparound headlamps with amber corners, tall tail lamps beside the liftgate, a roof rack and alloy wheels.
// No badges. Same frame and solidity rules as the other cars: body, glass, roof and wheels solid, trim decoration.
func (g *gen) minivan(x, y float64, paint string, alongX bool) {
	defer g.breakable(len(g.w), len(g.decor))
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
	side := func(sv, v0, v1 float64) (float64, float64) { return min(sv*v0, sv*v1), max(sv*v0, sv*v1) }
	hull := func(pts [][3]float64, tex, top string) {
		var vs []mapkit.V3
		for _, p := range pts {
			for _, sv := range []float64{-1, 1} {
				vs = append(vs, at(p[0], sv*p[1], p[2]))
			}
		}
		g.w = append(g.w, g.Hull(vs, tex, top))
	}
	// lower body: rounded nose rising to the windshield base, near-vertical tail
	hull([][3]float64{
		{97, 26, 15},
		{97, 26, 31},
		{94, 33, 14},
		{93, 33, 36},
		{87, 37, 14},
		{84, 37, 41},
		{52, 38, 47},
		{-93, 38, 14},
		{-93, 38, 47},
		{-97, 32, 15},
		{-97, 32, 47},
	}, paint, texSnow)
	// greenhouse: raked windshield, long roof, slightly sloped liftgate glass; tumblehome to the roof
	hull([][3]float64{{52, 36, 46}, {16, 33, 79}, {-85, 33, 79}, {-93, 36, 46}}, texCarglass, "")
	hull([][3]float64{{15, 31, 78}, {14, 30, 83}, {-84, 31, 78}, {-83, 30, 83}}, paint, texSnow) // painted roof, snow on top
	black := texTire
	for _, sv := range []float64{-1, 1} {
		g0, g1 := side(sv, 33.5, 37.5)
		for _, p := range [][2]float64{{12, 17}, {-40, -36}} { // flush-glass look: B and C pillars blacked out
			box(p[0], g0, 47, p[1], g1, 79, black)
		}
		box(-93, g0, 47, -86, g1, 79, paint) // D pillar in body colour
		s0, s1 := side(sv, 38, 39)
		box(48, s0, 18, 49, s1, 46, black) // front door's leading edge
		box(14, s0, 18, 15, s1, 46, black) // front door's trailing edge (at the B pillar)
		if sv < 0 {                        // the one sliding door, passenger side
			box(-58, s0, 18, -57, s1, 46, black)
			box(-56, s0, 44, -16, s1, 45, black) // its track, under the window
		}
		c0, c1 := side(sv, 37.5, 40)
		box(-93, c0, 14, 86, c1, 30, texCarsilver) // two-tone: grey lower body
		p0, p1 := side(sv, 39.8, 40.2)
		box(-93, p0, 30, 86, p1, 31, texCartail) // pinstripe on the colour break
		r0, r1 := side(sv, 23, 26)
		box(-78, r0, 83, 8, r1, 86, black) // roof rails
		h0, h1 := side(sv, 14, 30)
		box(96, h0, 31, 97.5, h1, 37, texCarlamp) // wraparound headlamps: the front ...
		w0, w1 := side(sv, 36, 37.6)
		box(84, w0, 31, 91, w1, 37, texCaramber) // ... and the amber corner round the side
		l0, l1 := side(sv, 27, 35)
		box(-98, l0, 33, -97, l1, 70, texCartail) // tall tail lamps beside the liftgate
		m0, m1 := side(sv, 37, 44)
		box(46, m0, 48, 50, m1, 54, black) // mirror
	}
	for _, u := range []float64{-60, -12} {
		box(u-1.5, -26, 86, u+1.5, 26, 88, black) // roof-rack crossbars
	}
	box(96.5, -12, 30, 97.5, 12, 38, black) // grille between the lamps
	for _, z := range []float64{32.5, 35.5} {
		box(97.5, -12, z, 98, 12, z+0.8, texCarsilver)
	}
	box(95, -38, 12, 102, 38, 25, texCarsilver)   // grey front bumper
	box(-103, -38, 12, -96, 38, 25, texCarsilver) // grey rear bumper
	box(-98, -8, 40, -97.5, 8, 46, texCarplate)   // plate on the liftgate
	box(-97.6, -20, 47, -97.2, 20, 48, black)     // liftgate glass seal
	for _, wu := range []float64{-60, 58} {
		for _, sv := range []float64{-1, 1} {
			var wh, rim []mapkit.V3
			for k := range 10 {
				a := 2 * math.Pi * (float64(k) + 0.5) / 10
				for _, v := range []float64{31, 40} {
					wh = append(wh, at(wu+14*math.Cos(a), sv*v, 14+14*math.Sin(a)))
				}
				for _, v := range []float64{40, 40.8} {
					rim = append(rim, at(wu+9*math.Cos(a), sv*v, 14+9*math.Sin(a)))
				}
			}
			g.w = append(g.w, g.Hull(wh, texTire, ""))
			g.decor = append(g.decor, g.Hull(rim, texCarsilver, "")) // alloy wheel face
		}
	}
}

// breakable turns everything added to the world and the decoration since w0 and d0 (one car) into a single
// func_breakable: shoot it enough and it bursts into metal and glass gibs with a small explosion. The trim rides
// along, so nothing is left floating.
func (g *gen) breakable(w0, d0 int) {
	g.breakableAs(w0, d0, "material", 2, "health", 300, "explodemagnitude", 60, "gibmodel", "models/metalplategibs.mdl")
}

// breakableAs moves the brushes added since w0 (world) and d0 (decoration) into one func_breakable with the
// given keys.
func (g *gen) breakableAs(w0, d0 int, kv ...any) {
	parts := append(append([]string{}, g.w[w0:]...), g.decor[d0:]...)
	g.w, g.decor = g.w[:w0], g.decor[:d0]
	g.bent("func_breakable", parts, kv...)
}
