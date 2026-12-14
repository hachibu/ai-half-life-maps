// Command video streams one continuous camera segment from a weather snapshot to FFmpeg.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"

	"halflifemaps/tools/renderer"
	"halflifemaps/tools/video"
)

type frame struct {
	Eye, Target, Plane [3]float64
	Yaw, Time, FOV     float64
}

func render() error {
	var frames []frame
	if err := json.NewDecoder(os.Stdin).Decode(&frames); err != nil {
		return err
	}
	r, err := renderer.New(os.Args[1], os.Args[2])
	if err != nil {
		return err
	}
	plane := make(map[int]renderer.Transform)
	for i, kv := range r.MInfo {
		if kv["targetname"] == "plane" || kv["targetname"] == "plane_rotors" {
			plane[i] = renderer.Transform{}
		}
	}
	for _, f := range frames {
		s, c := math.Sincos(f.Yaw)
		for i := range plane {
			plane[i] = renderer.Transform{R: [3][3]float64{{c, -s, 0}, {s, c, 0}, {0, 0, 1}}, T: f.Plane}
		}
		pixels := r.Frame(f.Eye, f.Target, f.Time, 960, 540, f.FOV, plane)
		video.AutoExpose(pixels)
		if _, err := os.Stdout.Write(pixels); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: video snapshot.bsp valve")
		os.Exit(2)
	}
	if err := render(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
