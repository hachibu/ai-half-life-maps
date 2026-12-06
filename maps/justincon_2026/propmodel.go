package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

// Street furniture (garbage cans, street lamps, stop signs) is built as studio models like the snowmen, for the
// same reason: the map has almost no leafs left, and a model costs none. Each stands in an invisible solid (or
// breakable) box. The texture is fullbright with baked shading, so a lamp's glass glows at night.

// Bands of the props' texture (8 shades each, dark to bright; band 0 is unused).
const (
	prGalv, prIron, prGlow, prRed, prWhite, prGreen, prBag = 8, 16, 24, 32, 40, 48, 56
)

func propTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "props.bmp", W: 64, H: 16, Pix: make([]byte, 64*16), Flags: mapkit.MDLFullbright}
	band := func(base int, dark, bright [3]float64) {
		for i := range 8 {
			k := float64(i) / 7
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	band(prGalv, [3]float64{70, 74, 80}, [3]float64{190, 194, 200})
	band(prIron, [3]float64{14, 16, 18}, [3]float64{70, 74, 78})
	band(prGlow, [3]float64{230, 200, 130}, [3]float64{255, 250, 225})
	band(prRed, [3]float64{110, 12, 14}, [3]float64{225, 30, 36})
	band(prWhite, [3]float64{150, 150, 155}, [3]float64{250, 250, 250})
	band(prGreen, [3]float64{14, 52, 34}, [3]float64{40, 120, 80})
	band(prBag, [3]float64{8, 10, 8}, [3]float64{44, 50, 44})
	for y := range 16 {
		for x := range 64 {
			t.Pix[y*64+x] = byte(x)
		}
	}
	return t
}

// newProp is a mesh turned to face the given way (the model faces -y before turning; round things don't care).
func newProp(facing string) *smMesh {
	turn := map[string][2]float64{"s": {1, 0}, "n": {-1, 0}, "e": {0, 1}, "w": {0, -1}}[facing]
	return &smMesh{turn: func(p mapkit.V3) mapkit.V3 {
		return mapkit.V3{p[0]*turn[0] - p[1]*turn[1], p[0]*turn[1] + p[1]*turn[0], p[2]}
	}}
}

// prism is an upright n-sided prism (capped) centred at (0, cy) from z0 to z1, round at the radius r.
func (m *smMesh) prism(cy, r, z0, z1 float64, n, base int) {
	m.prismCaps(cy, r, z0, z1, n, base, true, true)
}

// prismCaps is prism with the bottom and top caps optional. A cap that lies in the plane of a neighbour's cap (one
// prism stacked on another) is left out: the models are double-sided, so two coplanar caps z-fight.
func (m *smMesh) prismCaps(cy, r, z0, z1 float64, n, base int, bottom, topCap bool) {
	p := func(j int, z float64) mapkit.V3 {
		th := 2 * math.Pi * float64(j) / float64(n)
		return mapkit.V3{r * math.Cos(th), cy + r*math.Sin(th), z}
	}
	top, bot := mapkit.V3{0, cy, z1}, mapkit.V3{0, cy, z0}
	for j := range n {
		a, b, c, d := p(j, z0), p(j+1, z0), p(j+1, z1), p(j, z1)
		nm := a.Add(c).Mul(0.5).Sub(mapkit.V3{0, cy, (z0 + z1) / 2})
		nm[2] = 0
		nm = nm.Unit()
		m.tri(a, b, c, nm, base)
		m.tri(a, c, d, nm, base)
		if topCap {
			m.tri(d, c, top, mapkit.V3{0, 0, 1}, base)
		}
		if bottom {
			m.tri(b, a, bot, mapkit.V3{0, 0, -1}, base)
		}
	}
}

// slab is a flat box: x and z extents, y from y0 to y1.
func (m *smMesh) slab(x0, x1, y0, y1, z0, z1 float64, base int) {
	ys := []float64{y0, y1}
	if y0 == y1 {
		ys = ys[:1] // one face, not two on top of each other
	}
	for _, y := range ys {
		a, b, c, d := mapkit.V3{x0, y, z0}, mapkit.V3{x1, y, z0}, mapkit.V3{x1, y, z1}, mapkit.V3{x0, y, z1}
		m.tri(a, b, c, mapkit.V3{0, -1, 0}, base)
		m.tri(a, c, d, mapkit.V3{0, -1, 0}, base)
	}
}

func propModel(name string, facing string, build func(m *smMesh)) *mapkit.StudioModel {
	m := newProp(facing)
	build(m)
	m.piece()
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{Name: name, FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: propTexture(), Parts: m.parts}
}

// trashCan is a ribbed galvanised can with a domed lid.
func buildTrashCan(m *smMesh) {
	m.prismCaps(0, 10, 0, 32, 12, prGalv, true, false) // (its top is inside the lid)
	m.prism(0, 10.8, 7, 10, 12, prGalv)                // ribs
	m.prism(0, 10.8, 21, 24, 12, prGalv)
	m.prism(0, 11.5, 31, 36, 12, prIron)                // the lid
	m.prismCaps(0, 9, 36, 38, 12, prIron, false, true)  // (its foot sits on the lid)
	m.prismCaps(0, 2.5, 38, 42, 8, prGalv, false, true) // its knob
}

// buildLamp is a street lamp with its arm over the street (towards -y): a cast base, the pole, a curved arm and a
// glowing lantern.
func buildLamp(m *smMesh) {
	m.prism(0, 7, 0, 16, 8, prIron)
	m.prismCaps(0, 5, 16, 24, 8, prIron, false, true)
	m.prismCaps(0, 2.6, 24, 188, 8, prIron, false, true)
	m.piece()
	m.stick(mapkit.V3{0, 0, 184}, mapkit.V3{0, -10, 200}, 4)
	m.stick(mapkit.V3{0, -10, 200}, mapkit.V3{0, -26, 204}, 4)
	m.stick(mapkit.V3{0, -26, 204}, mapkit.V3{0, -40, 200}, 3.5)
	m.prism(-44, 11, 196, 199, 8, prIron)                 // the lantern's cap
	m.prismCaps(-44, 8, 186, 196, 8, prGlow, true, false) // the glass (the cap's underside closes it)
	m.prismCaps(-44, 5, 183, 186, 8, prIron, true, false)
}

// buildStop is a stop sign on a pole, facing -y: a white octagon with a red one in front and STOP in seven-segment
// strokes.
func buildStop(m *smMesh) {
	m.prism(0, 1.8, 0, 89.3, 8, prGalv) // ends at the sign's lower edge, so it never pokes through the sign
	m.piece()
	const zc = 104.0
	oct := func(y, r float64, base int) {
		for j := range 8 {
			a0, a1 := math.Pi*(2*float64(j)+1)/8, math.Pi*(2*float64(j)+3)/8
			p0, p1 := mapkit.V3{r * math.Cos(a0), y, zc + r*math.Sin(a0)}, mapkit.V3{r * math.Cos(a1), y, zc + r*math.Sin(a1)}
			m.tri(mapkit.V3{0, y, zc}, p0, p1, mapkit.V3{0, -1, 0}, base)
		}
	}
	oct(-0.4, 16, prGalv)
	oct(-1.4, 16, prWhite)
	oct(-2, 14, prRed)
	m.piece()
	// letters: segments a top, b upper right, c lower right, d bottom, e lower left, f upper left, g middle
	const w, h, st, y = 4.0, 9.0, 1.3, -2.5
	letters := []string{"afgcd", "aT", "abcdef", "abefg"}
	for i, l := range letters {
		x0 := -11 + float64(i)*(w+2.4)
		seg := func(k rune) [4]float64 { // x0, x1, z0, z1 of the stroke
			zt, zm, zb := zc+h/2, zc, zc-h/2
			switch k {
			case 'a':
				return [4]float64{x0, x0 + w, zt - st, zt}
			case 'b':
				return [4]float64{x0 + w - st, x0 + w, zm, zt}
			case 'c':
				return [4]float64{x0 + w - st, x0 + w, zb, zm}
			case 'd':
				return [4]float64{x0, x0 + w, zb, zb + st}
			case 'e':
				return [4]float64{x0, x0 + st, zb, zm}
			case 'f':
				return [4]float64{x0, x0 + st, zm, zt}
			case 'g':
				return [4]float64{x0, x0 + w, zm - st/2, zm + st/2}
			}
			return [4]float64{x0 + w/2 - st/2, x0 + w/2 + st/2, zb, zt} // T's stem
		}
		for _, k := range l {
			s := seg(k)
			m.slab(s[0], s[1], y, y, s[2], s[3], prWhite)
		}
	}
}

// props are the street furniture models: file name stem -> builder, facing-specific ones listed by facing.
type propSpec struct {
	stem  string
	build func(*smMesh)
}

var propSpecs = []propSpec{{"trashcan", buildTrashCan}, {"streetlamp", buildLamp}, {"stopsign", buildStop}}

// propFacings are the four ways a lamp or sign can face.
var propFacings = []string{"s", "n", "e", "w"}

func propFile(stem, facing string) string { return fmt.Sprintf("%s_%s.mdl", stem, facing) }

// writeProps saves every prop model in all four facings.
func writeProps(valve string) error {
	for _, ps := range propSpecs {
		for _, f := range propFacings {
			if err := propModel(propFile(ps.stem, f), f, ps.build).WriteMDL(filepath.Join(valve, "models", "justincon_2026", propFile(ps.stem, f))); err != nil {
				return err
			}
		}
	}
	return nil
}

func init() {
	register(feature{
		name: "street furniture", models: writeProps, build: (*gen).streetFurniture,
		views: []mapkit.View{
			view("shopStreet", -2030, -70, 120, -2500, 150, 70), view("stopSign", -1330, -90, 110, -1215, -142, 104),
			view("trashCans", -2200, 70, 90, -2348, 166, 20),
		},
	})
}

// ---------------------------------------------------------------- placement

// garbageCans stand by the shop doors and along the west street's sidewalks.
var garbageCans = [][2]float64{
	{-2296, 166}, {-2400, 166}, // Elite Comics' door
	{-2100, 166}, {-1884, 166}, // Rewind Video
	{-2440, -366}, {-2334, -366}, // Taco Tower's door
	{-2700, 166}, {-1700, 166},
}

// streetLamps are on the west street's sidewalks, the arm over the road: x, y and the way the arm points.
var streetLamps = []struct {
	x, y   float64
	facing string
}{
	{-2650, 150, "s"},
	{-2250, 150, "s"},
	{-1760, 150, "s"},
	{-2650, -150, "n"},
	{-1900, -150, "n"},
	{-1400, -150, "n"},
}

// stopSigns are at the street's east end, where it meets the loop road.
var stopSigns = []struct {
	x, y   float64
	facing string
}{
	{-1215, -142, "w"},
	{-1215, 142, "w"},
}

// armTip is where a lamp's lantern hangs from its pole, 44 out along the way its arm points.
func armTip(x, y float64, facing string) (float64, float64) {
	d := map[string][2]float64{"s": {0, -1}, "n": {0, 1}, "e": {1, 0}, "w": {-1, 0}}[facing]
	return x + 44*d[0], y + 44*d[1]
}

// streetFurniture places the models, each with an invisible solid box (a breakable one for the cans).
func (g *gen) streetFurniture() {
	const model = "models/justincon_2026/"
	place := func(name, stem, facing string, x, y float64) {
		g.point("env_sprite", x, y, 0, "targetname", name, "model", model+propFile(stem, facing),
			"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	}
	var poles []string
	for i, c := range garbageCans {
		name := fmt.Sprintf("trashcan%d", i)
		place(name, "trashcan", "s", c[0], c[1])
		g.bent("func_breakable", []string{g.box(c[0]-11, c[1]-11, 0, c[0]+11, c[1]+11, 34, texMetal)},
			"material", 2, "health", 25, "target", name, "rendermode", 2, "renderamt", 0)
	}
	for i, l := range streetLamps {
		place(fmt.Sprintf("streetlamp%d", i), "streetlamp", l.facing, l.x, l.y)
		poles = append(poles, g.box(l.x-4, l.y-4, 0, l.x+4, l.y+4, 190, texMetal))
		lx, ly := armTip(l.x, l.y, l.facing)
		g.light(lx, ly, 176, [3]int{255, 205, 140}, 260)
	}
	for i, s := range stopSigns {
		place(fmt.Sprintf("stopsign%d", i), "stopsign", s.facing, s.x, s.y)
		poles = append(poles, g.box(s.x-3, s.y-3, 0, s.x+3, s.y+3, 96, texMetal))
	}
	g.bent("func_wall", poles, "rendermode", 2, "renderamt", 0)
}
