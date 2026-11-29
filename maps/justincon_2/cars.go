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
