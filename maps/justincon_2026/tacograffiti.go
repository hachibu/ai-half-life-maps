package main

import (
	"strings"

	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

const texTacoTag = "TACO_TAG"

// Hand-drawn paint strokes for the two lines on the pickup lane's stucco.
// Varying the baseline and thinning the edges lets the wall show through.
func tacoGraffiti() *paint.Canvas {
	im := paint.NewCanvas(256, 128, col{230, 209, 176})
	tile := stucco()
	for x := 0; x < 256; x += 64 {
		for y := 0; y < 128; y += 64 {
			im.AlphaComposite(tile, x, y)
		}
	}
	glyphs := map[rune][]string{
		'D':  {"06 02 11 42 66 6C 4G 0H 00"},
		'O':  {"20 50 72 7A 5G 2H 0F 05 20"},
		'N':  {"0H 10 6G 80"},
		'T':  {"01 91", "50 3H"},
		'M':  {"0H 10 4A 90 8H"},
		'A':  {"0H 40 60 8G", "28 77"},
		'K':  {"0H 10", "80 19 8H"},
		'E':  {"80 10 0H 7G", "18 67"},
		'I':  {"20 70", "50 3H", "0H 6G"},
		'\'': {"21 14"},
	}
	const digits = "0123456789ABCDEFGH"
	ink := col{63, 29, 56}
	plum := col{119, 39, 77}
	r := tx.Seeded("taco-drive-through-tag")
	row := func(word string, x, y, scale float64) {
		for _, ch := range word {
			if ch == ' ' {
				x += 8 * scale
				continue
			}
			jitter := float64(r.IntN(4)) - 1.5
			for _, path := range glyphs[ch] {
				var pts []float64
				for point := range strings.FieldsSeq(path) {
					u, v := float64(strings.IndexByte(digits, point[0])), float64(strings.IndexByte(digits, point[1]))
					pts = append(pts, x+(u+0.19*(17-v))*scale, y+v*scale+jitter-0.055*x)
				}
				im.Line(pts, ink, 5)
				im.Line(pts, plum, 3)
				for i := 0; i < len(pts); i += 2 {
					for range 5 {
						im.Set(int(pts[i])+r.IntN(11)-5, int(pts[i+1])+r.IntN(9)-4, col{170, 122, 131})
					}
				}
			}
			advance := 11.0
			if ch == '\'' {
				advance = 4
			}
			x += advance * scale
		}
	}
	row("DON'T MAKE", 22, 35, 1.95)
	row("ME DO IT", 55, 77, 2.0)
	im.Line([]float64{54, 112, 105, 106, 161, 102, 212, 96, 200, 102}, plum, 3)
	for _, d := range [][3]float64{{26, 65, 7}, {64, 64, 5}, {142, 55, 9}, {60, 105, 6}, {137, 101, 10}, {203, 96, 4}} {
		im.Line([]float64{d[0], d[1], d[0] + 0.4, d[1] + d[2]}, plum, 1)
	}
	return im
}
