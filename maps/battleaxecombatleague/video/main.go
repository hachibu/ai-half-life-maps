// Command video renders BattleAxe's walkthrough: fight night from the red corner's locker room, down the walkout
// tunnel and the flaming runway into the cage (the walkout button pressed on the way out, the cage locked once
// inside), then up an aisle through the crowd, along the concourse, up the balcony stairs to the upper deck, and a
// high shot over the octagon. The events are in events.go.
//
//	go run ./maps/battleaxecombatleague/video check     # camera never inside solid
//	go run ./maps/battleaxecombatleague/video render    # build/battleaxecombatleague/video/chunk_*.mp4
//	go run ./maps/battleaxecombatleague/video audio     # build/battleaxecombatleague/video/audio.wav
//
// make video MAP=battleaxecombatleague runs all three, joins them and cuts the 30-second walkthrough (reel).
package main

import (
	"math"
	"math/rand/v2"
	"path/filepath"

	"halflifemaps/tools/mapkit"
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
	{T0: 0.3, Hold: 1.5, Msg: "BATTLEAXE COMBAT LEAGUE"},
	{T0: 7.0, Hold: 2.4, Msg: "The walkout"},
	{T0: 13.0, Hold: 2.4, Msg: "The cage"},
	{T0: 24.5, Hold: 2.4, Msg: "Through the crowd"},
	{T0: 33.5, Hold: 2.4, Msg: "Balcony stairs"},
	{T0: 43.5, Hold: 2.6, Msg: "Upper deck"},
}

// audio is a synthesised arena: crowd roar that swells and cheers, muffled in the locker room and the walkout
// tunnel, a pulse of bass from the PA, and big cheers at the cage, in the crowd and on the upper deck.
func audio(valve string) ([]float64, error) {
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
	if err := addEvents(mix, valve); err != nil {
		return nil, err
	}
	return video.Finish(mix), nil
}

// addEvents mixes in the map's own event sounds, as the game plays them: the walkout roar (played everywhere,
// fading in over 1 s and out over 2 s) and the three-strike cage bell. Each is scaled against the mix it plays
// over (the roar 1.5x its loudness, the bell about level with it), so they stand out whatever the arena's level.
func addEvents(mix []float64, valve string) error {
	snd := filepath.Join(valve, "sound", "bacl")
	roar, err := video.ReadWAV(filepath.Join(snd, "roar.wav"))
	if err != nil {
		return err
	}
	bell, err := video.ReadWAV(filepath.Join(snd, "bell.wav"))
	if err != nil {
		return err
	}
	rg := 1.5 * rms(mix, tPress, tPress+roarTime+2) / rms(roar, 0, float64(len(roar))/video.SampleRate)
	bg := 1.0 * rms(mix, tLock, tLock+bellTime) / rms(bell, 0, bellTime)
	for i := range mix {
		t := float64(i) / video.SampleRate
		if g := video.Fade(t, tPress, roarTime-1, 1, 2); g > 0 {
			mix[i] += roar[int((t-tPress)*video.SampleRate)%len(roar)] * g * rg
		}
		if d := t - tLock; d >= 0 && d < bellTime {
			mix[i] += bell[int(d*video.SampleRate)%len(bell)] * bg
		}
	}
	return nil
}

// rms is the loudness of x between seconds t0 and t1.
func rms(x []float64, t0, t1 float64) float64 {
	i0, i1 := int(t0*video.SampleRate), min(len(x), int(t1*video.SampleRate))
	s := 0.0
	for _, v := range x[i0:i1] {
		s += v * v
	}
	return math.Sqrt(s/float64(max(1, i1-i0))) + 1e-9
}

// reel is the walkthrough (33 s, Discord size, 1x to 1.25x so the pans can be followed): the walkout and the cage lock, a pass through the crowd, and the upper deck.
var reel = []video.Clip{{From: 0, To: 19, Speed: 1.25}, {From: 22, To: 28, Speed: 1}, {From: 36.25, To: 51, Speed: 1.25}}

func main() {
	video.Main(video.Film{
		Map:      "battleaxecombatleague",
		Duration: path.End(),
		Camera:   func(t float64) (eye, target mapkit.V3) { return path.At(t) },
		Setup:    events,
		Audio:    audio,
		Reel:     reel,
	})
}
