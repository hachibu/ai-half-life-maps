package main

import (
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

// Check the generated MDL, including the writer's short-key quantization.
// mapkit stores each animated axis as a single uncompressed run.
func encodedSnowMotion(t *testing.T, data []byte) []snowBounds {
	t.Helper()
	seq := snowI32(data, 168)
	frames, anim := snowI32(data, seq+56), snowI32(data, seq+124)
	if frames != 73 || snowF32(data, seq+32) != 27 || snowI32(data, seq+36) != 1 {
		t.Fatal("snow must loop at the Prairie Crossing frame rate")
	}
	bounds := make([]snowBounds, snowI32(data, 140))
	if len(bounds) != 118 || snowI32(data, 204) != 4 {
		t.Fatal("missing half of a paired snow model")
	}
	for i := range bounds {
		bone, table := snowI32(data, 144)+112*i, anim+12*i
		for d := range 3 {
			base, scale := snowF32(data, bone+64+4*d), snowF32(data, bone+88+4*d)
			offset := int(binary.LittleEndian.Uint16(data[table+2*d:]))
			lo, hi := base, base
			if offset != 0 {
				run := data[table+offset:]
				if int(run[0]) != frames || int(run[1]) != frames || binary.LittleEndian.Uint16(run[2:]) != binary.LittleEndian.Uint16(run[2*frames:]) {
					t.Fatalf("broken animation seam on bone %d, axis %d", i, d)
				}
				for f := range frames {
					v := int16(binary.LittleEndian.Uint16(run[2+2*f:])) //nolint:gosec // Stored signed short.
					p := base + float64(v)*scale
					lo, hi = min(lo, p), max(hi, p)
				}
			}
			bounds[i].lo[d], bounds[i].hi[d] = lo, hi
		}
	}
	return bounds
}

// Each five-corner flake has a single translating bone. Its swept box
// contains all interpolated poses, not just the frame sampled for a view.
func checkSnowPair(t *testing.T, cell crossingSnowCell, origin mapkit.V3, cover snowCover) int {
	t.Helper()
	data := cell.data
	motion := encodedSnowMotion(t, data)
	count := 0
	for part := range snowI32(data, 204) {
		body := snowI32(data, 208) + 76*part
		m := snowI32(data, body+72)
		n, bones, verts := snowI32(data, m+80), snowI32(data, m+84), snowI32(data, m+88)
		if n == 0 || n > mapkit.MDLMaxVerts || n%5 != 0 {
			t.Fatalf("%s part %d has %d vertices", cell.name, part, n)
		}
		for k := 0; k < n; k += 5 {
			sweep := emptySnowBounds()
			bone := data[bones+k]
			for j := range 5 {
				if data[bones+k+j] != bone {
					t.Fatalf("%s flake spans multiple bones", cell.name)
				}
				v := verts + (k+j)*12
				p := mapkit.V3{snowF32(data, v), snowF32(data, v+4), snowF32(data, v+8)}
				sweep.add(p.Add(motion[bone].lo))
				sweep.add(p.Add(motion[bone].hi))
			}
			if touchesSnowShelter(sweep, origin, cover) {
				t.Fatalf("%s flake %d crosses a shelter: %v..%v", cell.name, count, sweep.lo.Add(origin), sweep.hi.Add(origin))
			}
			count++
		}
	}
	return count
}

func TestPairedSnowCoverage(t *testing.T) {
	sizes := make(map[string][2]int)
	for _, entry := range textureList() {
		sizes[entry.Name] = [2]int{64, 64}
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	if err := g.weatherSnow(); err != nil {
		t.Fatal(err)
	}
	sprites := map[string]bspfile.Entity{}
	drifts := 0
	for _, e := range bspfile.ParseEntities(strings.Join(g.ents, "")) {
		if e.Get("classname") != "env_sprite" {
			continue
		}
		group := e.Get("targetname")
		if group != driftGroup && group != flakeGroup {
			continue
		}
		if group == driftGroup {
			drifts++
			if e.Get("spawnflags") != "0" || e.Get("framerate") != "1.67" {
				t.Fatal("drifts must launch separately")
			}
		}
		sprites[e.Get("model")] = e
	}
	if len(g.snowModels) != 34 || len(sprites) != 34 || drifts != 6 {
		t.Fatalf("got %d files, %d sprites and %d drifts", len(g.snowModels), len(sprites), drifts)
	}
	street, flight := snowCover{regions: shelters()}, flightCabinCover()
	flakes := 0
	for _, cell := range g.snowModels {
		e := sprites[snowDir+"/"+cell.name]
		var origin mapkit.V3
		if _, err := fmt.Sscan(e.Get("origin"), &origin[0], &origin[1], &origin[2]); err != nil {
			t.Fatal(err)
		}
		cover := street
		if strings.HasPrefix(cell.name, "pair_air") {
			cover = flight
		}
		flakes += checkSnowPair(t, cell, origin, cover)
	}
	if flakes < 39000 {
		t.Fatalf("expected the full neighbourhood storm, got %d flakes", flakes)
	}
}
