package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The houses as a 1990s tract subdivision in Overland Park, Kansas: a builder repeats a few elevations, mixing brick
// fronts (red or buff) with lap siding on the sides and back, a front gable over the entry with a half-round
// window, a bay window by the living room, a mailbox at the curb and a basketball hoop on the driveway.
//
// The brick is a texture on the existing front walls. The gable, bay, mailbox and hoop are studio models (no leafs:
// the map has almost none left), so they are decoration only: players walk through them.

// Brick textures of the house fronts.
const (
	texBrickRed  = "BRICK_RED"
	texBrickBuff = "BRICK_BUFF"
)

// Bands of the model texture (8 shades each, dark to bright). Not fullbright: the lightgrid lights them.
const (
	sbWhite, sbCream, sbGlass, sbBlack, sbWood, sbRed, sbBlue, sbGrey, sbOrange, sbTank, sbStripe = 8, 16, 24, 32, 40, 48, 56, 64, 72, 80, 88
)

func suburbTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "suburb.bmp", W: 128, H: 16, Pix: make([]byte, 128*16)}
	band := func(base int, dark, bright [3]float64) {
		for i := range 8 {
			k := float64(i) / 7
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	band(sbWhite, [3]float64{140, 142, 148}, [3]float64{238, 238, 240})
	band(sbCream, [3]float64{150, 138, 110}, [3]float64{232, 220, 188})
	band(sbGlass, [3]float64{20, 30, 46}, [3]float64{110, 140, 180})
	band(sbBlack, [3]float64{8, 8, 10}, [3]float64{58, 58, 64})
	band(sbWood, [3]float64{60, 38, 20}, [3]float64{140, 100, 60})
	band(sbRed, [3]float64{110, 12, 14}, [3]float64{225, 30, 36})
	band(sbBlue, [3]float64{14, 38, 105}, [3]float64{50, 95, 190})
	band(sbGrey, [3]float64{70, 74, 80}, [3]float64{190, 194, 200})
	band(sbOrange, [3]float64{150, 50, 5}, [3]float64{255, 130, 30})
	band(sbTank, [3]float64{140, 168, 196}, [3]float64{228, 240, 250})
	band(sbStripe, [3]float64{20, 55, 130}, [3]float64{60, 105, 190})
	for y := range 16 {
		for x := range 128 {
			t.Pix[y*128+x] = byte(x)
		}
	}
	return t
}

// suburbHouse is one house's elevation: its brick front (empty: siding all round) and its two front features.
type suburbHouse struct {
	brick      string
	gable, bay bool
}

// suburbHouses are the elevations, mixed along both rows the way a builder would repeat them.
var suburbHouses = map[string]suburbHouse{
	"N0": {texBrickRed, true, true},
	"N1": {texBrickBuff, true, false}, // two-story
	"N2": {"", true, true},            // the blue house
	"N3": {texBrickRed, false, true},
	"S0": {texBrickBuff, true, true},
	"S1": {texBrickRed, true, false}, // two-story
	"S2": {"", false, true},
	"S3": {texBrickBuff, true, true},
	"E":  {"", true, false},
}

// frontTex is the texture of house h's front wall: its brick, or its siding.
func frontTex(h layout.House) string {
	if b := suburbHouses[h.Name].brick; b != "" {
		return b
	}
	return h.Siding
}

// frontFacing is the way house h's front faces, as a prop facing.
func frontFacing(h layout.House) string {
	return map[int]string{0: "s", 2: "n", 1: "w"}[h.Rot]
}

// ---------------------------------------------------------------- meshes (model space: -y is out of the wall)

// room starts a new bodypart before the current one fills up (a bodypart holds at most 2048 vertices).
func (m *smMesh) room() {
	if len(m.cur) > 560 {
		m.piece()
	}
}

func (m *smMesh) quad(a, b, c, d, n mapkit.V3, base int) {
	m.room()
	m.tri(a, b, c, n, base)
	m.tri(a, c, d, n, base)
}

// sbox is a box with each face in the band base.
func (m *smMesh) sbox(x0, x1, y0, y1, z0, z1 float64, base int) {
	m.sboxCaps(x0, x1, y0, y1, z0, z1, base, true, true)
}

// sboxCaps is sbox with the top and bottom faces optional (left out where another box's face lies in the same
// plane: the models are double-sided, so coplanar faces z-fight).
func (m *smMesh) sboxCaps(x0, x1, y0, y1, z0, z1 float64, base int, topFace, bottomFace bool) {
	v := func(x, y, z float64) mapkit.V3 { return mapkit.V3{x, y, z} }
	m.quad(v(x0, y0, z0), v(x1, y0, z0), v(x1, y0, z1), v(x0, y0, z1), mapkit.V3{0, -1, 0}, base)
	m.quad(v(x1, y1, z0), v(x0, y1, z0), v(x0, y1, z1), v(x1, y1, z1), mapkit.V3{0, 1, 0}, base)
	m.quad(v(x0, y1, z0), v(x0, y0, z0), v(x0, y0, z1), v(x0, y1, z1), mapkit.V3{-1, 0, 0}, base)
	m.quad(v(x1, y0, z0), v(x1, y1, z0), v(x1, y1, z1), v(x1, y0, z1), mapkit.V3{1, 0, 0}, base)
	if topFace {
		m.quad(v(x0, y0, z1), v(x1, y0, z1), v(x1, y1, z1), v(x0, y1, z1), mapkit.V3{0, 0, 1}, base)
	}
	if bottomFace {
		m.quad(v(x0, y1, z0), v(x1, y1, z0), v(x1, y0, z0), v(x0, y0, z0), mapkit.V3{0, 0, -1}, base)
	}
}

// rod is a square rod from a to b, w thick, in the band base.
func (m *smMesh) rod(a, b mapkit.V3, w float64, base int) {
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
		m.quad(a.Add(c0), b.Add(c0), b.Add(c1), a.Add(c1), c0.Add(c1).Unit(), base)
	}
}

