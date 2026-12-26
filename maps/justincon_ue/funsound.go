package main

import (
	"math"
	"os"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

// The fun pack's sounds, synthesised like the rest (22050 Hz mono): the jukebox's tune, a dog, distant church
// bells and the drive-thru speaker (loops), and the shops' alarm bell (played once per broken pane).

const fsr = 22050.0

func makeFunSounds(dir string) error {
	for _, s := range []struct {
		name string
		x    []float64
		once bool
	}{
		{"jukebox.wav", jukeboxTune(), false},
		{"bandtune.wav", bandTune(), false},
		{"bandhum.wav", bandHum(), false},
		{"arcade.wav", arcadeLoop(), false},
		{"dog.wav", dogBarks(), false},
		{"bells.wav", churchBells(), false},
		{"drivethru.wav", driveThruSpeaker(), false},
		{"alarmbell.wav", alarmBell(), true},
	} {
		write := mapkit.WriteWAV
		if s.once {
			write = mapkit.WriteWAVOnce
		}
		if err := write(filepath.Join(dir, s.name), s.x, fsr); err != nil {
			return err
		}
	}
	// The packager includes every sound in this folder, including files from older builds.
	for _, obsolete := range []string{"boiler.wav", "cooler.wav", "fluoro.wav"} {
		if err := os.Remove(filepath.Join(dir, obsolete)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func note(midi float64) float64 { return 440 * math.Pow(2, (midi-69)/12) }

// jukeboxTune is 16 bars of a 50s-style shuffle at 120 bpm (8 s a loop... twice: 16 s): a walking bass, a
// bright square-ish lead over I-IV-V, a brushed snare on 2 and 4.
func jukeboxTune() []float64 {
	const bpm, bars = 120.0, 8
	beat := 60 / bpm
	n := int(bars * 4 * beat * fsr)
	x := make([]float64, n)
	r := seeded(41)
	roots := []float64{48, 48, 53, 48, 55, 53, 48, 55} // C C F C G F C G
	walk := []float64{0, 4, 7, 9}
	lead := []float64{12, 16, 19, 16, 21, 19, 16, 12}
	for b := range bars {
		for q := range 4 {
			t0 := (float64(b*4+q) * beat)
			// bass, one note a beat
			f := note(roots[b] + walk[q] - 12)
			for i := range int(beat * fsr) {
				t := float64(i) / fsr
				k := int(t0*fsr) + i
				if k < n {
					x[k] += 0.35 * math.Sin(2*math.Pi*f*t) * math.Exp(-t*3)
				}
			}
			// lead, swung eighths
			for e, d := range []float64{0, beat * 0.66} {
				fl := note(roots[b] + lead[(q*2+e)%len(lead)])
				for i := range int(beat * 0.3 * fsr) {
					t := float64(i) / fsr
					k := int((t0+d)*fsr) + i
					if k < n {
						v := math.Sin(2*math.Pi*fl*t) + 0.3*math.Sin(6*math.Pi*fl*t)
						x[k] += 0.12 * v * math.Exp(-t*8)
					}
				}
			}
			if q%2 == 1 { // snare
				for i := range int(0.12 * fsr) {
					k := int(t0*fsr) + i
					if k < n {
						x[k] += 0.15 * r.NormFloat64() * math.Exp(-float64(i)/fsr*30)
					}
				}
			}
		}
	}
	return normalise(x, 0.7)
}

// dogBarks is 24 s: a pair of barks, a pause, then three.
func dogBarks() []float64 {
	n := int(24 * fsr)
	x := make([]float64, n)
	r := seeded(42)
	for _, t0 := range []float64{2, 2.45, 13, 13.4, 13.85} {
		for i := range int(0.22 * fsr) {
			t := float64(i) / fsr
			f := 520 - 900*t // a falling "woof"
			env := math.Min(t/0.01, 1) * math.Exp(-t*14)
			v := math.Sin(2*math.Pi*f*t) + 0.5*math.Sin(4*math.Pi*f*t) + 0.35*r.NormFloat64()
			x[int(t0*fsr)+i] += v * env
		}
	}
	return normalise(x, 0.8)
}

// churchBells is 30 s: four tolls of a bell (its inharmonic partials ringing down), then quiet.
func churchBells() []float64 {
	n := int(30 * fsr)
	x := make([]float64, n)
	partials := [][3]float64{{0.5, 1, 0.6}, {1, 0.8, 1.2}, {1.19, 0.5, 1.5}, {1.5, 0.4, 2}, {2, 0.35, 2.5}, {2.74, 0.2, 3}}
	for i, t0 := range []float64{0, 2.6, 5.2, 7.8} {
		f0 := 196.0
		if i%2 == 1 {
			f0 = 174.6
		}
		for k := 0; k < int(9*fsr) && int(t0*fsr)+k < n; k++ {
			t := float64(k) / fsr
			v := 0.0
			for _, p := range partials {
				v += p[1] * math.Sin(2*math.Pi*f0*p[0]*t) * math.Exp(-t*p[2]*0.5)
			}
			x[int(t0*fsr)+k] += v * math.Min(t/0.004, 1)
		}
	}
	return normalise(x, 0.7)
}

// driveThruSpeaker is 10 s of crackle with two bursts of a garbled voice ("welcome to Taco Tower...").
func driveThruSpeaker() []float64 {
	n := int(10 * fsr)
	hiss := loopNoise(n, 1500, 6000, 43)
	r := seeded(44)
	x := make([]float64, n)
	for i := range x {
		x[i] = hiss[i] * 0.08
		if r.IntN(900) == 0 { // pops
			x[i] += 0.6
		}
	}
	for _, t0 := range []float64{1, 5.5} {
		for k := range int(2.2 * fsr) {
			t := float64(k) / fsr
			syll := 0.5 + 0.5*math.Sin(2*math.Pi*5.5*t) // syllables
			f := 180 + 60*math.Sin(2*math.Pi*1.3*t)
			v := 0.0
			for h := 1; h <= 12; h++ { // a buzzy voice through a tiny band-limited speaker
				fh := f * float64(h)
				if fh > 600 && fh < 3200 {
					v += math.Sin(2*math.Pi*fh*t) / float64(h)
				}
			}
			x[int(t0*fsr)+k] += 0.5 * v * syll
		}
	}
	return normalise(x, 0.7)
}

// alarmBell is 5 s of an electric shop alarm bell: a fast hammer on a bright bell, fading out.
func alarmBell() []float64 {
	n := int(5 * fsr)
	x := make([]float64, n)
	for i := range x {
		t := float64(i) / fsr
		hammer := 0.5 + 0.5*math.Sin(2*math.Pi*18*t)
		v := math.Sin(2*math.Pi*1250*t) + 0.6*math.Sin(2*math.Pi*2890*t) + 0.3*math.Sin(2*math.Pi*4100*t)
		x[i] = v * hammer * math.Min(1, (5-t)/1.5)
	}
	return normalise(x, 0.8)
}
