package main

import (
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

// The water tower stands in the north-east corner, outside the road loop, modelled on a real multi-column elevated
// tank: a double-ellipsoidal bowl on a riser pipe and four braced legs, a balcony with a handrail round the bowl's
// foot, an overflow pipe down one side, a caged ladder, a roof vent and hatch. It sits 480 units up, so from the
// balcony the whole loop, the park and the house roofs are in view: the map's sniper's perch, with a crossbow and
// its bolts waiting there.
//
// What you see is one studio model (no leafs; the map is nearly out of them) and what you touch is a set of
// invisible func_wall boxes, plus the ladder's climbing volume.

const (
	texTankSign = "TANKSIGN"

	wtX, wtY  = 1700.0, 1240.0 // the tower's centre
	wtLeg     = 150.0          // the legs stand at +-wtLeg from the centre
	wtDeck    = 168.0          // the balcony reaches +-wtDeck
	wtDeckTop = 480.0
	wtBowl    = 560.0 // the bowl's lowest point (the riser enters it here)
	wtLadderY = -wtDeck - 3
)

// ringHull is a convex solid: an n-sided ring of radius r0 at z0 and (for r1 > 0) r1 at z1; with r1 = 0 a point at z1.
func (g *gen) ringHull(cx, cy, r0, r1, z0, z1 float64, n int, tex string) string {
	var pts []mapkit.V3
	for k := range n {
		a := 2 * math.Pi * float64(k) / float64(n)
		pts = append(pts, mapkit.V3{cx + r0*math.Cos(a), cy + r0*math.Sin(a), z0})
		if r1 > 0 {
			pts = append(pts, mapkit.V3{cx + r1*math.Cos(a), cy + r1*math.Sin(a), z1})
		}
	}
	if r1 <= 0 {
		pts = append(pts, mapkit.V3{cx, cy, z1})
	}
	return g.Hull(pts, tex, "")
}

// revolve turns a profile of (radius, z) points about the z axis in n steps.
func (m *smMesh) revolve(prof [][2]float64, n, base int) {
	for i := range n {
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		am := (a0 + a1) / 2
		at := func(p [2]float64, a float64) mapkit.V3 {
			return mapkit.V3{p[0] * math.Cos(a), p[0] * math.Sin(a), p[1]}
		}
		for j := 0; j+1 < len(prof); j++ {
			p, q := prof[j], prof[j+1]
			nn := mapkit.V3{(q[1] - p[1]) * math.Cos(am), (q[1] - p[1]) * math.Sin(am), -(q[0] - p[0])}.Unit()
			m.quad(at(p, a0), at(p, a1), at(q, a1), at(q, a0), nn, base)
		}
	}
}

// railRun is a handrail with its toe board and posts from (x0, y0) to (x1, y1) on the balcony.
func (m *smMesh) railRun(x0, y0, x1, y1 float64) {
	a, b := mapkit.V3{x0, y0, wtDeckTop}, mapkit.V3{x1, y1, wtDeckTop}
	for _, h := range []float64{4, 22, 42} {
		w := 3.0
		if h == 4 {
			w = 6
		}
		m.rod(a.Add(mapkit.V3{0, 0, h}), b.Add(mapkit.V3{0, 0, h}), w, sbGrey)
	}
	n := int(math.Max(1, math.Round(math.Hypot(x1-x0, y1-y0)/48)))
	for i := 0; i <= n; i++ {
		k := float64(i) / float64(n)
		p := mapkit.V3{x0 + (x1-x0)*k, y0 + (y1-y0)*k, wtDeckTop}
		m.rod(p, p.Add(mapkit.V3{0, 0, 42}), 3.5, sbGrey)
	}
}

// buildWaterTower is the tower, centred on the origin, its feet at z = 0.
func buildWaterTower(m *smMesh) {
	v := func(x, y, z float64) mapkit.V3 { return mapkit.V3{x, y, z} }
	corners := [][2]float64{{-wtLeg, -wtLeg}, {wtLeg, -wtLeg}, {wtLeg, wtLeg}, {-wtLeg, wtLeg}}
	// the legs on their footings, the rings of struts and the X braces between them
	for _, c := range corners {
		m.sbox(c[0]-16, c[0]+16, c[1]-16, c[1]+16, 0, 8, sbWhite)
		m.rod(v(c[0], c[1], 8), v(c[0], c[1], wtDeckTop-8), 18, sbGrey)
	}
	m.piece()
	zs := []float64{8, 160, 320, wtDeckTop - 8}
	for i, z := range zs {
		for k, c := range corners {
			d := corners[(k+1)%4]
			if i > 0 && i < 3 {
				m.rod(v(c[0], c[1], z), v(d[0], d[1], z), 6, sbGrey)
			}
			if i < 3 {
				m.rod(v(c[0], c[1], z), v(d[0], d[1], zs[i+1]), 3, sbGrey)
				m.rod(v(c[0], c[1], zs[i+1]), v(d[0], d[1], z), 3, sbGrey)
			}
		}
	}
	m.piece()
	// the balcony: grating deck, rails (open above the ladder) and the four struts up to the bowl
	m.sbox(-wtDeck, wtDeck, -wtDeck, wtDeck, wtDeckTop-8, wtDeckTop, sbGrey)
	m.piece()
	const e = wtDeck - 4
	m.railRun(-e, -e, -34, -e)
	m.railRun(34, -e, e, -e)
	m.railRun(e, -e, e, e)
	m.railRun(e, e, -e, e)
	m.railRun(-e, e, -e, -e)
	m.piece()
	for _, c := range corners {
		m.rod(v(c[0], c[1], wtDeckTop), v(c[0]*0.5, c[1]*0.5, wtBowl+6), 7, sbGrey)
	}
	// the riser pipe (with its base flange) and the bowl: a double-ellipsoid, a blue band round its middle
	m.revolve([][2]float64{{38, 0}, {38, 14}, {26, 14}, {26, wtBowl}}, 12, sbGrey)
	m.piece()
	m.revolve([][2]float64{{26, wtBowl}, {52, wtBowl + 2}, {88, wtBowl + 16}, {112, wtBowl + 42}, {122, wtBowl + 74}}, 16, sbTank)
	m.revolve([][2]float64{{122, wtBowl + 74}, {124, wtBowl + 100}}, 16, sbStripe)
	m.revolve([][2]float64{{124, wtBowl + 100}, {120, wtBowl + 134}, {104, wtBowl + 162}, {74, wtBowl + 184}, {36, wtBowl + 197}, {0, wtBowl + 202}}, 16, sbTank)
	m.piece()
	top := wtBowl + 202
	m.revolve([][2]float64{{7, top}, {7, top + 20}, {17, top + 20}, {17, top + 23}, {0, top + 31}}, 8, sbGrey) // the vent
	m.sbox(40, 56, -8, 8, top-17, top-12, sbGrey)                                                              // the roof hatch
	m.sbox(-2, 2, -2, 2, top+31, top+46, sbRed)                                                                // the aircraft light
	// the overflow pipe: out of the bowl, down the east side to a splash pad
	m.rod(v(108, 0, wtBowl+46), v(wtDeck+9, 0, wtBowl+46), 7, sbGrey)
	m.rod(v(wtDeck+9, 0, wtBowl+49), v(wtDeck+9, 0, 6), 7, sbGrey)
	m.sbox(wtDeck-24, wtDeck+44, -22, 22, 0, 4, sbWhite)
	m.piece()
	// the ladder up the south side, and its safety cage
	for _, x := range []float64{-9, 9} {
		m.rod(v(x, wtLadderY, 4), v(x, wtLadderY, wtDeckTop+36), 3, sbGrey)
	}
	for z := 14.0; z < wtDeckTop+30; z += 12 {
		m.rod(v(-9, wtLadderY, z), v(9, wtLadderY, z), 2.4, sbGrey)
	}
	m.piece()
	hoop := func(z float64) {
		const n = 6
		for i := range n {
			a0, a1 := math.Pi*float64(i)/n, math.Pi*float64(i+1)/n
			m.rod(v(22*math.Cos(a0), wtLadderY-22*math.Sin(a0), z), v(22*math.Cos(a1), wtLadderY-22*math.Sin(a1), z), 2, sbGrey)
		}
	}
	for z := 170.0; z <= wtDeckTop+30; z += 40 {
		hoop(z)
	}
	for _, a := range []float64{0, math.Pi / 2, math.Pi} {
		m.rod(v(22*math.Cos(a), wtLadderY-22*math.Sin(a), 170), v(22*math.Cos(a), wtLadderY-22*math.Sin(a), wtDeckTop+30), 2, sbGrey)
	}
	m.piece()
}

func writeWaterTowerModel(valve string) error {
	m := newProp("s")
	buildWaterTower(m)
	m.piece()
	zero := []mapkit.V3{{}, {}}
	mdl := &mapkit.StudioModel{Name: "watertower.mdl", FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: suburbTexture(), Parts: m.parts}
	return mdl.WriteMDL(filepath.Join(valve, "models", "justincon_2026", "watertower.mdl"))
}

func (g *gen) waterTower() {
	const cx, cy = wtX, wtY
	g.point("env_sprite", cx, cy, 0, "model", "models/justincon_2026/watertower.mdl", "spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	// the invisible solids: legs, balcony, rails, riser, bowl and the ladder's backing
	var solid []string
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			lx, ly := cx+sx*wtLeg, cy+sy*wtLeg
			solid = append(solid, g.box(lx-9, ly-9, 0, lx+9, ly+9, wtDeckTop-8, texMetal))
		}
	}
	const rail = 40.0
	solid = append(solid,
		g.box(cx-wtDeck, cy-wtDeck, wtDeckTop-8, cx+wtDeck, cy+wtDeck, wtDeckTop, texMetal),
		g.box(cx-wtDeck, cy-wtDeck, wtDeckTop, cx-34, cy-wtDeck+4, wtDeckTop+rail, texMetal),
		g.box(cx+34, cy-wtDeck, wtDeckTop, cx+wtDeck, cy-wtDeck+4, wtDeckTop+rail, texMetal),
		g.box(cx-wtDeck, cy+wtDeck-4, wtDeckTop, cx+wtDeck, cy+wtDeck, wtDeckTop+rail, texMetal),
		g.box(cx-wtDeck, cy-wtDeck+4, wtDeckTop, cx-wtDeck+4, cy+wtDeck-4, wtDeckTop+rail, texMetal),
		g.box(cx+wtDeck-4, cy-wtDeck+4, wtDeckTop, cx+wtDeck, cy+wtDeck-4, wtDeckTop+rail, texMetal),
		g.ringHull(cx, cy, 26, 26, 0, wtBowl, 8, texMetal),
		g.ringHull(cx, cy, 112, 112, wtBowl, wtBowl+190, 10, texMetal),
		g.box(cx-24, cy-wtDeck-10, 0, cx+24, cy-wtDeck, wtDeckTop, texMetal),
	)
	g.bent("func_wall", solid, "rendermode", 2, "renderamt", 0)
	g.bent("func_ladder", []string{g.box(cx-20, cy-wtDeck-20, 0, cx+20, cy-wtDeck-10, wtDeckTop+8, "AAATRIGGER")})
	for _, f := range []string{"n", "e", "w"} { // the name on three sides of the blue band (the ladder is on the south)
		var x0, y0, x1, y1 float64
		switch f {
		case "n":
			x0, y0, x1, y1 = cx-40, cy+122, cx+40, cy+130
		case "e":
			x0, y0, x1, y1 = cx+122, cy-40, cx+130, cy+40
		case "w":
			x0, y0, x1, y1 = cx-130, cy-40, cx-122, cy+40
		}
		g.decor = append(g.decor, g.sign(texTankSign, x0, y0, wtBowl+72, x1, y1, wtBowl+102, f))
	}
	// the sniper's kit
	g.item("weapon_crossbow", cx+135, cy+135, wtDeckTop+10)
	g.item("ammo_crossbow", cx-135, cy+135, wtDeckTop+10)
	g.item("ammo_crossbow", cx+135, cy-135, wtDeckTop+10)
	g.item("ammo_crossbow", cx-135, cy-135, wtDeckTop+10)
}

func init() {
	register(feature{
		name: "water tower",
		textures: func(add func(string, tx.Draw)) {
			add(texTankSign, smallSign("JUSTINCON", col{35, 75, 155}, col{245, 245, 250}, 8))
		},
		models: writeWaterTowerModel,
		build:  (*gen).waterTower,
		views: []mapkit.View{
			view("waterTower", 1250, 760, 330, 1700, 1240, 420),
			view("towerDeck", 1620, 1120, 540, 1000, 500, 200),
			view("towerLadder", 1700, 1000, 120, 1700, 1070, 260),
			view("towerBowl", 1700, 1000, 560, 1700, 1240, 680),
		},
	})
}
