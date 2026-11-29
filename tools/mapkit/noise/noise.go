// Package noise is OpenSimplex2 noise (the "fast" variant by K.jpg, https://github.com/KdotJPG/OpenSimplex2,
// CC0), ported from java/OpenSimplex2.java: 2D noise for heightmaps and 4D noise, which gives seamless tiles by
// walking two circles (Tile). Values match the Java reference (noise_test.go) so terrain and textures don't change
// when this code is tidied.
//
// Fractal and Tile add the usual octave sums on top.
package noise

import "math"

const (
	primeX         int64 = 0x5205402B9270C86F
	primeY         int64 = 0x598CD327003817B5
	primeZ         int64 = 0x5BCC226E9FA0BACB
	primeW         int64 = 0x56CC5227E58F554B
	hashMultiplier int64 = 0x53A3F72DEEC546F5
	seedOffset4D   int64 = 0xE83DC3E0DA7164D

	skew2D   = 0.366025403784439
	unskew2D = -0.21132486540518713

	nGrads2DExponent = 7
	nGrads4DExponent = 9
	nGrads2D         = 1 << nGrads2DExponent
	nGrads4D         = 1 << nGrads4DExponent

	normalizer2D = 0.01001634121365712
	normalizer4D = 0.0220065933241897

	rSquared2D float32 = 0.5
	rSquared4D float32 = 0.6
)

var (
	unskew4D      = float32(0.309016994374947)
	latticeStep4D = float32(0.2)
	gradients2D   = expand(grad2Base, nGrads2D*2, normalizer2D)
	gradients4D   = expand(grad4Base, nGrads4D*4, normalizer4D)
)

// expand normalizes a base gradient set and repeats it to fill n entries, as the Java static initializer does.
func expand(base []float32, n int, norm float64) []float32 {
	g := make([]float32, len(base))
	for i, v := range base {
		g[i] = float32(float64(v) / norm)
	}
	out := make([]float32, n)
	for i := range out {
		out[i] = g[i%len(g)]
	}
	return out
}

// Noise2 is 2D OpenSimplex2 noise at (x, y), roughly -1..1, with features about one unit across.
func Noise2(seed int64, x, y float64) float32 {
	s := skew2D * (x + y)
	return noise2Base(seed, x+s, y+s)
}

func noise2Base(seed int64, xs, ys float64) float32 {
	xsb, ysb := fastFloor(xs), fastFloor(ys)
	xi, yi := float32(xs-float64(xsb)), float32(ys-float64(ysb))
	xsbp, ysbp := int64(xsb)*primeX, int64(ysb)*primeY
	t := (xi + yi) * float32(unskew2D)
	dx0, dy0 := xi+t, yi+t

	var value float32
	a0 := rSquared2D - dx0*dx0 - dy0*dy0
	if a0 > 0 {
		value = (a0 * a0) * (a0 * a0) * grad2(seed, xsbp, ysbp, dx0, dy0)
	}
	a1 := float32(2*(1+2*unskew2D)*(1/unskew2D+2))*t + (float32(-2*(1+2*unskew2D)*(1+2*unskew2D)) + a0)
	if a1 > 0 {
		dx1 := dx0 - float32(1+2*unskew2D)
		dy1 := dy0 - float32(1+2*unskew2D)
		value += (a1 * a1) * (a1 * a1) * grad2(seed, xsbp+primeX, ysbp+primeY, dx1, dy1)
	}
	if dy0 > dx0 {
		dx2 := dx0 - float32(unskew2D)
		dy2 := dy0 - float32(unskew2D+1)
		if a2 := rSquared2D - dx2*dx2 - dy2*dy2; a2 > 0 {
			value += (a2 * a2) * (a2 * a2) * grad2(seed, xsbp, ysbp+primeY, dx2, dy2)
		}
	} else {
		dx2 := dx0 - float32(unskew2D+1)
		dy2 := dy0 - float32(unskew2D)
		if a2 := rSquared2D - dx2*dx2 - dy2*dy2; a2 > 0 {
			value += (a2 * a2) * (a2 * a2) * grad2(seed, xsbp+primeX, ysbp, dx2, dy2)
		}
	}
	return value
}

// Noise4 is 4D OpenSimplex2 noise with XY and ZW forming orthogonal planes (Java's noise4_ImproveXY_ImproveZW),
// roughly -1..1.
func Noise4(seed int64, x, y, z, w float64) float32 {
	s2 := (x+y)*-0.178275657951399372 + (z+w)*0.215623393288842828
	t2 := (z+w)*-0.403949762580207112 + (x+y)*-0.375199083010075342
	return noise4Base(seed, x+s2, y+s2, z+t2, w+t2)
}

