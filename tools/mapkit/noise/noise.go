// Package noise is the noise the maps and textures use, on top of FastNoiseLite
// (https://github.com/Auburn/FastNoiseLite, MIT, by Jordan Peck), whose OpenSimplex2 comes from its author's
// reference. Maps and textures call this package, never FastNoiseLite directly, so it can be swapped or upgraded
// in one place.
package noise

import (
	"math"

	fastnoise "github.com/Auburn/FastNoiseLite/Go"
)

// fbm is OpenSimplex2 fractal noise (fBm): octaves each at twice the frequency and half the strength of the one
// before, one feature per unit in the first octave. Values are about -1..1.
func fbm(seed int64, octaves int) *fastnoise.State[float64] {
	n := fastnoise.New[float64]()
	n.Seed = int(seed)
	n.Frequency = 1
	n.Octaves = max(1, octaves)
	n.Lacunarity = 2
	n.Gain = 0.5
	n.NoiseType(fastnoise.OpenSimplex2)
	n.FractalType(fastnoise.FractalFBm)
	return n
}

// Fractal is OpenSimplex2 fBm at (x, y) with features about one unit across in the first octave, about -1..1.
func Fractal(seed int64, x, y float64, octaves int) float64 {
	return fbm(seed, octaves).GetNoise2D(x, y)
}

// Tiler samples seamless fractal noise for a texture tile. Make one per texture with NewTiler.
type Tiler struct {
	n      *fastnoise.State[float64]
	cx, cy float64
}

// NewTiler makes a Tiler with cx x cy features across the tile in the first octave (unequal cx and cy stretch it:
// grain, streaks).
func NewTiler(seed int64, cx, cy, octaves int) *Tiler {
	return &Tiler{fbm(seed, octaves), float64(cx), float64(cy)}
}

// At is the noise at (u, v), each 0..1 across the tile, about -1..1. It wraps at both edges: the field is blended
// with copies of itself shifted by one tile, weighted by the distance to each edge, and rescaled so the blend keeps
// the same spread as a single sample.
func (t *Tiler) At(u, v float64) float64 {
	x, y := u*t.cx, v*t.cy
	w00, w10, w01, w11 := (1-u)*(1-v), u*(1-v), (1-u)*v, u*v
	s := w00*t.n.GetNoise2D(x, y) + w10*t.n.GetNoise2D(x-t.cx, y) +
		w01*t.n.GetNoise2D(x, y-t.cy) + w11*t.n.GetNoise2D(x-t.cx, y-t.cy)
	return s / math.Sqrt(w00*w00+w10*w10+w01*w01+w11*w11)
}
