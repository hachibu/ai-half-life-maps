package main

import "math"

// arcadeLoop is 8 s: a low hum of cabinets under random square-wave bleeps (a pentatonic scale), a few coins and soft thumps.
func arcadeLoop() []float64 {
	n := 8 * int(fsr)
	x := make([]float64, n)
	r := seeded(1990)
	for i := range x {
		t := float64(i) / fsr
		x[i] = 0.1*math.Sin(2*math.Pi*60*t) + 0.05*math.Sin(2*math.Pi*120*t)
	}
	scale := []float64{0, 3, 5, 7, 10, 12, 15, 17}
	for range 44 { // bleeps
		t0 := r.Float64() * 7.6
		f0 := note(69 + scale[r.IntN(len(scale))])
		slide := (r.Float64() - 0.5) * 600
		l := 0.05 + r.Float64()*0.12
		for i := range int(l * fsr) {
			t := float64(i) / fsr
			f := f0 + slide*t/l
			sq := 1.0
			if math.Mod(f*t, 1) > 0.5 {
				sq = -1
			}
			if k := int(t0*fsr) + i; k < n {
				x[k] += 0.1 * sq * math.Exp(-t*6) * min(t/0.004, 1)
			}
		}
	}
	for _, t0 := range []float64{1.3, 4.9, 6.6} { // coins
		for i := range int(math.Round(0.35 * fsr)) {
			t := float64(i) / fsr
			v := math.Sin(2*math.Pi*1318*t) + 0.7*math.Sin(2*math.Pi*1760*t)
			if k := int(t0*fsr) + i; k < n {
				x[k] += 0.09 * v * math.Exp(-t*11)
			}
		}
	}
	for _, t0 := range []float64{2.2, 5.7} { // a thump
		for i := range int(math.Round(0.25 * fsr)) {
			t := float64(i) / fsr
			if k := int(t0*fsr) + i; k < n {
				x[k] += 0.25 * math.Sin(2*math.Pi*(70*t-50*t*t)) * math.Exp(-t*12)
			}
		}
	}
	return normalise(x, 0.6)
}
