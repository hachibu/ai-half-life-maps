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

type groveTree struct {
	origin mapkit.V3
	scale  float64
}

// Keep small groups around the perimeter. The westernmost trees used
// to have origins beyond the signed coordinate range of older clients.
func (g *gen) hillPine(x, y, z, s float64) {
	scale := hillPineSizes[0]
	for _, size := range hillPineSizes[1:] {
		if math.Abs(size-s) < math.Abs(scale-s) {
			scale = size
		}
	}
	a := math.Atan2(y, x-(xw+xe)/2)
	i := int((a+math.Pi)*4/math.Pi) % len(g.groves)
	g.groves[i] = append(g.groves[i], groveTree{mapkit.V3{math.Round(x), math.Round(y), math.Round(z)}, scale})
}

func groveFile(i int) string { return fmt.Sprintf("%s/grove%d.mdl", snowDir, i) }

func groveCenter(trees []groveTree) mapkit.V3 {
	var c mapkit.V3
	for _, t := range trees {
		c = c.Add(t.origin)
	}
	c = c.Div(float64(len(trees)))
	return mapkit.V3{max(-3980, math.Round(c[0])), math.Round(c[1]), 675}
}

func (g *gen) placeGroves() {
	for i, trees := range g.groves {
		if len(trees) == 0 {
			continue
		}
		c := groveCenter(trees)
		g.point("env_sprite", c[0], c[1], c[2], "model", groveFile(i), "spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	}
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

func (g *gen) writeGroves(valve string) error {
	for i, trees := range g.groves {
		if len(trees) == 0 {
			continue
		}
		c := groveCenter(trees)
		mdl := hillPineMDL(trees[0].scale)
		mdl.Parts = nil
		mdl.Name = filepath.Base(groveFile(i))
		for _, t := range trees {
			appendStatic(mdl, hillPineMDL(t.scale), t.origin.Sub(c))
		}
		if err := mdl.WriteMDL(filepath.Join(valve, groveFile(i))); err != nil {
			return err
		}
	}
	return nil
}

func init() {
	register(feature{
		name: "hillpines",

		views: []mapkit.View{view("hillpines", -1900, 0, 220, -2600, 700, 300)},
	})
}
