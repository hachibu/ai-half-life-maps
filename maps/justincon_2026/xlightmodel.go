package main

import (
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

// The Christmas lights are studio models, not brushes (a brush bulb costs leafs the map doesn't have): a wire
// swagged along the gutter with a socket and a teardrop bulb hanging at every step. The texture is fullbright, so
// the bulbs glow at night. Each colour has its own bone; in frame f every colour but f is lit (the lit shell of
// colour f is parked far below the world), so the string chases.

// Palette indices of the model's texture (the texel at x is palette entry x).
const (
	xlWire   = 0
	xlSocket = 1
	xlDim    = 2  // 4 dim bulbs, one per colour
	xlLit    = 6  // 4 lit bulbs
	xlGlow   = 10 // 4 brighter lower halves
	xlSpan   = 280.0
	xlSwags  = 5
	xlStep   = 8.0
	xlBulbs  = 7 // per swag
	xlSag    = 12.0
	xlHidden = -20000.0
	xlFrames = 4
)

func xlightTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "xlights.bmp", W: 64, H: 16, Pix: make([]byte, 64*16), Flags: mapkit.MDLFullbright}
	t.Pal[xlWire] = [3]uint8{24, 52, 30}
	t.Pal[xlSocket] = [3]uint8{36, 38, 40}
	for c, b := range bulbCols {
		for k := range 3 {
			t.Pal[xlDim+c][k] = uint8(float64(b[k]) * 0.22)
			t.Pal[xlLit+c][k] = uint8(b[k])
			t.Pal[xlGlow+c][k] = uint8(min(255, float64(b[k])*0.5+150))
		}
	}
	for y := range 16 {
		for x := range 64 {
			t.Pix[y*64+x] = byte(x)
		}
	}
	return t
}

// xlightMesh gathers the model's three bodyparts: the wire, the sockets with the dim bulbs, the lit bulbs.
type xlightMesh struct {
	wire, dim, lit mapkit.MDLPart
	along          func(x, y float64) mapkit.V3 // model x (along the string) and y (out from the wall) to model space
}

func (m *xlightMesh) tri(part *mapkit.MDLPart, bone, idx int, a, b, c mapkit.V3) {
	v := func(p mapkit.V3) mapkit.MDLVert { return mapkit.MDLVert{Bone: bone, Pos: p, S: idx, T: 8} }
	*part = append(*part, mapkit.MDLStrip{v(a), v(b), v(c)}, mapkit.MDLStrip{v(a), v(c), v(b)})
}

// quad is a double-sided rectangle a, b, c, d.
func (m *xlightMesh) quad(part *mapkit.MDLPart, bone, idx int, a, b, c, d mapkit.V3) {
	m.tri(part, bone, idx, a, b, c)
	m.tri(part, bone, idx, a, c, d)
}

// bulb is a teardrop (an elongated octahedron) hanging from socket height z0, radius r.
func (m *xlightMesh) bulb(part *mapkit.MDLPart, bone int, x, z0, r, grow float64, upper, lower int) {
	top, tip := m.at(x, 0, z0+grow), m.at(x, 0, z0-8-grow)
	ring := []mapkit.V3{m.at(x+r, 0, z0-3), m.at(x, r, z0-3), m.at(x-r, 0, z0-3), m.at(x, -r, z0-3)}
	for k := range 4 {
		m.tri(part, bone, upper, top, ring[k], ring[(k+1)%4])
		m.tri(part, bone, lower, tip, ring[(k+1)%4], ring[k])
	}
}

func (m *xlightMesh) at(x, y, z float64) mapkit.V3 { return m.along(x, y).Add(mapkit.V3{0, 0, z}) }

func (m *xlightMesh) build() {
	n := 0
	for s := range xlSwags {
		x0 := -xlSpan + float64(s)*2*xlSpan/xlSwags
		w := 2 * xlSpan / xlSwags
		wireZ := func(x float64) float64 { return -xlSag * math.Sin(math.Pi*(x-x0)/w) }
		for x := x0; x < x0+w-1e-6; x += xlStep { // the wire: a ribbon, 1.6 high
			za, zb := wireZ(x), wireZ(x+xlStep)
			m.quad(&m.wire, 4, xlWire, m.at(x, 0, za+0.8), m.at(x+xlStep, 0, zb+0.8), m.at(x+xlStep, 0, zb-0.8), m.at(x, 0, za-0.8))
		}
		for k := range xlBulbs {
			x := x0 + (float64(k)+0.5)*w/xlBulbs
			z := wireZ(x)
			c := n % 4
			n++
			// the socket: a small square collar, then the bulb (dim always, its lit shell on the colour's bone)
			for _, e := range [][2]float64{{1.4, 1.4}, {-1.4, 1.4}, {-1.4, -1.4}, {1.4, -1.4}} {
				a, b := m.at(x+e[0], e[1], z-1), m.at(x-e[1], e[0], z-1)
				m.tri(&m.dim, 4, xlSocket, a, b, m.at(x, 0, z+1))
				m.tri(&m.dim, 4, xlSocket, a, b, m.at(x, 0, z-4))
			}
			m.bulb(&m.dim, 4, x, z-1, 2.2, 0, xlDim+c, xlDim+c)
			m.bulb(&m.lit, c, x, z-1, 2.9, 0.6, xlLit+c, xlGlow+c)
		}
	}
}

// xlightModel is the string along model x (axis "x") or model y (axis "y"), origin at the top of the wire.
func xlightModel(axis string) *mapkit.StudioModel {
	m := &xlightMesh{along: func(x, y float64) mapkit.V3 { return mapkit.V3{x, y, 0} }}
	if axis == "y" {
		m.along = func(x, y float64) mapkit.V3 { return mapkit.V3{y, x, 0} }
	}
	m.build()
	bones := make([][]mapkit.V3, 5)
	for b := range bones {
		bones[b] = make([]mapkit.V3, xlFrames)
		if b < 4 {
			bones[b][b] = mapkit.V3{0, 0, xlHidden} // colour b is dark in frame b
		}
	}
	return &mapkit.StudioModel{
		Name: "xlights_" + axis + ".mdl", FPS: 3, Frames: xlFrames, Bones: bones, Tex: xlightTexture(),
		Parts: []mapkit.MDLPart{m.wire, m.dim, m.lit},
	}
}

func init() {
	register(feature{
		name: "christmas light strings", models: writeXLights,
		views: []mapkit.View{view("xmasLights", 200, 560, 100, 384, 805, 125)},
	})
}

// writeXLights saves the string models (along x, along y).
func writeXLights(valve string) error {
	for _, axis := range []string{"x", "y"} {
		if err := xlightModel(axis).WriteMDL(filepath.Join(valve, "models", "justincon_2026", "xlights_"+axis+".mdl")); err != nil {
			return err
		}
	}
	return nil
}
