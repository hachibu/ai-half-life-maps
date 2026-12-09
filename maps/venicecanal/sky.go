package main

import (
	"math"
	"os"
	"path/filepath"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/noise"
)

// sunDir is the direction of the sun: opposite the way light_environment's light travels (angles "0 215 0",
// pitch -55).
var sunDir = mapkit.V3{0.47, 0.33, 0.82}.Unit()

func mixc(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

// sunnySky is the sky's colour in direction d: deep blue overhead fading to a pale haze at the horizon, a bright
// sun with a soft halo, and a scatter of white cumulus clouds that thin out towards the horizon.
func sunnySky(d mapkit.V3) [3]float64 {
	d = d.Unit()
	up := math.Max(d[2], 0)
	c := mixc([3]float64{176, 214, 244}, [3]float64{38, 104, 214}, math.Pow(up, 0.55))
	if d[2] < 0 { // below the horizon, seen only through gaps: warm haze
		return mixc([3]float64{176, 214, 244}, [3]float64{210, 214, 205}, math.Min(-d[2]*3, 1))
	}
	// clouds: fractal noise on a plane overhead, strongest high up, fading into the haze at the horizon
	if d[2] > 0.06 {
		px, py := d[0]/(d[2]+0.35)*1.6, d[1]/(d[2]+0.35)*1.6
		n := noise.Fractal(11, px, py, 5)*0.5 + 0.5
		cloud := math.Min(math.Max((n-0.52)/0.2, 0), 1) * math.Min((d[2]-0.06)/0.25, 1)
		shade := 0.88 + 0.12*math.Min(math.Max((n-0.52)/0.3, 0), 1)
		c = mixc(c, [3]float64{255 * shade, 255 * shade, 255}, cloud*0.92)
	}
	// sun and halo
	cos := d.Dot(sunDir)
	halo := math.Pow(math.Max(cos, 0), 40) * 0.45
	disc := math.Min(math.Max((cos-0.9985)/0.0007, 0), 1)
	c = mixc(c, [3]float64{255, 250, 225}, math.Min(halo+disc, 1))
	return c
}

// writeSkybox writes the six faces of the sunny sky as <prefix>rt.tga ... (the game's gfx/env layout).
func writeSkybox(prefix string) error {
	if err := os.MkdirAll(filepath.Dir(prefix), 0o750); err != nil {
		return err
	}
	const n = 256
	for _, f := range mapkit.SkyFaces {
		px := make([]float64, 0, n*n*3)
		for j := range n {
			for i := range n {
				s := (float64(i)+0.5)/n*2 - 1
				t := 1 - (float64(j)+0.5)/n*2
				c := sunnySky(mapkit.SkyDir(f, s, t))
				px = append(px, c[0], c[1], c[2])
			}
		}
		if err := mapkit.WriteTGA(prefix+f+".tga", n, n, mapkit.ToBytes(px)); err != nil {
			return err
		}
	}
	return nil
}
