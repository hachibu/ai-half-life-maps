package main

import (
	"math"

	"halflifemaps/tools/mapkit"
)

func (g *gen) planeEngine(sy float64) {
	// engine nacelle under the wing and a propeller disc in front
	ey := sy * 230
	var nac []mapkit.V3
	for k := range 8 {
		a := 2 * math.Pi * float64(k) / 8
		for _, x := range []float64{-40, 160} {
			r := 22.0
			if x < 0 {
				r = 14
			}
			nac = append(nac, mapkit.V3{x, ey + r*math.Cos(a), plZ1 - 6 + r*math.Sin(a)})
		}
	}
	g.decor = append(g.decor, g.Hull(nac, texPlaneSkin, ""))
	// Three swept blades leave actual sky between them. The animated highlight runs across
	// their faces and the small central spinner, instead of painting an opaque disc over the wing.
	const hubZ = plZ1 - 6
	for blade := range 3 {
		a := 2 * math.Pi * float64(blade) / 3
		section := func(r, t float64) mapkit.V2 {
			return mapkit.V2{ey + r*math.Cos(a) - t*math.Sin(a), hubZ + r*math.Sin(a) + t*math.Cos(a)}
		}
		profile := []mapkit.V2{section(9, -4), section(40, -7), section(57, -1), section(61, 7), section(52, 9), section(15, 8)}
		var bladePts []mapkit.V3
		for _, p := range profile {
			bladePts = append(bladePts, mapkit.V3{162, p[0], p[1]}, mapkit.V3{166, p[0], p[1]})
		}
		var faces []mapkit.Face
		for _, p := range mapkit.HullPlanes(bladePts) {
			t := mapkit.T(texTire)
			if math.Abs(p.N[0]) > .99 {
				t = mapkit.T(texProp).WithAxes(mapkit.V3{0, 1, 0}, mapkit.V3{0, 0, -1}).WithScale(2, 2).WithOU(-(ey - 64) / 2).WithOV((hubZ + 64) / 2)
			}
			faces = append(faces, mapkit.Face{N: p.N, D: p.D, Tex: t})
		}
		g.decor = append(g.decor, g.Brush(faces))
	}
	var spinner []mapkit.V3
	for k := range 8 {
		a := math.Pi * float64(k) / 4
		spinner = append(spinner, mapkit.V3{160, ey + 14*math.Cos(a), hubZ + 14*math.Sin(a)}, mapkit.V3{182, ey + 3*math.Cos(a), hubZ + 3*math.Sin(a)})
	}
	g.decor = append(g.decor, g.Hull(spinner, texPlaneTail, ""))
}

// The transport has a constant cabin section with smaller sections lofted at each end.
// Dimensions are relative to the fuselage centerline. Opposite quarters mirror each other.
var fuselageSection = []mapkit.V2{{80, 0}, {80, 24}, {72, 46}, {54, 66}, {28, 76}, {0, 76}}

func fuselageWidth(z float64) float64 {
	z = math.Abs(z - planeAlt)
	for i := 1; i < len(fuselageSection); i++ {
		a, b := fuselageSection[i-1], fuselageSection[i]
		if z <= b[1] {
			return a[0] + (b[0]-a[0])*(z-a[1])/(b[1]-a[1])
		}
	}
	return 0
}

func aircraftRing(x, width, height, center float64) []mapkit.V3 {
	var pts []mapkit.V3
	for _, p := range fuselageSection {
		for _, sy := range []float64{-1, 1} {
			for _, sz := range []float64{-1, 1} {
				pts = append(pts, mapkit.V3{x, math.Round(sy * width * p[0] / 80), math.Round(center + sz*height*p[1]/76)})
			}
		}
	}
	return pts
}

func (g *gen) planeCabin() {
	// A flat walking surface inside, with a curved cap on the aircraft's belly and crown.
	for _, dir := range []float64{-1, 1} {
		var pts []mapkit.V3
		for _, x := range []float64{plX0, plX1} {
			for _, dz := range []float64{52, 66, 76} {
				z := planeAlt + dir*dz
				w := fuselageWidth(z)
				pts = append(pts, mapkit.V3{x, -w, z}, mapkit.V3{x, w, z})
			}
		}
		var faces []mapkit.Face
		for _, p := range mapkit.HullPlanes(pts) {
			texture := texPlaneSkin
			if dir < 0 {
				texture = texPlaneBelly
			}
			if dir*p.N[2] < -0.99 {
				texture = texPlaneWall
				if dir < 0 {
					texture = texPlaneFloor
				}
			}
			faces = append(faces, mapkit.Face{N: p.N, D: p.D, Tex: mapkit.T(texture)})
		}
		g.w = append(g.w, g.Brush(faces))
	}
	openings := [][4]float64{{plDoorX0, plDoorX1, plZ0, plZ0 + 92}}
	for x := plX0 + 40; x < plX1-30; x += 60 {
		if x+24 <= plDoorX0-10 || x >= plDoorX1+10 {
			openings = append(openings, [4]float64{x, x + 24, plZ0 + 50, plZ0 + 74})
		}
	}
	for _, sy := range []float64{-1, 1} {
		g.w = append(g.w, wall(plX0, plX1, plZ0, plZ1, openings, func(x0, x1, z0, z1 float64) string {
			var pts []mapkit.V3
			for _, x := range []float64{x0, x1} {
				pts = append(pts, mapkit.V3{x, sy * plY, z0}, mapkit.V3{x, sy * plY, z1})
				for _, z := range []float64{z0, z1, planeAlt - 46, planeAlt - 24, planeAlt + 24, planeAlt + 46} {
					if z >= z0 && z <= z1 {
						pts = append(pts, mapkit.V3{x, sy * fuselageWidth(z), z})
					}
				}
			}
			var faces []mapkit.Face
			for _, p := range mapkit.HullPlanes(pts) {
				t := mapkit.T(texPlaneSkin)
				if p.N[1]*sy < -0.99 {
					t = mapkit.T(texPlaneWall)
				}
				if p.N[1]*sy > 0.65 {
					t = mapkit.T(texPlaneSide).WithAxes(mapkit.V3{sy, 0, 0}, mapkit.V3{0, 0, -1}).WithScale(1, 1).WithOV(plZ1)
				}
				faces = append(faces, mapkit.Face{N: p.N, D: p.D, Tex: t})
			}
			return g.Brush(faces)
		})...)
	}
}

