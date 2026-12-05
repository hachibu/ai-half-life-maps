package video

import "math"

// Exposure limits: frames darker than ExposureTarget (mean level, 0-255) are lifted towards it with a gamma curve,
// never past ExposureMinGamma, so a blackout or a night shot stays moody but readable on a phone.
const (
	ExposureTarget   = 92.0
	ExposureMinGamma = 0.5
)

// AutoExpose brightens a dark rgb24 frame in place. Each frame's gamma follows its own mean level, so the lift
// changes smoothly with the shot and needs no state between frames (chunks render in parallel). Frames at or
// above ExposureTarget are left alone.
func AutoExpose(img []byte) {
	var sum, n float64
	for i := 0; i < len(img); i += 9 {
		sum += float64(img[i])
		n++
	}
	if n == 0 {
		return
	}
	mean := sum / n
	if mean >= ExposureTarget {
		return
	}
	g := math.Log(ExposureTarget/255) / math.Log(math.Max(mean, 1)/255)
	g = math.Max(g, ExposureMinGamma)
	var lut [256]byte
	for v := range lut {
		lut[v] = byte(math.Round(255 * math.Pow(float64(v)/255, g)))
	}
	for i, v := range img {
		img[i] = lut[v]
	}
}
