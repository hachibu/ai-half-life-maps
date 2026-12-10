package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

// The pines on the distant hills are studio models, not brushes: forty three-tier brush pines in open ground cost
// about 700 BSP leafs (the map is near the 8,192 limit), a model costs none. They are scenery behind the player
// clip wall, so they have no solid. Three sizes cover the range of scales hills() picks.

// hillPineScales are the sizes the models come in; a pine takes the nearest.
var hillPineScales = []float64{1, 1.3, 1.6}

// Bark uses the first texture strip. The three evergreen panels carry directional shade and snow on the needles.
const hpNeedles, hpBark = 0, 32

func hillPineTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "hillpine.bmp", W: 256, H: 64, Pix: make([]byte, 256*64), Flags: mapkit.MDLFullbright}
	band := func(base, n int, dark, bright [3]float64) {
		for i := range n {
			k := float64(i) / float64(n-1)
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	band(hpNeedles, 32, [3]float64{14, 38, 24}, [3]float64{40, 80, 50}) // same needles as the in-town PINE texture
	band(hpBark, 8, [3]float64{40, 28, 20}, [3]float64{100, 76, 54})
	r := tx.Seeded("snow on hill pine needles")
	for i, color := range [][3]uint8{{114, 129, 140}, {162, 173, 186}, {210, 217, 232}} {
		t.Pal[40+i] = color
	}
	for y := range t.H {
		for x := range 64 {
			t.Pix[y*t.W+x] = byte(x)
			shade, snow := r.IntN(12), r.Float64() < 0.14
			for face := range 3 {
				color := hpNeedles + 4 + face*8 + shade
				if snow && x > 1 && x < 62 && y > 1 && y < 62 {
					color = 40 + face
				}
				t.Pix[y*t.W+(face+1)*64+x] = byte(color)
			}
		}
	}
	return t
}

// hillPineModel is treeAt's pine (a trunk and three cones) at scale s, its foot at the origin; the trunk reaches
// 24 units down, so a pine on a slope never floats.
func hillPineModel(s float64) *mapkit.StudioModel {
	m := &smMesh{turn: func(p mapkit.V3) mapkit.V3 { return p }}
	const segs = 8
	trunk := func(r, z0, z1 float64) {
		p := func(j int, z float64) mapkit.V3 {
			a := 2 * math.Pi * float64(j) / segs
			return mapkit.V3{r * math.Cos(a), r * math.Sin(a), z}
		}
		for j := range segs {
			a, b, c, d := p(j, z0), p(j+1, z0), p(j+1, z1), p(j, z1)
			mid := 2 * math.Pi * (float64(j) + 0.5) / segs
			n := mapkit.V3{math.Cos(mid), math.Sin(mid), 0}
			m.tri(a, b, c, n, hpBark)
			m.tri(a, c, d, n, hpBark)
		}
	}
	trunk(8, -24, 40*s)
	m.piece()
	for _, t := range [][3]float64{{36, 70, 190}, {120, 52, 260}, {190, 34, 320}} { // z0, radius, apex
		z0, r, apex := t[0]*s, t[1]*s, t[2]*s
		top := mapkit.V3{0, 0, apex}
		for j := range segs {
			a0, a1 := 2*math.Pi*float64(j)/segs, 2*math.Pi*float64(j+1)/segs
			a := mapkit.V3{r * math.Cos(a0), r * math.Sin(a0), z0}
			b := mapkit.V3{r * math.Cos(a1), r * math.Sin(a1), z0}
			mid := (a0 + a1) / 2
			n := mapkit.V3{math.Cos(mid) * (apex - z0), math.Sin(mid) * (apex - z0), r}.Unit()
			sector := 1 + int(math.Round(2*max(0, n.Dot(smLight))))
			u := sector * 64
			va := mapkit.MDLVert{Pos: a, S: u, T: 63}
			vb := mapkit.MDLVert{Pos: b, S: u + 63, T: 63}
			vt := mapkit.MDLVert{Pos: top, S: u + 32, T: 0}
			m.cur = append(m.cur, mapkit.MDLStrip{va, vb, vt}, mapkit.MDLStrip{va, vt, vb})
		}
		m.piece()
	}
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{
		Name: hillPineName(s), FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: hillPineTexture(), Parts: m.parts,
	}
}

func hillPineName(s float64) string { return fmt.Sprintf("hillpine_%d.mdl", int(math.Round(s*10))) }

// hillPine places one pine at (x, y, z) with scale s (any value; it takes the nearest size).
func (g *gen) hillPine(x, y, z, s float64) {
	best := hillPineScales[0]
	for _, c := range hillPineScales {
		if math.Abs(c-s) < math.Abs(best-s) {
			best = c
		}
	}
	g.point("env_sprite", x, y, z, "model", "models/justincon_2026/"+hillPineName(best), "spawnflags", 1,
		"rendermode", 0, "renderamt", 255, "framerate", 1)
}

func init() {
	register(feature{
		name: "hillpines",
		models: func(valve string) error {
			for _, s := range hillPineScales {
				if err := hillPineModel(s).WriteMDL(filepath.Join(valve, "models", "justincon_2026", hillPineName(s))); err != nil {
					return err
				}
			}
			return nil
		},
		views: []mapkit.View{view("hillpines", -1900, 0, 220, -2600, 700, 300)},
	})
}
