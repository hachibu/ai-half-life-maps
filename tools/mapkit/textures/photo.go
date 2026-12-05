package textures

import (
	"image"
	"image/png"
	"os"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
)

// Photo is a texture from a photo in tools/mapkit/photos, scaled to w x h by averaging (so a seamless photo stays
// seamless), its brightness and colour scaled by tint (1, 1, 1 keeps it). It panics on a missing or unreadable
// file, like Base on an unknown name: the photo is part of the source.
func Photo(file string, w, h int, tint paint.Col) Draw {
	return func() *paint.Canvas {
		p, err := mapkit.PhotoPath(file)
		if err != nil {
			panic(err)
		}
		f, err := os.Open(p)
		if err != nil {
			panic(err)
		}
		defer f.Close() //nolint:errcheck // read only
		src, err := png.Decode(f)
		if err != nil {
			panic(file + ": " + err.Error())
		}
		return resample(src, w, h, tint)
	}
}

// resample box-filters src down (or up) to w x h.
func resample(src image.Image, w, h int, tint paint.Col) *paint.Canvas {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	out := paint.NewCanvas(w, h, paint.Col{})
	for y := range h {
		y0, y1 := y*sh/h, max((y+1)*sh/h, y*sh/h+1)
		for x := range w {
			x0, x1 := x*sw/w, max((x+1)*sw/w, x*sw/w+1)
			var c paint.Col
			n := 0.0
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					r, g, bl, _ := src.At(b.Min.X+sx, b.Min.Y+sy).RGBA()
					c[0] += float64(r >> 8)
					c[1] += float64(g >> 8)
					c[2] += float64(bl >> 8)
					n++
				}
			}
			out.Set(x, y, paint.Col{c[0] / n * tint[0], c[1] / n * tint[1], c[2] / n * tint[2]})
		}
	}
	return out
}