// arc is a half-round window of radius r centred at (0, y, zc): glass, a white frame ring out to r+4 and three
// muntins.
func (m *smMesh) arc(y, zc, r float64) {
	const n = 12
	pt := func(i int, rr, yy float64) mapkit.V3 {
		th := math.Pi * float64(i) / n
		return mapkit.V3{rr * math.Cos(th), yy, zc + rr*math.Sin(th)}
	}
	front := mapkit.V3{0, -1, 0}
	for i := range n {
		m.tri(mapkit.V3{0, y, zc}, pt(i, r, y), pt(i+1, r, y), front, sbGlass)
		m.quad(pt(i, r, y-0.8), pt(i, r+4, y-0.8), pt(i+1, r+4, y-0.8), pt(i+1, r, y-0.8), front, sbWhite)
	}
	for _, th := range []float64{math.Pi / 4, math.Pi / 2, 3 * math.Pi / 4} {
		m.rod(mapkit.V3{0, y - 1, zc}, mapkit.V3{r * math.Cos(th), y - 1, zc + r*math.Sin(th)}, 1.6, sbWhite)
	}
	m.sbox(-r-4, r+4, y-2, y, zc-2.5, zc, sbWhite) // the sill
}

// gableAt is a front gable with its foot at zb, hw half-wide and zt at the apex: white trim round a cream field
// (the same triangle moved in 5 along every edge) with a half-round window.
func gableAt(zb, zt, hw float64) func(m *smMesh) {
	return func(m *smMesh) {
		front := mapkit.V3{0, -1, 0}
		s := (zt - zb) / hw
		k := math.Sqrt(1 + s*s)
		inner := hw - (5+5*k)/s
		m.tri(mapkit.V3{-hw, -6, zb}, mapkit.V3{hw, -6, zb}, mapkit.V3{0, -6, zt}, front, sbWhite)
		m.tri(mapkit.V3{-inner, -7, zb + 5}, mapkit.V3{inner, -7, zb + 5}, mapkit.V3{0, -7, zt - 5*k}, front, sbCream)
		m.arc(-8, zb+10, 17)
		m.sbox(-hw-2, hw+2, -8, 0, zb-1, zb+1, sbWhite) // the cornice along its foot
	}
}

// gableFor is the gable of house h: above the roof on a one-story house, over the porch roof on a two-story one
// (whose upper floor is behind it).
func gableFor(tall bool) func(m *smMesh) {
	if tall {
		return gableAt(124, 172, 64)
	}
	return gableAt(144, 206, 76)
}

