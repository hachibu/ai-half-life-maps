package renderer

import (
	"math"
	"path/filepath"
	"testing"

	"halflifemaps/tools/mapkit"
)

// TestStudioRoundTrip writes a small model with mapkit and reads it back: bone offsets per frame (and between
// frames), triangles from the strips, and the texture colours.
func TestStudioRoundTrip(t *testing.T) {
	m := &mapkit.StudioModel{Name: "t.mdl", FPS: 8, Frames: 3, Bones: [][]mapkit.V3{
		{{0, 0, 0}, {10, 0, -40}, {20, 0, -80}},
		{{0, 0, 0}, {0, 0, 0}, {0, 0, 0}},
	}}
	m.Tex = mapkit.MDLTexture{Name: "x", W: 2, H: 1, Pix: []byte{1, 2}}
	m.Tex.Pal[1], m.Tex.Pal[2] = [3]uint8{30, 60, 90}, [3]uint8{90, 120, 150}
	strip := func(bone int, c mapkit.V3) mapkit.MDLStrip {
		var s mapkit.MDLStrip
		for _, d := range []mapkit.V3{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {0, 0, 0}, {1, 0, 0}} {
			s = append(s, mapkit.MDLVert{Bone: bone, Pos: c.Add(d)})
		}
		return s
	}
	m.Parts = []mapkit.MDLPart{{strip(0, mapkit.V3{5, 6, 7})}, {strip(1, mapkit.V3{-5, 0, 100})}}
	path := filepath.Join(t.TempDir(), "t.mdl")
	if err := m.WriteMDL(path); err != nil {
		t.Fatal(err)
	}
	s, err := ReadStudio(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Frames != 3 || s.FPS != 8 || !s.Loop || len(s.tris) != 8 {
		t.Fatalf("frames %d fps %v loop %v tris %d", s.Frames, s.FPS, s.Loop, len(s.tris))
	}
	near := func(a, b [3]float64) bool {
		return math.Abs(a[0]-b[0]) < 0.01 && math.Abs(a[1]-b[1]) < 0.01 && math.Abs(a[2]-b[2]) < 0.01
	}
	// t = 0.1875 s at 8 fps is frame 1.5: halfway between (10,0,-40) and (20,0,-80)
	vs, cols := s.WorldTris(0.1875, 1, [3]float64{100, 0, 0})
	if want := [3]float64{100 + 5 + 15, 6, 7 - 60}; !near(vs[0][0], want) {
		t.Fatalf("moving corner at %v, want %v", vs[0][0], want)
	}
	if want := [3]float64{100 - 5, 0, 100}; !near(vs[4][0], want) {
		t.Fatalf("still corner at %v, want %v", vs[4][0], want)
	}
	if cols[0] != [3]float64{30, 60, 90} {
		t.Fatalf("colour %v", cols[0])
	}
	// looping: frame 2 wraps to frame 0 (t = 0.25 s is frame 2 = frame 0)
	vs, _ = s.WorldTris(0.25, 1, [3]float64{})
	if want := [3]float64{5, 6, 7}; !near(vs[0][0], want) {
		t.Fatalf("wrapped corner at %v, want %v", vs[0][0], want)
	}
}
