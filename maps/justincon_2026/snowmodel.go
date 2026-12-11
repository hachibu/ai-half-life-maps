package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

// Snowmen are studio models, not brushes: round brushes out in the open split the world's BSP into hundreds of
// leafs each, and the map is near its leaf limit. Each one stands inside an invisible func_breakable box; breaking
// the box (shoot it, crowbar it) throws clumps of snow (snowgib.mdl) and switches the model off.

// The snowman model's texture is 64 x 16 texels in bands: packed snow (32 shades, dark to bright), then coal,
// scarf, carrot and stick (8 shades each). The model's normals all point up, so shading is baked in: each vertex
// picks its shade from how its surface faces a light from the south-west, above.
const (
	smSnow, smCoal, smScarf, smCarrot, smStick = 0, 32, 40, 48, 56
)

var smLight = mapkit.V3{-0.4, -0.5, 0.77}.Unit()

func snowmanTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "snowman.bmp", W: 64, H: 16, Pix: make([]byte, 64*16)}
	band := func(base, n int, dark, bright [3]float64) {
		for i := range n {
			k := float64(i) / float64(n-1)
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	band(smSnow, 32, [3]float64{120, 135, 165}, [3]float64{250, 252, 255})
	band(smCoal, 8, [3]float64{12, 12, 14}, [3]float64{60, 60, 66})
	band(smScarf, 8, [3]float64{90, 10, 15}, [3]float64{220, 40, 45})
	band(smCarrot, 8, [3]float64{140, 60, 10}, [3]float64{250, 140, 40})
	band(smStick, 8, [3]float64{50, 32, 18}, [3]float64{120, 85, 50})
	for y := range 16 {
		for x := range 64 {
			t.Pix[y*64+x] = byte(x)
		}
	}
	return t
}

// smMesh collects double-sided triangles, one bodypart per piece (a bodypart holds at most 2048 vertices).
type smMesh struct {
	parts []mapkit.MDLPart
	cur   mapkit.MDLPart
	turn  func(mapkit.V3) mapkit.V3
}

// tri adds triangle a, b, c (both sides) in material band base, shaded by the face normal n.
func (m *smMesh) tri(a, b, c, n mapkit.V3, base int) {
	width := 8
	if base == smSnow {
		width = 32
	}
	k := 0.3 + 0.7*max(0, m.turn(n).Dot(smLight))
	s := base + int(math.Round(k*float64(width-1)))
	v := func(p mapkit.V3) mapkit.MDLVert { return mapkit.MDLVert{Pos: m.turn(p), S: s, T: 8} }
	m.cur = append(m.cur, mapkit.MDLStrip{v(a), v(b), v(c)}, mapkit.MDLStrip{v(a), v(c), v(b)})
}

func (m *smMesh) piece() {
	if len(m.cur) > 0 {
		m.parts = append(m.parts, m.cur)
		m.cur = nil
	}
}

// ball is a sphere at c, radius r, squashed a little where it sits (packed snow).
func (m *smMesh) ball(c mapkit.V3, r float64) {
	const segs, rings = 12, 8
	p := func(i, j int) mapkit.V3 {
		ph, th := math.Pi*float64(i)/rings, 2*math.Pi*float64(j)/segs
		z := r * math.Cos(ph)
		if z < 0 {
			z *= 0.85
		}
		return mapkit.V3{c[0] + r*math.Sin(ph)*math.Cos(th), c[1] + r*math.Sin(ph)*math.Sin(th), c[2] + z}
	}
	for i := range rings {
		for j := range segs {
			a, b, cc, d := p(i, j), p(i, j+1), p(i+1, j+1), p(i+1, j)
			n := a.Add(b).Add(cc).Add(d).Mul(0.25).Sub(c).Unit()
			if i > 0 {
				m.tri(a, b, cc, n, smSnow)
			}
			if i < rings-1 {
				m.tri(a, cc, d, n, smSnow)
			}
		}
	}
	m.piece()
}

// cyl is an upright cylinder (capped) on the snowman's axis from z0 to z1.
func (m *smMesh) cyl(r, z0, z1 float64, base int) { m.cylCaps(r, z0, z1, base, true) }

// cylCaps is cyl with the bottom cap optional (left out where the cylinder stands on another's top cap, so the two
// double-sided caps do not z-fight).
func (m *smMesh) cylCaps(r, z0, z1 float64, base int, bottom bool) {
	const x, y = 0.0, 0.0
	const segs = 12
	p := func(j int, z float64) mapkit.V3 {
		th := 2 * math.Pi * float64(j) / segs
		return mapkit.V3{x + r*math.Cos(th), y + r*math.Sin(th), z}
	}
	top, bot := mapkit.V3{x, y, z1}, mapkit.V3{x, y, z0}
	for j := range segs {
		a, b, c, d := p(j, z0), p(j+1, z0), p(j+1, z1), p(j, z1)
		n := a.Add(c).Mul(0.5).Sub(mapkit.V3{x, y, (z0 + z1) / 2})
		n[2] = 0
		n = n.Unit()
		m.tri(a, b, c, n, base)
		m.tri(a, c, d, n, base)
		m.tri(d, c, top, mapkit.V3{0, 0, 1}, base)
		if bottom {
			m.tri(b, a, bot, mapkit.V3{0, 0, -1}, base)
		}
	}
}

// stick is a square rod (a branch) from a to b, w thick.
func (m *smMesh) stick(a, b mapkit.V3, w float64) {
	const base = smStick
	d := b.Sub(a).Unit()
	u := d.Cross(mapkit.V3{0, 0, 1})
	if u.Norm() < 1e-3 {
		u = mapkit.V3{1, 0, 0}
	}
	u = u.Unit().Mul(w / 2)
	v := d.Cross(u).Unit().Mul(w / 2)
	corners := []mapkit.V3{u.Add(v), u.Sub(v), u.Mul(-1).Sub(v), u.Mul(-1).Add(v)}
	for k := range 4 {
		c0, c1 := corners[k], corners[(k+1)%4]
		n := c0.Add(c1).Unit()
		m.tri(a.Add(c0), b.Add(c0), b.Add(c1), n, base)
		m.tri(a.Add(c0), b.Add(c1), a.Add(c1), n, base)
	}
}

// cone is the carrot: a point at tip, a square base of half-width r at a.
func (m *smMesh) cone(a, tip mapkit.V3, r float64, base int) {
	d := tip.Sub(a).Unit()
	u := d.Cross(mapkit.V3{0, 0, 1}).Unit().Mul(r)
	v := d.Cross(u).Unit().Mul(r)
	ring := []mapkit.V3{a.Add(u), a.Add(v), a.Sub(u), a.Sub(v)}
	for k := range 4 {
		p, q := ring[k], ring[(k+1)%4]
		m.tri(p, q, tip, p.Add(q).Sub(a.Mul(2)).Unit(), base)
	}
}

// snowmanModel is the snowman facing -y, its feet at the origin, turned to face the way given.
func snowmanModel(facing string) *mapkit.StudioModel {
	turn := map[string][2]float64{"s": {1, 0}, "n": {-1, 0}, "e": {0, 1}, "w": {0, -1}}[facing] // cos, sin
	m := &smMesh{turn: func(p mapkit.V3) mapkit.V3 {
		return mapkit.V3{p[0]*turn[0] - p[1]*turn[1], p[0]*turn[1] + p[1]*turn[0], p[2]}
	}}
	for _, b := range [][2]float64{{26, 28}, {72, 21}, {108, 15}} {
		m.ball(mapkit.V3{0, 0, b[0]}, b[1])
	}
	m.cyl(19, 121, 124, smCoal) // the hat: brim and crown
	m.cylCaps(11, 124, 150, smCoal, false)
	m.cyl(12, 135, 139, smScarf) // its band
	m.cyl(17.5, 86, 92, smScarf) // the scarf
	m.cone(mapkit.V3{0, -13, 108}, mapkit.V3{0, -32, 106}, 2.5, smCarrot)
	for _, dx := range []float64{-5, 5} {
		m.ball2(mapkit.V3{dx, -13.5, 115}, 1.8, smCoal) // eyes
	}
	for _, dz := range []float64{60, 75, 90} {
		m.ball2(mapkit.V3{0, -20.5, dz}, 2, smCoal) // buttons
	}
	m.stick(mapkit.V3{-18, 0, 76}, mapkit.V3{-50, -6, 100}, 3)
	m.stick(mapkit.V3{18, 0, 76}, mapkit.V3{48, 4, 96}, 3)
	m.stick(mapkit.V3{-42, -4.5, 94}, mapkit.V3{-50, -4, 108}, 2) // a twig on each hand
	m.stick(mapkit.V3{41, 3, 91}, mapkit.V3{52, 3, 102}, 2)
	m.piece()
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{
		Name: "snowman_" + facing + ".mdl", FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero},
		Tex: snowmanTexture(), Parts: m.parts,
	}
}