func noise4Base(seed int64, xs, ys, zs, ws float64) float32 {
	xsb, ysb, zsb, wsb := fastFloor(xs), fastFloor(ys), fastFloor(zs), fastFloor(ws)
	xsi, ysi := float32(xs-float64(xsb)), float32(ys-float64(ysb))
	zsi, wsi := float32(zs-float64(zsb)), float32(ws-float64(wsb))

	siSum := (xsi + ysi) + (zsi + wsi)
	startingLattice := int(float64(siSum) * 1.25)
	seed += int64(startingLattice) * seedOffset4D

	off := float32(startingLattice) * -latticeStep4D
	xsi += off
	ysi += off
	zsi += off
	wsi += off
	ssi := (siSum + off*4) * unskew4D

	xsvp, ysvp, zsvp, wsvp := int64(xsb)*primeX, int64(ysb)*primeY, int64(zsb)*primeZ, int64(wsb)*primeW

	var value float32
	for i := 0; ; i++ {
		score0 := 1.0 + float64(ssi)*(-1.0/float64(unskew4D))
		switch {
		case xsi >= ysi && xsi >= zsi && xsi >= wsi && float64(xsi) >= score0:
			xsvp += primeX
			xsi--
			ssi -= unskew4D
		case ysi > xsi && ysi >= zsi && ysi >= wsi && float64(ysi) >= score0:
			ysvp += primeY
			ysi--
			ssi -= unskew4D
		case zsi > xsi && zsi > ysi && zsi >= wsi && float64(zsi) >= score0:
			zsvp += primeZ
			zsi--
			ssi -= unskew4D
		case wsi > xsi && wsi > ysi && wsi > zsi && float64(wsi) >= score0:
			wsvp += primeW
			wsi--
			ssi -= unskew4D
		}
		dx, dy, dz, dw := xsi+ssi, ysi+ssi, zsi+ssi, wsi+ssi
		if a := (dx*dx + dy*dy) + (dz*dz + dw*dw); a < rSquared4D {
			a -= rSquared4D
			a *= a
			value += a * a * grad4(seed, xsvp, ysvp, zsvp, wsvp, dx, dy, dz, dw)
		}
		if i == 4 {
			break
		}
		xsi += latticeStep4D
		ysi += latticeStep4D
		zsi += latticeStep4D
		wsi += latticeStep4D
		ssi += latticeStep4D * 4 * unskew4D
		seed -= seedOffset4D
		if i == startingLattice {
			xsvp -= primeX
			ysvp -= primeY
			zsvp -= primeZ
			wsvp -= primeW
			seed += seedOffset4D * 5
		}
	}
	return value
}

func grad2(seed, xsvp, ysvp int64, dx, dy float32) float32 {
	hash := seed ^ xsvp ^ ysvp
	hash *= hashMultiplier
	hash ^= hash >> (64 - nGrads2DExponent + 1)
	gi := int(int32(hash)) & ((nGrads2D - 1) << 1) //nolint:gosec // the reference keeps the low 32 bits
	return gradients2D[gi]*dx + gradients2D[gi|1]*dy
}

func grad4(seed, xsvp, ysvp, zsvp, wsvp int64, dx, dy, dz, dw float32) float32 {
	hash := seed ^ (xsvp ^ ysvp) ^ (zsvp ^ wsvp)
	hash *= hashMultiplier
	hash ^= hash >> (64 - nGrads4DExponent + 2)
	gi := int(int32(hash)) & ((nGrads4D - 1) << 2) //nolint:gosec // the reference keeps the low 32 bits
	return (gradients4D[gi]*dx + gradients4D[gi|1]*dy) + (gradients4D[gi|2]*dz + gradients4D[gi|3]*dw)
}

func fastFloor(x float64) int {
	xi := int(int32(x)) // as Java's (int) cast
	if x < float64(xi) {
		return xi - 1
	}
	return xi
}

// Fractal is octaves of Noise2 at (x, y), each at twice the frequency (lacunarity 2) and half the strength
// (gain 0.5) of the one before, scaled back to about -1..1. Each octave gets its own seed.
func Fractal(seed int64, x, y float64, octaves int) float64 {
	sum, amp, total, f := 0.0, 1.0, 0.0, 1.0
	for o := range octaves {
		sum += amp * float64(Noise2(seed+int64(o), x*f, y*f))
		total += amp
		amp *= 0.5
		f *= 2
	}
	return sum / total
}

// Tile is seamless fractal noise for a texture: u and v run 0..1 across the tile and wrap, with cx x cy features
// across it in the first octave (unequal cx and cy stretch it). Each axis walks a circle in 4D, so both edges meet.
// About -1..1.
func Tile(seed int64, u, v float64, cx, cy, octaves int) float64 {
	sum, amp, total := 0.0, 1.0, 0.0
	for o := range octaves {
		rx := float64(cx<<o) / (2 * math.Pi)
		ry := float64(cy<<o) / (2 * math.Pi)
		a, b := 2*math.Pi*u, 2*math.Pi*v
		sum += amp * float64(Noise4(seed+int64(o), rx*math.Cos(a), rx*math.Sin(a), ry*math.Cos(b), ry*math.Sin(b)))
		total += amp
		amp *= 0.5
	}
	return sum / total
}
