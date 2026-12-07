// Package video is what the maps' walkthrough programs (maps/<map>/video) are built with: a camera path through
// key frames, captions and on-screen text, chunked rendering through ffmpeg on two workers, the camera-in-solid
// check, and helpers for the synthesised soundtrack.
//
//	go run ./maps/<map>/video check      # camera never inside solid
//	go run ./maps/<map>/video render     # build/<map>/video/chunk_*.mp4
//	go run ./maps/<map>/video audio      # build/<map>/video/audio.wav
//	go run ./maps/<map>/video stills T…  # single-frame clips at the given times
//	go run ./maps/<map>/video reel       # build/<map>/<map>_walkthrough.mp4: the Film's Reel cut from video/full.mp4
//
// make video MAP=<map> runs check, render and audio, joins them into the full-length video/full.mp4, and cuts the
// walkthrough from it: 30 to 40 s of highlights, Discord size (reel.go).
package video

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
	"halflifemaps/tools/renderer"
)

// Frame size, rate and field of view of every walkthrough; audio is 22050 Hz mono.
const (
	FPS         = 30
	Width       = 854
	Height      = 480
	FOV         = 80.0
	SampleRate  = 22050
	chunkFrames = 220
)

// titleY is where a title sits: 18% down the frame, rounded down like the Python scripts.
var titleY = math.Floor(Height * 0.18)

// Key is one camera key frame.
type Key struct {
	T           float64
	Eye, Target mapkit.V3
}

// K is a key frame from plain numbers: time, eye and target.
func K(t, ex, ey, ez, tx, ty, tz float64) Key {
	return Key{t, mapkit.V3{ex, ey, ez}, mapkit.V3{tx, ty, tz}}
}

// Path is a camera path through key frames (times ascending).
type Path []Key

// End is the last key's time.
func (p Path) End() float64 { return p[len(p)-1].T }

func catmull(p0, p1, p2, p3 mapkit.V3, u float64) mapkit.V3 {
	var o mapkit.V3
	for i := range 3 {
		o[i] = 0.5 * ((2 * p1[i]) + (-p0[i]+p2[i])*u + (2*p0[i]-5*p1[i]+4*p2[i]-p3[i])*u*u + (-p0[i]+3*p1[i]-3*p2[i]+p3[i])*u*u*u)
	}
	return o
}

// At is the camera's eye and target at time t: a Catmull-Rom curve through the keys, eased a little.
func (p Path) At(t float64) (eye, target mapkit.V3) {
	t = min(max(t, p[0].T), p.End()-1e-6)
	i := 0
	for j := range len(p) - 1 {
		if p[j].T <= t {
			i = j
		}
	}
	u := (t - p[i].T) / (p[i+1].T - p[i].T)
	u = u*u*(3-2*u)*0.35 + u*0.65
	g := func(j int) Key { return p[min(max(j, 0), len(p)-1)] }
	return catmull(g(i-1).Eye, g(i).Eye, g(i+1).Eye, g(i+2).Eye, u), catmull(g(i-1).Target, g(i).Target, g(i+1).Target, g(i+2).Target, u)
}

// Fade is 0 before t0, ramps up over fin, holds 1 for hold, ramps down over fout.
func Fade(t, t0, hold, fin, fout float64) float64 {
	switch {
	case t < t0 || t > t0+fin+hold+fout:
		return 0
	case t < t0+fin:
		return (t - t0) / fin
	case t < t0+fin+hold:
		return 1
	}
	return 1 - (t-t0-fin-hold)/fout
}

// Overlay is text drawn once and blended into frames: added text, a glow added under it, and a shadow that darkens
// the frame (any of them may be nil).
type Overlay struct {
	text, glow, shadow *paint.Arr
	glowK, shadowK     float64
}

