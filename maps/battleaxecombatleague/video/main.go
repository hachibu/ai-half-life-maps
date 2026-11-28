// Command video renders BattleAxe's walkthrough: fight night from the red corner's locker room, down the walkout
// tunnel and the flaming runway into the cage, then up an aisle through the crowd, along the concourse, up the
// balcony stairs to the upper deck, and a high shot over the octagon.
//
//	go run ./maps/battleaxecombatleague/video check     # camera never inside solid
//	go run ./maps/battleaxecombatleague/video render    # build/battleaxecombatleague/video/chunk_*.mp4
//	go run ./maps/battleaxecombatleague/video audio     # build/battleaxecombatleague/video/audio.wav
//
// make video MAP=battleaxecombatleague runs all three, joins them and makes a Discord-size copy.
package main

import (
	"errors"
	"math"
	"math/rand/v2"
	"strconv"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/renderer"
	"halflifemaps/tools/video"
)

var path = video.Path{
	video.K(0.0, 0, -1990, 100, 0, -1700, 92), video.K(3.5, 0, -1840, 96, 0, -1300, 92),
	video.K(6.5, 0, -1480, 84, 0, -400, 92), video.K(9.5, 0, -760, 84, 0, 0, 80),
	video.K(12.5, 0, -380, 92, 0, 0, 72), video.K(15.0, 110, -130, 96, -200, 220, 60),
	video.K(16.8, 220, -220, 230, 0, 0, 60), video.K(18.8, 430, -340, 190, 0, 0, 60),
	video.K(21.0, 760, -60, 72, 900, 0, 44),
	video.K(24.0, 980, 0, 160, 1900, 0, 420), video.K(27.0, 1420, 0, 300, 1900, 0, 440),
	video.K(30.0, 1760, 260, 520, 1760, 1100, 560), video.K(33.5, 1420, 760, 600, 1760, 1120, 560),
	video.K(36.5, 1480, 1060, 660, 1700, 1180, 620), video.K(39.0, 1640, 1245, 676, 0, 0, 200),
	video.K(43.0, 1640, 1640, 880, 0, 0, 120), video.K(47.0, 700, -1100, 980, 0, 0, 300),
	video.K(51.0, -600, -1300, 900, 0, 0, 250),
}

var captions = []video.Cap{
	{T0: 0.6, Hold: 3.2, Msg: "BATTLEAXE COMBAT LEAGUE"},
	{T0: 7.0, Hold: 2.4, Msg: "The walkout"},
	{T0: 13.0, Hold: 2.4, Msg: "The cage"},
	{T0: 24.5, Hold: 2.4, Msg: "Through the crowd"},
	{T0: 33.5, Hold: 2.4, Msg: "Balcony stairs"},
	{T0: 43.5, Hold: 2.6, Msg: "Upper deck"},
}

// audio is a synthesised arena: crowd roar that swells and cheers, muffled in the locker room and the walkout
// tunnel, a pulse of bass from the PA, and big cheers at the cage, in the crowd and on the upper deck.
func audio(string) ([]float64, error) {
	dur := path.End()
	n := int(dur * video.SampleRate)
	r := rand.New(rand.NewPCG(9, 0)) //nolint:gosec // a fixed seed, for the same soundtrack every time
	a, b := video.Lowpass(video.Noise(r, n), 6), video.Lowpass(video.Noise(r, n), 30)
	roar := make([]float64, n)
	for i := range roar {
		t := float64(i) / video.SampleRate
		roar[i] = (a[i]*0.6 + b[i]*1.6) * (0.75 + 0.25*math.Sin(t*0.9)*math.Sin(t*0.37+1))
	}
	for _, t0 := range []float64{12.8, 24.0, 39.5} { // cheers: louder, brighter swells
		c := video.Lowpass(video.Noise(r, n), 3)
		for i := range roar {
			d := (float64(i)/video.SampleRate - t0) / 1.2
			roar[i] += c[i] * math.Exp(-d*d) * 1.2
		}
	}
	muffled := video.Lowpass(roar, 60)
	inTunnel := video.Sample(dur, func(t float64) float64 { // locker room + tunnel
		e, _ := path.At(t)
		if math.Abs(e[0]) >= 400 {
			return 0
		}
		return min(max((-e[1]-1300)/300, 0), 1)
	})
	mix := make([]float64, n)
	for i := range mix {
		t := float64(i) / video.SampleRate
		bass := 0.0
		if math.Sin(math.Pi*t*2) > 0.6 {
			bass = math.Sin(2*math.Pi*55*t) * math.Exp(-math.Mod(t*2, 1)*6) * 0.5
		}
		m := inTunnel.At(t)
		mix[i] = roar[i]*(1-m) + muffled[i]*2.5*m + bass*(0.4+0.6*m)
	}
	return video.Finish(mix), nil
}

var errNoJumbotron = errors.New("no jumbotron (func_rotating) in the map")

// spinning is the titled still world plus the jumbotron turning at its own speed, as it does in the game.
func spinning(r *renderer.Renderer) (video.Scene, error) {
	sc, err := video.Titled(path.End(), captions...)(r)
	if err != nil {
		return sc, err
	}
	for mi, kv := range r.MInfo {
		if kv["targetname"] != "jumbotron" {
			continue
		}
		speed, err := strconv.ParseFloat(kv["speed"], 64)
		if err != nil {
			return sc, err
		}
		sc.Dyn = func(t float64) map[int]renderer.Transform {
			a := speed * t * math.Pi / 180
			c, s := math.Cos(a), math.Sin(a)
			return map[int]renderer.Transform{mi: {R: [3][3]float64{{c, -s, 0}, {s, c, 0}, {0, 0, 1}}, T: r.MOrigin[mi]}}
		}
		return sc, nil
	}
	return sc, errNoJumbotron
}

func main() {
	video.Main(video.Film{
		Map:      "battleaxecombatleague",
		Duration: path.End(),
		Camera:   func(t float64) (eye, target mapkit.V3) { return path.At(t) },
		Setup:    spinning,
		Audio:    audio,
	})
}
