package main

import (
	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

const texEndiTag = "ENDI_TAG"

// endiGraffiti is ENDI sprayed on the yard side of Rewind Video's back room, east of the yard door: fat letters in
// teal with a dark outline and a white highlight, a few drips and overspray, on the wall's own concrete. The
// texture is fitted to the whole 88 x 120 face, so the top of the canvas is the top of the wall and the letters
// sit at about eye height.
func endiGraffiti() *paint.Canvas {
	im := paint.NewCanvas(96, 128, col{128, 128, 128})
	base := tx.Base("CONCRETE")()
	for x := 0; x < 96; x += base.W {
		for y := 0; y < 128; y += base.H {
			im.AlphaComposite(base, x, y)
		}
	}
	const cx, cy = 48.0, 70.0
	font := tx.Bold(30)
	ink, paint1, shine := col{24, 20, 40}, col{40, 200, 190}, col{225, 255, 250}
	for _, d := range [][2]float64{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-2, -2}, {2, 2}, {-2, 2}, {2, -2}, {3, 3}} {
		im.Text(cx+d[0], cy+d[1], "ENDI", ink, font, "mm")
	}
	im.Text(cx, cy, "ENDI", paint1, font, "mm")
	im.Text(cx-1, cy-1, "ENDI", shine, tx.Bold(30), "mm")
	im.Text(cx, cy, "ENDI", paint1, font, "mm")
	r := tx.Seeded("endi-tag")
	for _, x := range []float64{17, 36, 58, 77} { // drips under the letters
		l := 4 + float64(r.IntN(9))
		im.Line([]float64{x, cy + 10, x, cy + 10 + l}, paint1, 2)
	}
	for range 60 { // overspray
		x, y := 8+r.IntN(80), int(cy)-18+r.IntN(36)
		im.Set(x, y, col{70, 170, 165})
	}
	im.Line([]float64{14, cy + 16, 50, cy + 18, 84, cy + 14}, ink, 2) // an underline swoosh
	return im
}
