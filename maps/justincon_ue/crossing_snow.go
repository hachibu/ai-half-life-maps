package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"math/rand/v2"

	"halflifemaps/tools/mapkit"
)

// crossingRig is Prairie Crossing's original animated flake model.
// Each of its two submodels holds five-vertex flakes animated over 73 frames.
//
//go:embed crossing_weather/flake_rig.mdl
var crossingRig []byte

// The MDL layout below is specific to this rig, including its uncompressed
// animation tracks and five-vertex flakes. Reject any other input before indexing it.
var errCrossingRig = errors.New("unexpected Prairie Crossing flake rig")

func checkCrossingRig() error {
	const expected = "6030016d35a8f139a4c7cd0502541b0de1e4e36504ae66c7185d6150a55bfdbd"
	sum := sha256.Sum256(crossingRig)
	if hex.EncodeToString(sum[:]) != expected {
		return errCrossingRig
	}
	return nil
}

type snowBounds struct{ lo, hi mapkit.V3 }

func emptySnowBounds() snowBounds {
	n := math.Inf(1)
	return snowBounds{mapkit.V3{n, n, n}, mapkit.V3{-n, -n, -n}}
}

func (b *snowBounds) add(p mapkit.V3) {
	for d := range 3 {
		b.lo[d] = min(b.lo[d], p[d])
		b.hi[d] = max(b.hi[d], p[d])
	}
}

func snowI32(b []byte, off int) int {
	return int(binary.LittleEndian.Uint32(b[off:]))
}

func snowF32(b []byte, off int) float64 {
	return float64(math.Float32frombits(binary.LittleEndian.Uint32(b[off:])))
}

// The rig's bones translate independently under a fixed identity root.
// Decode one seed per original cell so its phases and subsequent placement
// draws are identical before and after pairing. Linear interpolation never
// leaves the box enclosing the keyframes.
func crossingMotion(rng *rand.Rand) ([][]mapkit.V3, []snowBounds) {
	data := crossingRig
	n, start, seq := snowI32(data, 140), snowI32(data, 144), snowI32(data, 168)
	frames, anim := snowI32(data, seq+56), snowI32(data, seq+124)
	tracks := make([][]mapkit.V3, n)
	result := make([]snowBounds, n)
	for i := range n {
		bone, table := start+i*112, anim+i*12
		phase := rng.IntN(frames - 1)
		tracks[i] = make([]mapkit.V3, frames)
		for d := range 3 {
			base, scale := snowF32(data, bone+64+4*d), snowF32(data, bone+88+4*d)
			offset := int(binary.LittleEndian.Uint16(data[table+2*d:]))
			for f := range frames {
				v := base
				if offset != 0 {
					// Full run of uncompressed shorts. Last frame repeats the first.
					at := table + offset + 2 + 2*((f+phase)%(frames-1))
					steps := int16(binary.LittleEndian.Uint16(data[at:])) //nolint:gosec // GoldSrc animation keys are signed shorts.
					v += float64(steps) * scale
				}
				tracks[i][f][d] = v
			}
		}
		result[i] = emptySnowBounds()
		for _, p := range tracks[i] {
			result[i].add(p)
		}
	}
	return tracks, result
}

func touchesSnowShelter(b snowBounds, origin mapkit.V3, masks snowCover) bool {
	lo, hi := b.lo.Add(origin), b.hi.Add(origin)
	if hi[2] < masks.bottom-4 {
		return false
	}
	for _, s := range masks.regions {
		if hi[0] >= s.r[0]-4 && lo[0] <= s.r[2]+4 && hi[1] >= s.r[1]-4 &&
			lo[1] <= s.r[3]+4 && lo[2] <= s.top+4 {
			return true
		}
	}
	return false
}

func placeCrossingFlake(off int, motion snowBounds, origin mapkit.V3, dx, dy, bottom, top float64, rng *rand.Rand, masks snowCover) ([5]mapkit.V3, bool) {
	var shape [5]mapkit.V3
	var center mapkit.V3
	for i := range shape {
		for axis := range 3 {
			shape[i][axis] = snowF32(crossingRig, off+(i*3+axis)*4)
		}
		center = center.Add(shape[i])
	}
	center = center.Div(5)
	swept := emptySnowBounds()
	for i := range shape {
		shape[i] = shape[i].Sub(center).Mul(1.08)
		swept.add(motion.lo.Add(shape[i]))
		swept.add(motion.hi.Add(shape[i]))
	}
	// Prairie Crossing's cells are 640 x 864, covering z=3..634. Preserve
	// density on the differently sized blocks of this map.
	middle := mapkit.V3{
		(rng.Float64() - 0.5) * dx,
		(rng.Float64() - 0.5) * dy,
		bottom + (swept.hi[2]-swept.lo[2])/2 + rng.Float64()*(top-bottom-(swept.hi[2]-swept.lo[2])) - origin[2],
	}
	shift := middle.Sub(swept.lo.Add(swept.hi).Mul(0.5))
	swept.lo, swept.hi = swept.lo.Add(shift), swept.hi.Add(shift)
	if rng.Float64() > dx*dy/(640*864) || touchesSnowShelter(swept, origin, masks) {
		return shape, false
	}
	for i := range shape {
		shape[i] = shape[i].Add(shift)
	}
	return shape, true
}

