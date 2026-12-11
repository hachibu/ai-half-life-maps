package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

// The pines on the hills are studio models, not brushes: a brush pine out in the open cost about 20 leafs, and the
// map is at its limit. They are scenery nobody reaches (the hills are outside the player clip), so they need no
// collision. The model is the brush pine's shape (trunk and three tiers, as treeAt), in three sizes since a model
// can't be scaled where it's placed.

var hillPineSizes = []float64{1.0, 1.3, 1.6}

// hillPineModel is models/justincon_2026/hillpine<i>.mdl.
func hillPineModel(i int) string { return fmt.Sprintf("models/justincon_2026/hillpine%d.mdl", i) }

// hillPine places the size nearest s, standing on the slope at height z (its trunk sunk 24 so it never floats).
func (g *gen) hillPine(x, y, z, s float64) {
	best := 0
	for i, size := range hillPineSizes {
		if math.Abs(size-s) < math.Abs(hillPineSizes[best]-s) {
			best = i
		}
	}
	g.point("env_sprite", mapkit.Round(x), mapkit.Round(y), mapkit.Round(z), "model", hillPineModel(best),
		"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
}

// Bands of the pine's palette: needles (shaded by the light), bark.
const (
	hpNeedle = 0
	hpBark   = 32
)

func hillPineTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "hillpine.bmp", W: 64, H: 16, Pix: make([]byte, 64*16), Flags: mapkit.MDLFullbright}
	band := func(base, n int, dark, bright [3]float64) {
		for i := range n {
			k := float64(i) / float64(n-1)
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	// dark storm-lit needles with a frosting of snow on the lit side, as the far pine texture
	band(hpNeedle, 32, [3]float64{22, 54, 38}, [3]float64{150, 185, 170})
	band(hpBark, 8, [3]float64{30, 20, 14}, [3]float64{80, 58, 40})
	for y := range 16 {
		for x := range 64 {
			t.Pix[y*64+x] = byte(x)
		}
	}
	return t
}

// hillPineMDL is the pine at scale s: an eight-sided trunk and three six-sided tiers.
func hillPineMDL(s float64) *mapkit.StudioModel {
	m := &smMesh{turn: func(p mapkit.V3) mapkit.V3 { return p }}
	shade := func(a, b, c mapkit.V3, base, width int) {
		n := b.Sub(a).Cross(c.Sub(a)).Unit()
		k := 0.25 + 0.75*max(0, n.Dot(smLight), -n.Dot(smLight)*0.4)
		st := base + int(math.Round(k*float64(width-1)))
		v := func(p mapkit.V3) mapkit.MDLVert { return mapkit.MDLVert{Pos: p, S: st, T: 8} }
		m.cur = append(m.cur, mapkit.MDLStrip{v(a), v(b), v(c)}, mapkit.MDLStrip{v(a), v(c), v(b)})
	}
	ring := func(r, z float64, n int, phase float64) []mapkit.V3 {
		out := make([]mapkit.V3, n)
		for k := range n {
			a := 2*math.Pi*float64(k)/float64(n) + phase
			out[k] = mapkit.V3{r * math.Cos(a), r * math.Sin(a), z}
		}
		return out
	}
	lo, hi := ring(8*math.Sqrt2, -24, 8, math.Pi/8), ring(8*math.Sqrt2, 40*s, 8, math.Pi/8)
	for k := range 8 {
		j := (k + 1) % 8
		shade(lo[k], lo[j], hi[j], hpBark, 8)
		shade(lo[k], hi[j], hi[k], hpBark, 8)
	}
	for ti, tier := range [][3]float64{{36, 70, 190}, {120, 52, 260}, {190, 34, 320}} {
		base := ring(tier[1]*s, tier[0]*s, 6, float64(ti)*math.Pi/6)
		apex, centre := mapkit.V3{0, 0, tier[2] * s}, mapkit.V3{0, 0, tier[0] * s}
		for k := range 6 {
			j := (k + 1) % 6
			shade(base[k], base[j], apex, hpNeedle, 32)
			shade(base[j], base[k], centre, hpNeedle, 32)
		}
	}
	m.piece()
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{
		Name: "hillpine.mdl", FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: hillPineTexture(), Parts: m.parts,
	}
}

func writeHillPines(valve string) error {
	for i, s := range hillPineSizes {
		if err := hillPineMDL(s).WriteMDL(filepath.Join(valve, hillPineModel(i))); err != nil {
			return err
		}
	}
	return nil
}

func init() {
	register(feature{
		name:   "hillpines",
		models: writeHillPines,
		views:  []mapkit.View{view("hillpines", -1900, 0, 220, -2600, 700, 300)},
	})
}
