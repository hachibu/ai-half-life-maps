package main

import "math"

// The band room's sounds (22050 Hz mono): Boy Meets Moog's song, an invented synth-pop loop, and the amp's hum.

// bandTune is 8 bars at 124 bpm in A minor (Am F C G, two bars each, about 15.5 s a loop): a kick on every beat, a snare
// on 2 and 4, offbeat hats, a Moog-style bass (a saw through a filter that closes on each note, over a sine sub) and a
// pulse-wave arpeggio of the chord in sixteenths.
func bandTune() []float64 {
	const bpm, bars = 124.0, 8
	beat := 60 / bpm
	n := int(bars * 4 * beat * fsr)
	x := make([]float64, n)
	r := seeded(77)
	roots := []float64{45, 45, 41, 41, 48, 48, 43, 43} // A F C G, bass register
	third := []float64{3, 3, 4, 4, 4, 4, 4, 4}         // the chords' thirds: minor, then major
	at := func(t float64) int { return int(t * fsr) }
	add := func(t0 float64, i int, v float64) {
		if k := at(t0) + i; k < n {
			x[k] += v
		}
	}
	for b := range bars {
		for q := range 4 {
			t0 := (float64(b*4) + float64(q)) * beat
			// kick
			for i := range int(0.2 * fsr) {
				t := float64(i) / fsr
				add(t0, i, 0.55*math.Sin(2*math.Pi*(45*t+75*(1-math.Exp(-t*30))/30))*math.Exp(-t*14))
			}
			if q%2 == 1 { // snare
				for i := range int(0.18 * fsr) {
					t := float64(i) / fsr
					add(t0, i, 0.22*r.NormFloat64()*math.Exp(-t*22)+0.15*math.Sin(2*math.Pi*190*t)*math.Exp(-t*30))
				}
			}
			for i := range int(0.04 * fsr) { // hat on the offbeat
				t := float64(i) / fsr
				add(t0+beat/2, i, 0.07*(r.Float64()*2-1)*math.Exp(-t*90))
			}
			// bass: two eighths, root then root an octave up on the second beat of each pair
			for e := range 2 {
				tb := t0 + float64(e)*beat/2
				f := note(roots[b])
				if q%2 == 1 && e == 1 {
					f *= 2
				}
				y := 0.0
				for i := range int(beat / 2 * fsr) {
					t := float64(i) / fsr
					saw := 2*math.Mod(f*t, 1) - 1
					a := 0.04 + 0.45*math.Exp(-t*10) // the filter closes
					y += a * (saw - y)
					add(tb, i, (0.32*y+0.25*math.Sin(2*math.Pi*f*t))*math.Exp(-t*3))
				}
			}
			// arpeggio, sixteenths, root-third-fifth-octave up two octaves
			tones := []float64{0, third[b], 7, 12}
			for s := range 4 {
				ta := t0 + float64(s)*beat/4
				fl := note(roots[b] + 24 + tones[(s+q)%4])
				for i := range int(beat / 4 * 0.9 * fsr) {
					t := float64(i) / fsr
					pulse := 1.0
					if math.Mod(fl*t, 1) > 0.25 {
						pulse = -1
					}
					add(ta, i, 0.07*pulse*math.Exp(-t*14))
				}
			}
		}
	}
	for i := range 220 { // so the loop does not click
		f := float64(i) / 220
		x[i] *= f
		x[n-1-i] *= f
	}
	return normalise(x, 0.7)
}

// bandHum is 4 s of a guitar amp's hum: 50 and 60 Hz buzz with their harmonics and a little hiss. Whole cycles, so it loops.
func bandHum() []float64 {
	const secs = 4
	n := secs * int(fsr)
	air := loopNoise(n, 400, 3000, 6)
	x := make([]float64, n)
	for i := range x {
		t := float64(i) / fsr
		buzz := 2*math.Mod(50*t, 1) - 1
		x[i] = 0.35*math.Sin(2*math.Pi*60*t) + 0.2*math.Sin(2*math.Pi*120*t) + 0.12*math.Sin(2*math.Pi*180*t) + 0.12*buzz + 0.08*air[i]
	}
	return normalise(x, 0.5)
}
