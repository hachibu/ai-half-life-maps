package mapkit

import "testing"

// TestSnowfallKeepsOut builds snow over a small yard with one roofed room and checks that no flake corner ever
// enters the room or the ground (at every keyframe), and that the models stay within the engine's limits.
func TestSnowfallKeepsOut(t *testing.T) {
	room := [4]float64{-100, -100, 100, 100} // walls up to z 128, roof slab 128..144
	in := func(x, y, grow float64) bool {
		return room[0]-grow <= x && x <= room[2]+grow && room[1]-grow <= y && y <= room[3]+grow
	}
	sf := Snowfall{
		X0: -512, Y0: -512, X1: 512, Y1: 512, Top: 600, Sector: 512, Flakes: 3000, Loop: 4, Frames: 17, Bones: 16,
		Fall: [2]float64{50, 80}, Wind: V3{30, 0, 0}, WindJitter: 5, Sway: 8, Size: [2]float64{2, 3}, Seed: 1,
		End: func(x, y float64) (float64, float64, bool) {
			switch {
			case in(x, y, -6):
				return 131, 141, true
			case in(x, y, 6):
				return 0, 0, false
			}
			return -40, -4, true
		},
		Bad: func(p V3) bool { return p[2] < -44 || (p[2] < 130 && in(p[0], p[1], 4)) },
	}
	ms, err := sf.Build()
	if err != nil {
		t.Fatal(err)
	}
	copies := 0
	for _, m := range ms {
		copies += m.Copies
		if _, err := m.Model.Encode(); err != nil {
			t.Fatal(err)
		}
		for _, part := range m.Model.Parts {
			for _, st := range part {
				for _, v := range st {
					for f, off := range m.Model.Bones[v.Bone] {
						p := v.Pos.Add(m.Origin).Add(off)
						// corners sit up to 1.1 units from the flake centre the rules were checked at
						if p[2] < -46 || (p[2] < 128 && in(p[0], p[1], 2)) {
							t.Fatalf("flake corner at %v in frame %d", p, f)
						}
					}
				}
			}
		}
	}
	if copies < sf.Flakes {
		t.Fatalf("placed %d of %d flakes", copies, sf.Flakes)
	}
}