// ball2 is a small octahedron (a lump of coal).
func (m *smMesh) ball2(c mapkit.V3, r float64, base int) {
	px, nx := c.Add(mapkit.V3{r, 0, 0}), c.Add(mapkit.V3{-r, 0, 0})
	py, ny := c.Add(mapkit.V3{0, r, 0}), c.Add(mapkit.V3{0, -r, 0})
	pz, nz := c.Add(mapkit.V3{0, 0, r}), c.Add(mapkit.V3{0, 0, -r})
	for _, f := range [][3]mapkit.V3{{px, py, pz}, {py, nx, pz}, {nx, ny, pz}, {ny, px, pz}, {py, px, nz}, {nx, py, nz}, {ny, nx, nz}, {px, ny, nz}} {
		m.tri(f[0], f[1], f[2], f[0].Add(f[1]).Add(f[2]).Sub(c.Mul(3)).Unit(), base)
	}
}

// snowmen are where they stand and which way they face.
var snowmen = []struct {
	x, y   float64
	facing string
}{
	{232, 768, "s"},   // outside the blue house
	{-300, -350, "n"}, // the park, south of the rink
}

// snowmenEnts places each snowman: the model (an env_sprite, on) and the invisible breakable box round it that
// turns the model off when it breaks.
func (g *gen) snowmenEnts() {
	for i, s := range snowmen {
		name := fmt.Sprintf("snowman%d", i)
		g.point("env_sprite", s.x, s.y, 0, "targetname", name, "model", "models/justincon_2026/snowman_"+s.facing+".mdl",
			"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
		g.bent("func_breakable", []string{g.box(s.x-26, s.y-26, 0, s.x+26, s.y+26, 150, "SNOWMAN")},
			"material", 4, "gibmodel", snowGib, "health", 60, "target", name, "rendermode", 2, "renderamt", 0)
	}
}

func init() {
	register(feature{
		name: "snowmen", models: writeSnowmen, build: (*gen).snowmenEnts,
		views: []mapkit.View{view("snowmen", -120, -200, 90, -300, -350, 70)},
	})
}

// snowGib is what a broken snowman throws: Half-Life's breakables only come with glass, wood, metal, flesh,
// cinder-block, tile, computer and rock gibs, so a snowman (material 4, for the crunch) brings its own. The game
// throws many copies of the model at random spins, so one clump is enough.
const snowGib = "models/justincon_2026/snowgib.mdl"

// snowGibModel is a fist-sized clump of packed snow: a lump with two smaller lumps stuck to it.
func snowGibModel() *mapkit.StudioModel {
	m := &smMesh{turn: func(p mapkit.V3) mapkit.V3 { return p }}
	m.ball(mapkit.V3{0, 0, 0}, 5)
	m.ball2(mapkit.V3{4, 2, 2}, 3.5, smSnow)
	m.ball2(mapkit.V3{-3, -3, -1}, 3, smSnow)
	m.piece()
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{
		Name: "snowgib.mdl", FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: snowmanTexture(), Parts: m.parts,
	}
}

// writeSnowmen saves the models (one per facing used) and the snow gib.
func writeSnowmen(valve string) error {
	if err := snowGibModel().WriteMDL(filepath.Join(valve, snowGib)); err != nil {
		return err
	}
	done := map[string]bool{}
	for _, s := range snowmen {
		if done[s.facing] {
			continue
		}
		done[s.facing] = true
		if err := snowmanModel(s.facing).WriteMDL(filepath.Join(valve, "models", "justincon_2026", "snowman_"+s.facing+".mdl")); err != nil {
			return err
		}
	}
	return nil
}
