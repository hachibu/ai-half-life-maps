// Command video renders Casa Roble's walkthrough: street -> porch -> fireplace -> skylit kitchen -> hall ->
// primary bedroom -> deck under the oaks -> garage office -> down the driveway -> crane shot over the house.
//
//	go run ./maps/casaroble/video check     # camera never inside solid
//	go run ./maps/casaroble/video render    # build/casaroble/video/chunk_*.mp4 (2 workers)
//	go run ./maps/casaroble/video audio     # build/casaroble/video/audio.wav
//
// make video MAP=casaroble runs all three, joins them and makes a Discord-size copy.
package main

import (
	"math"
	"math/rand/v2"
	"sort"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/video"
)

var path = video.Path{
	video.K(0.0, 80, -340, 110, -80, 400, 110), video.K(3.5, -60, -230, 90, -130, 400, 100),
	video.K(6.0, -144, -40, 66, -144, 300, 90), video.K(8.5, -144, 190, 78, -150, 420, 76),
	video.K(10.5, -140, 320, 78, -372, 416, 46), video.K(13.5, -110, 470, 78, -372, 416, 40),
	video.K(16.0, -10, 500, 78, 150, 760, 140), video.K(18.5, 20, 690, 78, 150, 730, 230),
	video.K(21.0, 0, 845, 78, -384, 850, 70), video.K(23.5, -48, 850, 78, -48, 1000, 72),
	video.K(26.0, -84, 1000, 78, -170, 1200, 60), video.K(28.5, -160, 1150, 78, -150, 1400, 60),
	video.K(31.0, -130, 1320, 80, 200, 1330, 140), video.K(34.0, -40, 1500, 72, 240, 1600, 60),
	video.K(37.0, 130, 1630, 66, 360, 1632, 60), video.K(39.5, 330, 1630, 66, 390, 1760, 40),
	video.K(42.0, 360, 1560, 66, 360, 1000, 66), video.K(45.0, 360, 1100, 70, 360, 200, 70),
	video.K(48.0, 390, 320, 84, 0, -220, 90), video.K(51.5, 160, -200, 300, -80, 700, 60),
	video.K(55.0, 0, -330, 540, -60, 900, 40),
}

var captions = []video.Cap{
	{T0: 0.6, Hold: 3.2, Msg: "CASA ROBLE"},
	{T0: 10.8, Hold: 2.6, Msg: "Living room"},
	{T0: 16.5, Hold: 2.6, Msg: "Kitchen"},
	{T0: 24.0, Hold: 2.4, Msg: "Primary bedroom"},
	{T0: 31.3, Hold: 2.6, Msg: "Deck under the oaks"},
	{T0: 39.6, Hold: 2.4, Msg: "Garage office"},
}

// Interior boxes (x0, y0, x1, y1): quieter breeze inside, the fire crackles near the hearth.
var (
	house  = [4]float64{-400, 256, 272, 1216}
	garage = [4]float64{272, 1472, 448, 1792}
	fire   = mapkit.V3{-372, 416, 40}
)

func inside(b [4]float64, e mapkit.V3) bool {
	return b[0] <= e[0] && e[0] <= b[2] && b[1] <= e[1] && e[1] <= b[3] && e[2] < 200
}

// birdsong is 70 short chirps of a few notes each, at random times.
func birdsong(r *rand.Rand, n int, dur float64) []float64 {
	const sr = video.SampleRate
	birds := make([]float64, n)
	starts := make([]float64, 70)
	for i := range starts {
		starts[i] = r.Float64() * dur
	}
	sort.Float64s(starts)
	L := int(math.Floor(0.07 * sr))
	for _, t0 := range starts {
		f0 := 2600 + r.Float64()*1600
		for k := range 2 + r.IntN(3) {
			s := int((t0 + float64(k)*0.11) * sr)
			if s+L >= n {
				break
			}
			for j := range L {
				ts := float64(j) / sr
				hann := 0.5 - 0.5*math.Cos(2*math.Pi*float64(j)/float64(L-1))
				birds[s+j] += math.Sin(2*math.Pi*(f0+900*math.Sin(ts*40))*ts) * hann * 0.12
			}
		}
	}
	return birds
}

// crackle is short noise bursts (25 a second) over a low rumble.
func crackle(r *rand.Rand, n int, dur float64) []float64 {
	c := video.Lowpass(video.Noise(r, n), 200)
	for i := range c {
		c[i] *= 1.5
	}
	for range int(dur * 25) {
		s, k := r.IntN(n-200), 0.1+r.Float64()*0.4
		for j := range 120 {
			c[s+j] += r.NormFloat64() * math.Exp(-float64(j)/18) * k
		}
	}
	return c
}

// audio is synthesised: a soft breeze outdoors, birdsong in the yards, room tone indoors and the fire crackling.
func audio(string) ([]float64, error) {
	dur := path.End()
	n := int(dur * video.SampleRate)
	r := rand.New(rand.NewPCG(5, 0)) //nolint:gosec // a fixed seed, for the same soundtrack every time
	breeze := video.Lowpass(video.Noise(r, n), 40)
	birds, fireSnd := birdsong(r, n, dur), crackle(r, n, dur)
	room := video.Lowpass(video.Noise(r, n), 400)
	in := func(t float64) bool { e, _ := path.At(t); return inside(house, e) || inside(garage, e) }
	gOut := video.Sample(dur, func(t float64) float64 {
		if in(t) {
			return 0.25
		}
		return 1
	})
	gIn := video.Sample(dur, func(t float64) float64 {
		if in(t) {
			return 1
		}
		return 0
	})
	gFire := video.Sample(dur, func(t float64) float64 {
		e, _ := path.At(t)
		if !inside(house, e) {
			return 0
		}
		d := mapkit.V3{e[0] - fire[0], e[1] - fire[1], e[2] - fire[2]}.Norm()
		return min(max(1-d/420, 0), 1)
	})
	mix := make([]float64, n)
	for i := range mix {
		t := float64(i) / video.SampleRate
		s := math.Sin(t * 0.7)
		b := breeze[i] * (0.6 + 0.4*s*s) * 2.2
		mix[i] = (b*0.35+birds[i])*gOut.At(t) + room[i]*2.0*0.2*gIn.At(t) + fireSnd[i]*0.5*gFire.At(t)
	}
	return video.Finish(mix), nil
}

func main() {
	video.Main(video.Film{
		Map:      "casaroble",
		Duration: path.End(),
		Camera:   func(t float64) (eye, target mapkit.V3) { return path.At(t) },
		Setup:    video.Titled(path.End(), captions...),
		Audio:    audio,
	})
}
