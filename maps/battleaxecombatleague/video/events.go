package main

// The fight-night events as the game plays them, on the video's clock: the red corner's WALKOUT button is pressed
// on the way out of the locker room (runway pyro, red strobes, the roar, the announcement), and the cage is locked
// once the camera is inside it (gates slide shut, the bell, the announcement). The jumbotron turns throughout.
// Timings and distances match the entities in ../interactive.go.

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"halflifemaps/tools/mapkit/paint"
	"halflifemaps/tools/renderer"
	"halflifemaps/tools/video"
)

const (
	tPress   = 2.4  // the red WALKOUT button is pressed (it's at the right of the frame then)
	pyroTime = 7.0  // walkout pyro and strobes, as in the map
	roarTime = 6.0  // walkout roar (then a 2 s fade), as in the map
	tLock    = 15.4 // LOCK CAGE pressed: the camera has just stepped into the cage
	gateHalf = 35.0 // each gate half slides this far...
	gateSpd  = 50.0 // ...at this speed
	gateWait = 15.0 // and stays shut this long
	bellTime = 2.8  // three strikes
	btnIn    = 4.0  // the button presses in this far (box depth 6, lip 2)
	btnSpd   = 40.0 //
	textHold = 4.0  // game_text holdtime, fade in 0.05, fade out 0.6
)

var errMissing = errors.New("missing entity")

// gateShut is how far the gates have slid toward each other at t (0 = resting open, gateHalf = shut).
func gateShut(t float64) float64 {
	move := gateHalf / gateSpd
	switch d := t - tLock; {
	case d < 0:
		return 0
	case d < move:
		return gateSpd * d
	case d < move+gateWait:
		return gateHalf
	default:
		return max(0, gateHalf-gateSpd*(d-move-gateWait))
	}
}

// strobe is whether the corner strobes are lit at t: their pattern "zzzaaa" plays 10 letters a second.
func strobe(t float64) bool {
	return t >= tPress && t < tPress+pyroTime && int((t-tPress)*10)%6 < 3
}

// backdrop darkens a soft band across the frame at height y (0..1) so a glowing announcement reads over a bright
// crowd; alpha fades it with the text.
func backdrop(img []byte, y, alpha float64) {
	if alpha <= 0 {
		return
	}
	cy, half := float64(video.Height)*y, 30.0
	for row := max(0, int(cy-2*half)); row < min(video.Height, int(cy+2*half)); row++ {
		d := math.Abs(float64(row)-cy) / half
		k := 1 - 0.85*alpha*math.Exp(-d*d*d*d/4) // flat-topped, so the whole line sits on dark
		for i := row * video.Width * 3; i < (row+1)*video.Width*3; i++ {
			img[i] = uint8(float64(img[i]) * k)
		}
	}
}

func rz(a float64) [3][3]float64 {
	c, s := math.Cos(a), math.Sin(a)
	return [3][3]float64{{c, -s, 0}, {s, c, 0}, {0, 0, 1}}
}

// yawDir is the unit move direction of a mover's "angles" key ("0 180 0" -> -x).
func yawDir(angles string) ([3]float64, error) {
	f := strings.Fields(angles)
	if len(f) != 3 {
		return [3]float64{}, errMissing
	}
	yaw, err := strconv.ParseFloat(f[1], 64)
	if err != nil {
		return [3]float64{}, err
	}
	a := yaw * math.Pi / 180
	return [3]float64{math.Round(math.Cos(a)*1e9) / 1e9, math.Round(math.Sin(a)*1e9) / 1e9, 0}, nil
}

type mover struct {
	mi  int
	dir [3]float64
}

// events is the video's Setup: the titled world plus the moving entities, the pyro and the two announcements.
func events(r *renderer.Renderer) (video.Scene, error) {
	sc, err := video.Titled(path.End(), captions...)(r)
	if err != nil {
		return sc, err
	}
	jumbo, speed := -1, 0.0
	var gates []mover
	button := mover{mi: -1}
	for mi, kv := range r.MInfo {
		switch {
		case kv["targetname"] == "jumbotron":
			jumbo = mi
			if speed, err = strconv.ParseFloat(kv["speed"], 64); err != nil {
				return sc, err
			}
		case kv["targetname"] == "cage_gate":
			d, err := yawDir(kv["angles"])
			if err != nil {
				return sc, err
			}
			gates = append(gates, mover{mi, d})
		case kv["classname"] == "func_button" && kv["target"] == "red_mm":
			d, err := yawDir(kv["angles"])
			if err != nil {
				return sc, err
			}
			button = mover{mi, d}
		}
	}
	if jumbo < 0 || len(gates) != 4 || button.mi < 0 {
		return sc, errMissing
	}
	sc.Dyn = func(t float64) map[int]renderer.Transform {
		dyn := map[int]renderer.Transform{jumbo: {R: rz(speed * t * math.Pi / 180), T: r.MOrigin[jumbo]}}
		s := gateShut(t)
		for _, g := range gates {
			dyn[g.mi] = renderer.Transform{R: renderer.Identity, T: [3]float64{g.dir[0] * s, g.dir[1] * s, 0}}
		}
		in := min(max(btnSpd*(t-tPress), 0), btnIn)
		dyn[button.mi] = renderer.Transform{R: renderer.Identity, T: [3]float64{button.dir[0] * in, button.dir[1] * in, 0}}
		return dyn
	}
	sc.Sprites = func(t float64) map[string]bool {
		return map[string]bool{"red_pyro": t >= tPress && t < tPress+pyroTime, "blue_pyro": false}
	}
	walk := video.GlowText("THE RED CORNER IS WALKING OUT!", 0.25, paint.Col{255, 60, 50})
	lock := video.GlowText("THE CAGE IS LOCKED!  Gates open in 15 seconds.", 0.25, paint.Col{255, 230, 120})
	titled := sc.Post
	sc.Post = func(img []byte, t float64) {
		if strobe(t) { // the red strobes wash the stage and runway; only near them
			if eye, _ := path.At(t); eye[1] > -1700 && eye[1] < -600 && math.Abs(eye[0]) < 400 { // out of the room
				for i := 0; i+2 < len(img); i += 3 {
					img[i] = uint8(min(float64(img[i])*1.15+10, 255))
					img[i+1] = uint8(float64(img[i+1]) * 0.9)
					img[i+2] = uint8(float64(img[i+2]) * 0.9)
				}
			}
		}
		for _, m := range []struct {
			o  video.Overlay
			t0 float64
		}{{walk, tPress}, {lock, tLock}} {
			a := video.Fade(t, m.t0, textHold, 0.05, 0.6)
			backdrop(img, 0.25, a)
			m.o.Draw(img, a)
		}
		titled(img, t)
	}
	return sc, nil
}
