// Command video renders Venice Canal's walkthrough: along the north quay and into the dining room of a palazzo,
// down the landing steps and into the water, a swim under the covered bridge to the gondolas (which sail up and
// down the canal as they do in the game), up to the waterline among the boats, a glide over the pitched roofs with
// the far city on the horizon, through the inside of the covered bridge at x = 500, and into the library of the
// palazzo at x = 750.
//
//	go run ./maps/venicecanal/video check     # camera never inside solid
//	go run ./maps/venicecanal/video render    # build/venicecanal/video/chunk_*.mp4
//	go run ./maps/venicecanal/video audio     # build/venicecanal/video/audio.wav
//
// make video MAP=venicecanal runs all three, joins them and cuts the walkthrough (reel).
package main

import (
	"errors"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/renderer"
	"halflifemaps/tools/video"
)

const (
	waterTop = -24.0 // the water surface (maps/venicecanal/helpers.go)
	tDive    = 31.2  // the camera goes under: a splash, and the sound closes over
)

var path = video.Path{
	// the north quay, eastward, then into the dining room of the palazzo at x = -750 through its open door
	video.K(0.0, -1440, 232, 70, -1000, 60, 20), video.K(4.0, -1180, 236, 70, -900, 300, 60),
	video.K(6.0, -900, 238, 68, -752, 330, 60), video.K(7.5, -770, 262, 66, -752, 420, 50),
	video.K(9.0, -752, 310, 66, -740, 430, 40), video.K(11.0, -752, 350, 70, -735, 420, 30),
	video.K(13.5, -800, 380, 92, -700, 440, 30),
	// and out again, along the quay to the landing at x = -250
	video.K(15.5, -750, 335, 70, -700, 100, 40), video.K(17.0, -740, 262, 66, -600, 120, 30),
	video.K(19.0, -700, 236, 68, -500, 100, 10), video.K(22.0, -520, 220, 68, -250, 100, -10),
	// down the landing steps at x = -250 and into the canal
	video.K(24.5, -300, 208, 68, -270, 100, -20), video.K(26.0, -284, 176, 62, -270, 60, -30),
	video.K(27.6, -276, 140, 40, -270, 40, -30), video.K(29.2, -272, 120, 6, -270, 0, -50),
	video.K(31.2, -270, 90, -30, -270, -10, -70), video.K(32.5, -270, 60, -72, -330, 0, -70),
	// under the water along the canal and the covered bridge at x = -500, to the gondolas
	video.K(36.0, -360, 10, -80, -520, 0, -62), video.K(39.5, -500, -10, -84, -640, 10, -50),
	video.K(42.5, -620, -20, -78, -750, 40, -36), video.K(45.0, -690, -60, -55, -760, 20, -20),
	// up to the waterline among the boats
	video.K(47.0, -700, -90, -20, -750, 20, 10), video.K(50.0, -690, -96, -12, -700, 0, 30),
	// up over the canal, and a glide over the roofs with the far city on the horizon
	video.K(53.0, -660, -60, 250, -500, 0, 100), video.K(56.0, -900, -150, 430, -450, 420, 470),
	video.K(60.0, -300, -180, 520, 400, 560, 470), video.K(64.0, 300, -200, 500, 800, 600, 450),
	// down to the covered bridge at x = 500 and through it
	video.K(67.0, 470, -280, 150, 500, -100, 112), video.K(69.5, 500, -190, 104, 500, 0, 116),
	video.K(71.5, 500, -104, 116, 500, 60, 118), video.K(75.5, 500, 10, 116, 500, 200, 112),
	// off the bridge, along the quay to the palazzo at x = 750 and into its library
	video.K(77.5, 500, 110, 100, 560, 262, 70), video.K(79.5, 540, 220, 70, 748, 270, 66),
	video.K(81.5, 700, 262, 66, 748, 420, 50), video.K(83.0, 748, 300, 70, 760, 420, 50),
	video.K(85.5, 700, 345, 92, 790, 600, 40), video.K(88.5, 760, 370, 88, 760, 600, 40),
}

var captions = []video.Cap{
	{T0: 0.3, Hold: 1.6, Msg: "VENICE CANAL"},
	{T0: 2.2, Hold: 2.4, Msg: "The north quay"},
	{T0: 9.5, Hold: 3.0, Msg: "Furnished palazzi"},
	{T0: 25.0, Hold: 2.4, Msg: "Down the landing steps"},
	{T0: 32.4, Hold: 2.4, Msg: "Swim the canal"},
	{T0: 38.0, Hold: 2.4, Msg: "Under the covered bridge"},
	{T0: 47.5, Hold: 2.4, Msg: "Gondolas"},
	{T0: 56.5, Hold: 3.0, Msg: "Pitched roofs, a far city"},
	{T0: 68.5, Hold: 2.6, Msg: "Inside a covered bridge"},
	{T0: 82.2, Hold: 2.6, Msg: "The library"},
}

var errMissing = errors.New("missing entity")

// boat is a gondola: a func_train that sails from corner a to corner b and back. The corners are where its centre
// goes (the engine puts the centre of a func_train's bounding box on each path corner) and it starts on a.
type boat struct {
	mi      int
	a, b, c [3]float64 // corners a and b; the centre of the model as built
	speed   float64
}