const (
	texPlaneBelly      = "AIR_BELLY"
	texPlaneSide       = "AIR_SIDE"
	texPlaneTail       = "AIR_RUDDER"
	texPlaneWindshield = "AIR_COCKPIT"
)

// The cockpit closes the front end of the cabin. At the back, a raised tail spine
// clears the full-width cargo opening above the lowered ramp.
func (g *gen) planeOutside() {
	type station struct{ x, w, h, center float64 }
	for _, stations := range [][]station{
		{{300, 80, 76, planeAlt}, {334, 79, 75, planeAlt}, {399, 64, 54, planeAlt - 9}, {450, 39, 32, planeAlt - 15}, {470, 10, 11, planeAlt - 15}},
		{{-300, 80, 76, planeAlt}, {-362, 70, 65, planeAlt + 5}, {-445, 42, 42, planeAlt + 21}, {-535, 12, 17, planeAlt + 43}, {-560, 4, 7, planeAlt + 48}},
	} {
		for i := 1; i < len(stations); i++ {
			a, b := stations[i-1], stations[i]
			ring := aircraftRing
			if a.x < 0 {
				ring = cargoTailRing
			}
			pts := append(ring(a.x, a.w, a.h, a.center), ring(b.x, b.w, b.h, b.center)...)
			var faces []mapkit.Face
			for _, p := range mapkit.HullPlanes(pts) {
				t := texPlaneSkin
				if p.N[2] < -0.45 {
					t = texPlaneBelly
				}
				if a.x == 334 && p.N[2] > 0.14 && p.N[2] < 0.92 {
					t = texPlaneWindshield
				}
				if p.N[0]*a.x < -math.Abs(a.x)*0.999 && i == 1 {
					t = texPlaneWall
				}
				faces = append(faces, mapkit.Face{N: p.N, D: p.D, Tex: mapkit.T(t)})
			}
			g.decor = append(g.decor, g.Brush(faces))
		}
	}
	g.cargoRamp()
	for _, sy := range []float64{-1, 1} {
		root := wingSection(sy*48, 164, -87, plZ1-4)
		knee := wingSection(sy*345, 110, -87, plZ1+5)
		tip := wingSection(sy*570, 40, -83, plZ1+20)
		end := wingSection(sy*610, 7, -60, plZ1+24)
		g.decor = append(g.decor, g.Hull(append(root, knee...), texPlaneBelly, texPlaneSkin),
			g.Hull(append(knee, tip...), texPlaneBelly, texPlaneSkin), g.Hull(append(tip, end...), texPlaneTail, ""))
		tailRoot := wingSection(sy*10, -383, -501, plZ1+5)
		tailTip := wingSection(sy*198, -480, -523, plZ1+18)
		g.decor = append(g.decor, g.Hull(append(tailRoot, tailTip...), texPlaneBelly, texPlaneSkin))
		g.planeEngine(sy)
	}
	fin := func(leading, trailing, z, width float64) []mapkit.V3 {
		return []mapkit.V3{{leading, 0, z}, {leading - 12, -width, z}, {trailing, -2, z}, {trailing, 2, z}, {leading - 12, width, z}}
	}
	base := fin(-365, -535, plZ1, 7)
	band := fin(-461, -532, plZ1+106, 5)
	topFin := fin(-499, -535, plZ1+148, 3)
	g.decor = append(g.decor, g.Hull(append(base, band...), texPlaneSkin, ""), g.Hull(append(band, topFin...), texPlaneTail, ""))
}

// A thicker rounded leading edge and a thin trailing edge make the wings read as airfoils in profile.
func wingSection(y, leading, trailing, z float64) []mapkit.V3 {
	chord := leading - trailing
	height := chord / 11
	return []mapkit.V3{
		{leading, y, z},
		{leading - .15*chord, y, z + height*.55},
		{leading - .48*chord, y, z + height*.5},
		{trailing, y, z},
		{leading - .33*chord, y, z - height*.45},
		{leading - .10*chord, y, z - height*.4},
	}
}