// buildBay is a three-sided bay window by the living room: a white seat and roof, glass on three faces.
func buildBay(m *smMesh) {
	const x0, x1, xa, xb, out, z0, z1 = -198.0, -106.0, -184.0, -120.0, -16.0, 38.0, 102.0
	v := func(x, y, z float64) mapkit.V3 { return mapkit.V3{x, y, z} }
	for _, e := range [][4]float64{{x0, 0, xa, out}, {xa, out, xb, out}, {xb, out, x1, 0}} {
		n := mapkit.V3{e[3] - e[1], e[0] - e[2], 0}.Unit() // outward
		m.quad(v(e[0], e[1], z0), v(e[2], e[3], z0), v(e[2], e[3], z1), v(e[0], e[1], z1), n, sbGlass)
	}
	for _, p := range [][2]float64{{x0, 0}, {xa, out}, {xb, out}, {x1, 0}} { // mullions
		m.rod(v(p[0], p[1]-0.5, z0), v(p[0], p[1]-0.5, z1), 3, sbWhite)
	}
	slab := func(g, za, zb float64, base int) { // the seat and the roof, grown by g all round
		pts := [][2]float64{{x0 - g, 0}, {xa - g, out - g}, {xb + g, out - g}, {x1 + g, 0}}
		for _, zz := range []float64{za, zb} {
			n := mapkit.V3{0, 0, 1}
			if zz == za {
				n = mapkit.V3{0, 0, -1}
			}
			m.quad(v(pts[0][0], pts[0][1], zz), v(pts[1][0], pts[1][1], zz), v(pts[2][0], pts[2][1], zz), v(pts[3][0], pts[3][1], zz), n, base)
		}
		for i := range 3 {
			a, b := pts[i], pts[i+1]
			m.quad(v(a[0], a[1], za), v(b[0], b[1], za), v(b[0], b[1], zb), v(a[0], a[1], zb), mapkit.V3{b[1] - a[1], a[0] - b[0], 0}.Unit(), base)
		}
	}
	slab(2, z0-5, z0, sbWhite)
	slab(4, z1, z1+6, sbWhite)
}

// buildMailbox is a curbside mailbox on a wooden post, its door towards the street (-y), the flag up.
func buildMailbox(m *smMesh) {
	m.sboxCaps(-1.6, 1.6, -1.6, 1.6, 0, 36, sbWood, false, true) // (the shelf covers its top)
	m.sbox(-5.5, 5.5, -10, 10, 36, 38, sbBlack)                  // the shelf
	m.sboxCaps(-5, 5, -9, 9, 38, 49, sbBlue, true, false)
	m.sboxCaps(-3.5, 3.5, -9, 9, 49, 51, sbBlue, true, false)
	m.quad(mapkit.V3{-4, -9.4, 39}, mapkit.V3{4, -9.4, 39}, mapkit.V3{4, -9.4, 48}, mapkit.V3{-4, -9.4, 48}, mapkit.V3{0, -1, 0}, sbBlack)
	m.sboxCaps(5.2, 6.4, 1, 3, 40, 50, sbRed, false, true) // the flag: its arm, then the blade on top
	m.sbox(5.2, 6.4, 1, 6, 50, 53, sbRed)
}

// buildHoop is a driveway basketball goal on a pole: the court is towards -y.
func buildHoop(m *smMesh) {
	m.sbox(-6, 6, -6, 6, 0, 3, sbBlack) // the base
	m.sbox(-1.8, 1.8, -1.8, 1.8, 3, 124, sbGrey)
	m.rod(mapkit.V3{0, 0, 118}, mapkit.V3{0, -26, 118}, 3, sbGrey)
	m.sbox(-22, 22, -30, -28, 104, 138, sbWhite) // the backboard
	m.sbox(-8, 8, -31, -30, 106, 120, sbRed)     // its target square
	const n = 12
	ring := func(i int) mapkit.V3 {
		th := 2 * math.Pi * float64(i) / n
		return mapkit.V3{8 * math.Cos(th), -40 + 8*math.Sin(th), 112}
	}
	for i := range n {
		m.rod(ring(i), ring(i+1), 1.4, sbOrange)
		low := ring(i)
		m.rod(low, mapkit.V3{low[0] * 0.55, -40 + (low[1]+40)*0.55, 98}, 0.7, sbWhite) // the net
	}
	m.rod(mapkit.V3{0, -31, 112}, mapkit.V3{0, -32, 112}, 1, sbOrange)
	m.rod(mapkit.V3{-2, -31, 112}, mapkit.V3{2, -31, 112}, 2, sbOrange) // the rim's bracket
}