// Keep the original fullbright ramp, including each flake's UVs. The pinned
// model has one mesh per part and a strip per 14 flakes, with eight corners
// per flake and two degenerate vertices between neighbours.
func crossingTexture() mapkit.MDLTexture {
	data := crossingRig
	header := snowI32(data, 184)
	w, h, at := snowI32(data, header+68), snowI32(data, header+72), snowI32(data, header+76)
	tex := mapkit.MDLTexture{Name: "snow illumination", Flags: snowI32(data, header+64), W: w, H: h, Pix: data[at : at+w*h]}
	palette := data[at+w*h:]
	for i := range tex.Pal {
		copy(tex.Pal[i][:], palette[3*i:3*i+3])
	}
	return tex
}

// Empty flakes no longer tax the client. Chain the remaining triangles into
// strips of up to 64 flakes like mapkit.Snowfall, preserving winding and the
// original order, normal (+Z), bone assignment and texture coordinates.
func appendCrossingFlake(part mapkit.MDLPart, points [5]mapkit.V3, bone, commands, index int, delta mapkit.V3) mapkit.MDLPart {
	const flakeCorners, bridge, perStrip = 8, 2, 14
	const stride = flakeCorners + bridge
	const stripBytes = 2 + 8*(perStrip*stride-bridge)
	start := commands + (index/perStrip)*stripBytes + 2 + (index%perStrip)*stride*8
	if len(part) == 0 || len(part[len(part)-1]) >= 64*stride-bridge {
		part = append(part, make(mapkit.MDLStrip, 0, 64*stride-bridge))
	}
	out := part[len(part)-1]
	for i := range flakeCorners {
		c := crossingRig[start+i*8:]
		v := mapkit.MDLVert{
			Bone: bone, Pos: points[int(binary.LittleEndian.Uint16(c))%5].Add(delta),
			S: int(binary.LittleEndian.Uint16(c[4:])), T: int(binary.LittleEndian.Uint16(c[6:])),
		}
		if i == 0 && len(out) > 0 {
			out = append(out, out[len(out)-1], v)
		}
		out = append(out, v)
	}
	part[len(part)-1] = out
	return part
}

func (cell snowPatch) add(m *mapkit.StudioModel, center mapkit.V3) {
	rng := rand.New(rand.NewPCG(cell.seed, 7)) //nolint:gosec // Deterministic weather.
	tracks, bounds := crossingMotion(rng)
	firstBone := len(m.Bones)
	m.Bones = append(m.Bones, tracks...)
	delta := cell.origin.Sub(center)
	data := crossingRig
	for i := range snowI32(data, 204) {
		body := snowI32(data, 208) + 76*i
		model := snowI32(data, body+72)
		commands := snowI32(data, snowI32(data, model+76)+4)
		count, bones, vertex := snowI32(data, model+80), snowI32(data, model+84), snowI32(data, model+88)
		var part mapkit.MDLPart
		for k := 0; k < count; k += 5 {
			bone := int(data[bones+k])
			shape, visible := placeCrossingFlake(vertex+12*k, bounds[bone], cell.origin, cell.dx, cell.dy, cell.bottom, cell.top, rng, cell.cover)
			if visible {
				part = appendCrossingFlake(part, shape, firstBone+bone, commands, k/5, delta)
			}
		}
		if len(part) > 0 {
			m.Parts = append(m.Parts, part)
		}
	}
}

// Two adjacent 59-bone rigs fit under GoldSrc's 128-bone cap. No bones
// or random streams are shared. Keep the original four submodels separate
// so even completely unmasked cells stay at 2,030 vertices per submodel.
func crossingPair(model string, left, right snowPatch, center mapkit.V3) ([]byte, error) {
	seq := snowI32(crossingRig, 168)
	m := &mapkit.StudioModel{Name: model, FPS: snowF32(crossingRig, seq+32), Frames: snowI32(crossingRig, seq+56), Tex: crossingTexture()}
	left.add(m, center)
	right.add(m, center)
	return m.Encode()
}
