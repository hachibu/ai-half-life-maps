package main

import "math"

// The basements' ambient loops (22050 Hz mono, whole cycles so they loop): the arcade's bleeps and coins, a boiler's rumble and
// tick, a cooler's compressor hum and a fluorescent tube's buzz. They play quietly in a small radius round the room's middle.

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

// boilerLoop is 6 s: a low rumble that swells slowly, a whoosh of burner flame every three seconds and a tick of cooling pipes.
func boilerLoop() []float64 {
	n := 6 * int(fsr)
	rumble := loopNoise(n, 35, 150, 11)
	flame := loopNoise(n, 300, 1400, 12)
	x := make([]float64, n)
	for i := range x {
		t := float64(i) / fsr
		swell := 0.6 + 0.4*math.Sin(2*math.Pi*t/6)
		burn := math.Pow(0.5+0.5*math.Sin(2*math.Pi*t/3-1.2), 6)
		x[i] = rumble[i]*swell*0.9 + flame[i]*burn*0.35 + 0.15*math.Sin(2*math.Pi*50*t)
	}
	for _, t0 := range []float64{0.9, 2.4, 4.7} { // ticks
		for i := range int(math.Round(0.05 * fsr)) {
			t := float64(i) / fsr
			x[int(t0*fsr)+i] += 0.35 * math.Sin(2*math.Pi*1900*t) * math.Exp(-t*120)
		}
	}
	return normalise(x, 0.55)
}

// coolerLoop is 4 s: a compressor's 50 Hz hum and harmonics, wobbling slowly, with a faint rattle.
func coolerLoop() []float64 {
	n := 4 * int(fsr)
	air := loopNoise(n, 200, 900, 21)
	x := make([]float64, n)
	for i := range x {
		t := float64(i) / fsr
		wob := 1 + 0.12*math.Sin(2*math.Pi*t/4*2)
		x[i] = wob*(0.4*math.Sin(2*math.Pi*50*t)+0.25*math.Sin(2*math.Pi*100*t)+0.1*math.Sin(2*math.Pi*150*t)) + 0.1*air[i]
	}
	return normalise(x, 0.5)
}

// fluoroLoop is 4 s: a fluorescent tube's 120 Hz buzz with sharp harmonics and a few random ticks.
func fluoroLoop() []float64 {
	n := 4 * int(fsr)
	r := seeded(120)
	x := make([]float64, n)
	for i := range x {
		t := float64(i) / fsr
		saw := 2*math.Mod(120*t, 1) - 1
		x[i] = 0.25*saw + 0.2*math.Sin(2*math.Pi*120*t) + 0.12*math.Sin(2*math.Pi*360*t) + 0.06*math.Sin(2*math.Pi*1200*t)
	}
	for _, t0 := range []float64{0.7, 1.9, 2.1, 3.3} {
		for i := range int(math.Round(0.02 * fsr)) {
			t := float64(i) / fsr
			x[int(t0*fsr)+i] += 0.5 * r.NormFloat64() * math.Exp(-t*200)
		}
	}
	return normalise(x, 0.45)
}