// GlowText is game_text-style text: bright, with a soft glow, centred at height y (0..1 of the frame).
func GlowText(msg string, y float64, c paint.Col) Overlay {
	lay := paint.NewCanvas(Width, Height, paint.Col{})
	lay.Text(Width/2, float64(int(float64(Height)*y)), msg, c, tx.Bold(22), "mm")
	return Overlay{text: lay.Arr(), glow: lay.Blur(3).Arr(), glowK: 0.8}
}

// Caption is a title (big, centred near the top) or a section caption (bottom left) with a soft drop shadow.
func Caption(msg string, big bool) Overlay {
	size, x, y, anchor := 24.0, 36.0, float64(Height-44), "lm"
	if big {
		size, x, y, anchor = 44, Width/2, titleY, "mm"
	}
	lay := paint.NewCanvas(Width, Height, paint.Col{})
	lay.Text(x, y, msg, paint.Col{255, 238, 214}, tx.Bold(size), anchor)
	sh := paint.NewCanvas(Width, Height, paint.Col{})
	sh.Text(x+2, y+2, msg, paint.Col{255, 255, 255}, tx.Bold(size), anchor)
	return Overlay{text: lay.Arr(), shadow: sh.Blur(3).Arr(), shadowK: 0.45}
}

// Draw blends the overlay into an RGB frame at strength alpha (0 draws nothing).
func (o Overlay) Draw(img []byte, alpha float64) {
	if alpha <= 0 {
		return
	}
	for i := range img {
		v := float64(img[i])
		if o.shadow != nil {
			v *= 1 - o.shadowK*alpha*(o.shadow.P[i-i%3]/255)
		}
		if o.glow != nil {
			v += o.glow.P[i] * o.glowK * alpha
		}
		v += o.text.P[i] * alpha
		img[i] = uint8(min(max(v, 0), 255))
	}
}

// Scale multiplies a frame by k (a fade to black, k in 0..1).
func Scale(img []byte, k float64) {
	for i, v := range img {
		img[i] = uint8(float64(v) * max(k, 0))
	}
}

// Scene is what one renderer draws per frame: moving brush models and anything drawn over the image.
type Scene struct {
	Dyn func(t float64) map[int]renderer.Transform
	// Sprites says which named env_sprites are on at t (targetname -> on); names it leaves out keep their state.
	// Make it a function of t alone: chunks render in parallel, each from its own first frame.
	Sprites func(t float64) map[string]bool
	Post    func(img []byte, t float64)
}

// Film is one map's walkthrough.
type Film struct {
	Map      string
	Duration float64
	Camera   func(t float64) (eye, target mapkit.V3)
	// Setup prepares a Scene for one renderer (each worker has its own); nil means a still world, no overlays.
	Setup func(r *renderer.Renderer) (Scene, error)
	// Audio makes the soundtrack (SampleRate, mono, Duration long); valve is the map's asset folder.
	Audio func(valve string) ([]float64, error)
	// Reel is the highlights cut from the full-length film for the walkthrough (a whole 30 to 40 s; see CheckReel).
	Reel []Clip
}

type paths struct{ vid, bsp, valve string }

func (f Film) paths() (paths, error) {
	bd, err := mapkit.BuildDir(f.Map)
	if err != nil {
		return paths{}, err
	}
	p := paths{filepath.Join(bd, "video"), filepath.Join(bd, f.Map+".bsp"), filepath.Join(bd, "valve")}
	return p, os.MkdirAll(p.vid, 0o750)
}