// facadeKey names a house's front-feature model.
func facadeKey(h layout.House, v suburbHouse) string {
	k := "b"
	switch {
	case v.gable && v.bay:
		k = "gb"
	case v.gable:
		k = "g"
	}
	if h.TwoStory {
		k += "2"
	}
	return k
}

func facadeFile(key, facing string) string { return fmt.Sprintf("facade_%s_%s.mdl", key, facing) }

func suburbModel(name, facing string, build func(*smMesh)) *mapkit.StudioModel {
	m := newProp(facing)
	build(m)
	m.piece()
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{Name: name, FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: suburbTexture(), Parts: m.parts}
}

func writeSuburbModels(valve string) error {
	dir := filepath.Join(valve, "models", "justincon_2026")
	for _, f := range []string{"s", "n", "w"} {
		for _, tall := range []bool{false, true} {
			for _, k := range []struct {
				key   string
				build func(*smMesh)
			}{
				{"gb", func(m *smMesh) { gableFor(tall)(m); m.piece(); buildBay(m) }},
				{"g", gableFor(tall)},
				{"b", buildBay},
			} {
				key := k.key
				if tall {
					key += "2"
				}
				if err := suburbModel(facadeFile(key, f), f, k.build).WriteMDL(filepath.Join(dir, facadeFile(key, f))); err != nil {
					return err
				}
			}
		}
	}
	for _, f := range propFacings {
		if err := suburbModel(propFile("mailbox", f), f, buildMailbox).WriteMDL(filepath.Join(dir, propFile("mailbox", f))); err != nil {
			return err
		}
		if err := suburbModel(propFile("hoop", f), f, buildHoop).WriteMDL(filepath.Join(dir, propFile("hoop", f))); err != nil {
			return err
		}
	}
	return nil
}

// hoopAt is the driveway goal by the first garage: its pole beside the door, the court towards the road (west).
var hoopAt = [2]float64{1266, 470}

// buildSuburb places each house's front features and mailbox, and the hoop.
func (g *gen) buildSuburb() {
	const model = "models/justincon_2026/"
	place := func(file string, x, y float64) {
		g.point("env_sprite", x, y, 0, "model", model+file, "spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	}
	for _, h := range layout.Houses {
		v, ok := suburbHouses[h.Name]
		if !ok {
			continue
		}
		facing := frontFacing(h)
		if v.gable || v.bay {
			x, y := layout.L2W(h, 0, -224)
			place(facadeFile(facadeKey(h, v), facing), x, y)
		}
		mx, my := layout.L2W(h, 118, -340) // at the curb, just off the road
		place(propFile("mailbox", facing), mx, my)
	}
	place(propFile("hoop", "w"), hoopAt[0], hoopAt[1])
	g.bent("func_wall", []string{g.box(hoopAt[0]-3, hoopAt[1]-3, 0, hoopAt[0]+3, hoopAt[1]+3, 124, texMetal)}, "rendermode", 2, "renderamt", 0)
}

func init() {
	register(feature{
		name: "suburb houses",
		textures: func(add func(string, tx.Draw)) {
			add(texBrickRed, tx.Bricks("red", paint.Col{108, 46, 36}, paint.Col{158, 76, 56}, paint.Col{188, 182, 168}))
			add(texBrickBuff, tx.Bricks("buff", paint.Col{168, 138, 98}, paint.Col{208, 180, 136}, paint.Col{204, 198, 184}))
		},
		models: writeSuburbModels,
		build:  (*gen).buildSuburb,
		views: []mapkit.View{
			view("suburbRow", -1152, 520, 150, -1152, 900, 125),
			view("brickGable", -1152, 640, 110, -1152, 840, 120),
			view("bayWindow", -1250, 700, 70, -1350, 840, 70),
			view("mailbox", -1060, 690, 60, -1034, 716, 40),
			view("driveway", 1100, 380, 100, 1266, 470, 90),
		},
	})
}
