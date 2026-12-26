package main

import (
	"bytes"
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

func putSnowF32(b []byte, off int, value float64) {
	binary.LittleEndian.PutUint32(b[off:], math.Float32bits(float32(value)))
}

// Each bone in this particular rig translates independently under a stationary
// root. Offset its phase per cell and bound the entire interpolated trajectory.
func crossingMotion(data []byte, rng *rand.Rand, seq int) []snowBounds {
	n, start := snowI32(data, 140), snowI32(data, 144)
	frames, anim := snowI32(data, seq+56), snowI32(data, seq+124)
	result := make([]snowBounds, n)
	for i := range n {
		bone := start + i*112
		phase := rng.IntN(frames - 1)
		for d := range 3 {
			base, scale := snowF32(data, bone+64+4*d), snowF32(data, bone+88+4*d)
			lo, hi := base, base
			table := anim + i*12
			offset := int(binary.LittleEndian.Uint16(data[table+2*d:]))
			if offset != 0 {
				first := table + offset + 2
				// Full run of uncompressed short keyframes; the last repeats the first.
				lo, hi = math.Inf(1), math.Inf(-1)
				for f := range frames {
					index := first + 2*((f+phase)%(frames-1))
					v := binary.LittleEndian.Uint16(crossingRig[index:])
					binary.LittleEndian.PutUint16(data[first+2*f:], v)
					pos := base + float64(int16(v))*scale //nolint:gosec // GoldSrc stores signed 16-bit keyframes.
					lo, hi = min(lo, pos), max(hi, pos)
				}
			}
			result[i].lo[d], result[i].hi[d] = lo, hi
		}
	}
	return result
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

func placeCrossingFlake(data []byte, off int, motion snowBounds, origin mapkit.V3, dx, dy, bottom, top float64, rng *rand.Rand, masks snowCover) snowBounds {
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
	masked := rng.Float64() > dx*dy/(640*864) || touchesSnowShelter(swept, origin, masks)
	for i, p := range shape {
		if masked {
			p = shape[0] // Collapse the flake while keeping the original mesh indices.
		}
		for d, v := range p.Add(shift) {
			putSnowF32(data, off+(i*3+d)*4, v)
		}
	}
	return swept
}

func crossingCell(name string, origin mapkit.V3, dx, dy, bottom, top float64, seed uint64, masks snowCover) []byte {
	data := bytes.Clone(crossingRig)
	clear(data[8:72])
	copy(data[8:72], name)
	rng := rand.New(rand.NewPCG(seed, 7)) //nolint:gosec // Deterministic weather, not security.
	seq := snowI32(data, 168)
	motion := crossingMotion(data, rng, seq)
	bounds := emptySnowBounds()
	parts, start := snowI32(data, 204), snowI32(data, 208)
	for i := range parts {
		part := start + 76*i
		models, first := snowI32(data, part+64), snowI32(data, part+72)
		for j := range models {
			model := first + j*112
			count, bones, vertex := snowI32(data, model+80), snowI32(data, model+84), snowI32(data, model+88)
			for k := 0; k < count; k += 5 {
				sweep := placeCrossingFlake(data, vertex+12*k, motion[data[bones+k]], origin, dx, dy, bottom, top, rng, masks)
				bounds.add(sweep.lo)
				bounds.add(sweep.hi)
			}
		}
	}
	for _, off := range []int{88, 112, seq + 96} {
		for d := range 3 {
			putSnowF32(data, off+4*d, bounds.lo[d]-4)
			putSnowF32(data, off+12+4*d, bounds.hi[d]+4)
		}
	}
	return data
}