func (f Film) renderChunk(p paths, ci, f0, f1 int, out string) error {
	r, err := renderer.New(p.bsp, p.valve)
	if err != nil {
		return err
	}
	sc := Scene{}
	if f.Setup != nil {
		if sc, err = f.Setup(r); err != nil {
			return err
		}
	}
	tmp := out[:len(out)-4] + ".part.mp4"
	args := []string{
		"-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "rgb24",
		"-s", fmt.Sprintf("%dx%d", Width, Height), "-r", strconv.Itoa(FPS), "-i", "-", "-c:v", "libx264", "-crf", "19",
		"-preset", "veryfast", "-pix_fmt", "yuv420p", tmp,
	}
	cmd := exec.CommandContext(context.Background(), "ffmpeg", args...) //nolint:gosec // a fixed program with this package's own arguments
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	for fr := f0; fr < f1; fr++ {
		t := float64(fr) / FPS
		eye, tgt := f.Camera(t)
		var dyn map[int]renderer.Transform
		if sc.Dyn != nil {
			dyn = sc.Dyn(t)
		}
		if sc.Sprites != nil {
			for name, on := range sc.Sprites(t) {
				r.SetSprite(name, on)
			}
		}
		img := r.Frame(eye, tgt, t, Width, Height, FOV, dyn)
		AutoExpose(img) // dim shots are lifted to a readable level
		if sc.Post != nil {
			sc.Post(img, t)
		}
		if _, err := in.Write(img); err != nil {
			return err
		}
		if fr%30 == 0 {
			fmt.Printf("chunk %d frame %d/%d\n", ci, fr-f0, f1-f0)
		}
	}
	if err := in.Close(); err != nil {
		return err
	}
	if err := cmd.Wait(); err != nil {
		return err
	}
	return os.Rename(tmp, out)
}

func (f Film) render(p paths) error {
	nfr := int(f.Duration * FPS)
	type job struct {
		ci, f0, f1 int
		out        string
	}
	jobs := make(chan job)
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for j := range jobs {
				if err := f.renderChunk(p, j.ci, j.f0, j.f1, j.out); err != nil {
					errs <- err
					for range jobs { // drain, so the sender doesn't block
					}
					return
				}
				fmt.Println("done", j.out)
			}
		})
	}
	for i, s := 0, 0; s < nfr; i, s = i+1, s+chunkFrames {
		out := filepath.Join(p.vid, fmt.Sprintf("chunk_%02d.mp4", i))
		if _, err := os.Stat(out); err == nil {
			continue
		}
		jobs <- job{i, s, min(s+chunkFrames, nfr), out}
	}
	close(jobs)
	wg.Wait()
	close(errs)
	return <-errs
}

func (f Film) check(p paths) error {
	r, err := renderer.New(p.bsp, p.valve)
	if err != nil {
		return err
	}
	var bad []float64
	for fr := range int(f.Duration * FPS) {
		t := float64(fr) / FPS
		if eye, _ := f.Camera(t); r.Solid(eye) {
			bad = append(bad, math.Round(t*100)/100)
		}
	}
	fmt.Println("camera-in-solid frames:", len(bad), bad[:min(len(bad), 40)])
	return nil
}

var errUsage = errors.New("usage: video check|render|audio|reel|stills T")

func (f Film) run(args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	p, err := f.paths()
	if err != nil {
		return err
	}
	switch args[0] {
	case "check":
		if err := CheckReel(f.Reel); err != nil {
			return err
		}
		return f.check(p)
	case "reel":
		bd := filepath.Dir(p.vid)
		return Reel(filepath.Join(p.vid, "full.mp4"), filepath.Join(bd, f.Map+"_walkthrough.mp4"), f.Reel)
	case "render":
		return f.render(p)
	case "audio":
		x, err := f.Audio(p.valve)
		if err != nil {
			return err
		}
		return mapkit.WriteWAV(filepath.Join(p.vid, "audio.wav"), x, SampleRate)
	case "stills":
		for _, a := range args[1:] {
			t, err := strconv.ParseFloat(a, 64)
			if err != nil {
				return err
			}
			fr := int(t * FPS)
			if err := f.renderChunk(p, 0, fr, fr+1, filepath.Join(p.vid, fmt.Sprintf("still_%05.1f.mp4", t))); err != nil {
				return err
			}
		}
		return nil
	}
	return errUsage
}

// Main runs a walkthrough program (see the package comment for its commands).
func Main(f Film) {
	if err := f.run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, f.Map+" video:", err)
		os.Exit(1)
	}
}

// ------------------------------------------------------------------ soundtrack helpers

