package renderer

import (
	"math"
	"testing"

	"halflifemaps/tools/bspfile"
)

// TestFiltering checks the game-style filtering: mip levels average, bilinear sampling blends and wraps,
// the level rises with distance, and lightmaps blend between samples.
func TestFiltering(t *testing.T) {
	tex := &bspfile.Texture{W: 2, H: 2, Pixels: []byte{0, 1, 1, 0}}
	tex.Palette[1] = [3]byte{200, 100, 0}
	m := mipChain(tex)
	if len(m) != 2 || m[1].rgb[0] != 100 || m[1].rgb[1] != 50 {
		t.Fatalf("mip levels %d, level 1 %v", len(m), m[1].rgb)
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	// texel centres give the texel; the boundary between two texels gives their average; it wraps at the edge
	if c := texel(m, 1.5, 0.5, 0); !near(c[0], 200) {
		t.Fatalf("centre %v", c)
	}
	if c := texel(m, 1, 0.5, 0); !near(c[0], 100) {
		t.Fatalf("boundary %v", c)
	}
	if c := texel(m, 2, 0.5, 0); !near(c[0], 100) {
		t.Fatalf("wrap %v", c)
	}
	if lod(1, 1) != 0 || lod(4, 4) != 2 || lod(1, 16) != 0 || lod(1, 64) != 2 {
		t.Fatalf("lod %v %v %v %v", lod(1, 1), lod(4, 4), lod(1, 16), lod(1, 64))
	}
	lm := &lightmap{w: 2, h: 1, rgb: [][3]float64{{0, 0, 0}, {128, 64, 32}}}
	if l := lm.light(8, 0); !near(l[0], 64) || !near(l[2], 16) {
		t.Fatalf("light halfway %v", l)
	}
	if l := lm.light(40, 0); !near(l[0], 128) {
		t.Fatalf("light clamps %v", l)
	}
}

// TestLightStyles covers the spawn defaults in the BSP entity lump, including two lights that share a style.
func TestLightStyles(t *testing.T) {
	entities := bspfile.ParseEntities(`
{"classname" "light" "targetname" "on" "style" "32"}
{"classname" "light_spot" "targetname" "off" "style" "33" "spawnflags" "3" "pattern" "z"}
{"classname" "light_environment" "targetname" "pulse" "style" "34" "pattern" "am"}
{"classname" "light" "targetname" "shared" "style" "35" "spawnflags" "1"}
{"classname" "light" "targetname" "shared" "style" "35"}
{"classname" "light" "style" "36" "spawnflags" "1"}
{"classname" "func_button" "targetname" "button" "style" "37" "spawnflags" "1"}
{"classname" "light" "targetname" "static" "style" "0" "spawnflags" "1"}
`)
	scales := initialLightScales(entities)
	for style, want := range map[int]float64{0: 1, 4: 0.5, 32: 1, 33: 0, 34: 0.5, 35: 1, 36: 1, 37: 1, 63: 0} {
		if scales[style] != want {
			t.Errorf("style %d scale = %v, want %v", style, scales[style], want)
		}
	}
}

func TestFaceLightmap(t *testing.T) {
	ex := &bspfile.Extent{Min: [2]int{16, -32}, Size: [2]int{16, 0}} // two RGB samples per layer
	data := []byte{
		99, 99, // previous face
		10, 20, 30, 40, 50, 60, // static
		99, 99, 99, 99, 99, 99, // off
		20, 40, 60, 100, 200, 240, // on
		2, 4, 6, 8, 10, 12, // half strength
	}
	scales := initialLightScales(nil)
	scales[33], scales[34] = 0, 0.5
	for _, tc := range []struct {
		name   string
		styles [4]byte
		want   [2][3]float64
	}{
		{"single static layer", [4]byte{0, 255, 32, 33}, [2][3]float64{{10, 20, 30}, {40, 50, 60}}},
		// SDHLT removes all-black layers. Their offset can point at the next face.
		{"no stored layers", [4]byte{255, 255, 255, 255}, [2][3]float64{}},
		{"off as only layer", [4]byte{33, 255, 255, 255}, [2][3]float64{}},
		{"all slots", [4]byte{0, 33, 32, 34}, [2][3]float64{{31, 62, 93}, {144, 255, 255}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lm := faceLightmap(bspfile.Face{LightOfs: 2, Styles: tc.styles}, ex, data, &scales)
			if lm.w != 2 || lm.h != 1 || lm.smin != 16 || lm.tmin != -32 {
				t.Fatalf("bad lightmap extent: %+v", lm)
			}
			for i, want := range tc.want {
				if got := lm.rgb[i]; got != want {
					t.Errorf("sample %d = %v, want %v", i, got, want)
				}
			}
		})
	}
	if got := faceLightmap(bspfile.Face{LightOfs: -1}, ex, data, &scales); got != nil {
		t.Error("a face without samples received a lightmap")
	}
}