// at is the model's origin offset at time t: the boat spends d/speed seconds on each leg.
func (g boat) at(t float64) [3]float64 {
	var d [3]float64
	for k := range 3 {
		d[k] = g.b[k] - g.a[k]
	}
	dist := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	phase := math.Mod(g.speed*t, 2*dist)
	frac := phase / dist
	if phase >= dist {
		frac = 2 - frac
	}
	var out [3]float64
	for k := range 3 {
		out[k] = g.a[k] + d[k]*frac - g.c[k]
	}
	return out
}

func vec(s string) ([3]float64, error) {
	var v [3]float64
	f := strings.Fields(s)
	if len(f) != 3 {
		return v, errMissing
	}
	for i := range 3 {
		x, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return v, err
		}
		v[i] = x
	}
	return v, nil
}

// corner is a path_corner: where it is and the name of the next one.
type corner struct {
	origin [3]float64
	next   string
}

// boats finds the map's gondolas and the corners of their paths.
func boats(r *renderer.Renderer) ([]boat, error) {
	corners := map[string]corner{}
	for _, e := range r.M.Entities {
		if e.Get("classname") == "path_corner" {
			o, err := vec(e.Get("origin"))
			if err != nil {
				return nil, err
			}
			corners[e.Get("targetname")] = corner{o, e.Get("target")}
		}
	}
	var out []boat
	for mi, kv := range r.MInfo {
		if kv["classname"] != "func_train" {
			continue
		}
		a, ok := corners[kv["target"]]
		if !ok {
			return nil, errMissing
		}
		b, ok := corners[a.next]
		if !ok {
			return nil, errMissing
		}
		speed, err := strconv.ParseFloat(kv["speed"], 64)
		if err != nil {
			return nil, err
		}
		md := r.M.Models[mi]
		var c [3]float64
		for k := range 3 {
			c[k] = float64(md.Mins[k]+md.Maxs[k]) / 2
		}
		out = append(out, boat{mi, a.origin, b.origin, c, speed})
	}
	if len(out) == 0 {
		return nil, errMissing
	}
	return out, nil
}

// setup is the video's Setup: the titled world with the gondolas sailing.
func setup(r *renderer.Renderer) (video.Scene, error) {
	sc, err := video.Titled(path.End(), captions...)(r)
	if err != nil {
		return sc, err
	}
	gs, err := boats(r)
	if err != nil {
		return sc, err
	}
	sc.Dyn = func(t float64) map[int]renderer.Transform {
		dyn := make(map[int]renderer.Transform, len(gs))
		for _, g := range gs {
			dyn[g.mi] = renderer.Transform{R: renderer.Identity, T: g.at(t)}
		}
		return dyn
	}
	return sc, nil
}

// bell is a church bell struck at t0: three partials with a slow decay.
func bell(t, t0 float64) float64 {
	d := t - t0
	if d < 0 || d > 6 {
		return 0
	}
	e := math.Exp(-d * 0.9)
	return e * (math.Sin(2*math.Pi*392*d) + 0.5*math.Sin(2*math.Pi*392*2.76*d)*math.Exp(-d*1.5) + 0.3*math.Sin(2*math.Pi*392*5.4*d)*math.Exp(-d*3))
}

// audio is a synthesised canal: water lapping against the stone, a few bells over the roofs, a splash as the
// camera dives, and everything muffled while it is under the water.
func audio(string) ([]float64, error) {
	dur := path.End()
	n := int(dur * video.SampleRate)
	r := rand.New(rand.NewPCG(7, 0)) //nolint:gosec // a fixed seed, for the same soundtrack every time
	a, b := video.Lowpass(video.Noise(r, n), 12), video.Lowpass(video.Noise(r, n), 90)
	splash := video.Lowpass(video.Noise(r, n), 3)
	dry := make([]float64, n)
	for i := range dry {
		t := float64(i) / video.SampleRate
		lap := (a[i]*1.2 + b[i]*0.8) * (0.55 + 0.45*math.Sin(t*1.7)*math.Sin(t*0.6+1))
		d := t - tDive
		sp := 0.0
		if d >= 0 {
			sp = splash[i] * 3 * math.Exp(-d*3.2)
		}
		dry[i] = lap + sp + 0.18*(bell(t, 2.5)+bell(t, 12.0)+bell(t, 51.0)+bell(t, 66.0))
	}
	wet := video.Lowpass(dry, 70)
	under := video.Sample(dur, func(t float64) float64 {
		e, _ := path.At(t)
		return min(max((waterTop+4-e[2])/8, 0), 1) // eased over 8 units around the surface
	})
	for i := range dry {
		m := under.At(float64(i) / video.SampleRate)
		dry[i] = dry[i]*(1-m) + wet[i]*2.4*m
	}
	return video.Finish(dry), nil
}

// reel is the walkthrough (36 s, Discord size, 1x to 1.25x so the pans can be followed): into the dining room, the
// dive from the landing steps, the glide over the roofs and the skyline, the covered bridge and the library.
var reel = []video.Clip{
	{From: 5, To: 15, Speed: 1.25},
	{From: 26, To: 36, Speed: 1.25},
	{From: 55, To: 65, Speed: 1.25},
	{From: 68, To: 74, Speed: 1},
	{From: 82, To: 88, Speed: 1},
}

func main() {
	video.Main(video.Film{
		Map:      "venicecanal",
		Duration: path.End(),
		Camera:   func(t float64) (eye, target mapkit.V3) { return path.At(t) },
		Setup:    setup,
		Audio:    audio,
		Reel:     reel,
	})
}