var errNoData = errors.New("no data chunk")

// ReadWAV reads 16-bit mono PCM as -1..1 samples.
func ReadWAV(path string) ([]float64, error) {
	d, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	for i := 12; i+8 <= len(d); {
		id, n := string(d[i:i+4]), int(binary.LittleEndian.Uint32(d[i+4:]))
		if id == "data" {
			x := make([]float64, n/2)
			for k := range x {
				x[k] = float64(int16(binary.LittleEndian.Uint16(d[i+8+2*k:]))) / 32768 //nolint:gosec // 16-bit PCM is signed
			}
			return x, nil
		}
		i += 8 + n + n%2
	}
	return nil, fmt.Errorf("%w: %s", errNoData, path)
}

// Lowpass is a moving average over k samples, centred like numpy's convolve(x, ones(k)/k, "same").
func Lowpass(x []float64, k int) []float64 {
	sum := make([]float64, len(x)+1)
	for i, v := range x {
		sum[i+1] = sum[i] + v
	}
	out := make([]float64, len(x))
	for i := range x {
		lo, hi := max(i-k/2, 0), min(i+(k-1)/2+1, len(x))
		out[i] = (sum[hi] - sum[lo]) / float64(k)
	}
	return out
}

// Gains samples g along the film every 0.1 s, for Interp.
type Gains struct{ ts, vs []float64 }

// Sample samples g(t) every 0.1 s from 0 to dur.
func Sample(dur float64, g func(t float64) float64) Gains {
	var s Gains
	for k := 0; float64(k)*0.1 < dur+0.1; k++ {
		t := float64(k) * 0.1
		s.ts = append(s.ts, t)
		s.vs = append(s.vs, g(t))
	}
	return s
}

// At interpolates the samples linearly (numpy's interp: clamped at the ends).
func (s Gains) At(t float64) float64 {
	k := int(t / 0.1)
	switch {
	case t <= 0:
		return s.vs[0]
	case k+1 >= len(s.vs):
		return s.vs[len(s.vs)-1]
	}
	return s.vs[k] + (s.vs[k+1]-s.vs[k])*(t-s.ts[k])/(s.ts[k+1]-s.ts[k])
}

// Finish fades the mix in over 0.6 s and out over 0.8 s, then normalises its peak to 0.8.
func Finish(mix []float64) []float64 {
	dur := float64(len(mix)) / SampleRate
	peak := 0.0
	for i := range mix {
		t := float64(i) / SampleRate
		mix[i] *= min(max(min(t/0.6, (dur-t)/0.8), 0), 1)
		peak = max(peak, math.Abs(mix[i]))
	}
	for i := range mix {
		mix[i] = min(max(mix[i]/(peak+1e-9)*0.8, -1), 1)
	}
	return mix
}

// Cap is a caption shown from T0 for Hold seconds; an all-caps message is drawn as the big title.
type Cap struct {
	T0, Hold float64
	Msg      string
}

// Titled is a Setup for a still world: the captions fade in and out over the frames, and the film fades in from
// and out to black.
func Titled(dur float64, caps ...Cap) func(*renderer.Renderer) (Scene, error) {
	return func(*renderer.Renderer) (Scene, error) {
		ovs := make([]Overlay, len(caps))
		for i, c := range caps {
			ovs[i] = Caption(c.Msg, c.Msg == strings.ToUpper(c.Msg))
		}
		return Scene{Post: func(img []byte, t float64) {
			for i, c := range caps {
				ovs[i].Draw(img, Fade(t, c.T0, c.Hold, 0.3, 0.6))
			}
			if fo := min(1, t/0.6, (dur-t)/0.8); fo < 1 {
				Scale(img, fo)
			}
		}}, nil
	}
}

// Noise is n samples of white noise from r.
func Noise(r *rand.Rand, n int) []float64 {
	x := make([]float64, n)
	for i := range x {
		x[i] = r.NormFloat64()
	}
	return x
}
