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
