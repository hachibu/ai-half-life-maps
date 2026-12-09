package main

import (
	"halflifemaps/tools/mapkit/paint"
	"halflifemaps/tools/mapkit/textures"
)

// skylineW and skylineH are the size of the skyline texture in pixels; each pixel covers skylineScale units.
const (
	skylineW, skylineH = 512, 192
	skylineScale       = 2.0
)

// see is the colour a {texture leaves out: palette index 255 in the WAD, drawn as a hole.
var see = col{0, 0, 255}

// skyline is the nearer of the two layers of the far city of Venice, as a see-through silhouette: a rank of warm
// facades with roofs and chimneys, a campanile and two domed churches, standing on a solid band. It is a cut-out ({ texture), so
// the sky shows between the shapes. Shapes are drawn unsmoothed so no edge pixel mixes with the key colour, and
// nothing crosses the left or right edge, so the texture tiles along a wall.
func skyline() *paint.Canvas {
	r := textures.Seeded("venice skyline")
	im := paint.NewCanvas(skylineW, skylineH, see)
	const base = skylineH
	warm := []col{{184, 142, 104}, {176, 104, 92}, {200, 188, 158}, {156, 92, 70}}
	roof := col{176, 84, 58}
	// the near rank: warm facades with windows, roofs and chimneys
	for x := 0; x < skylineW; {
		w := min(36+r.IntN(36), skylineW-x)
		top := float64(base - 44 - r.IntN(34))
		c := warm[r.IntN(len(warm))].Scale(0.92)
		fx, fw := float64(x), float64(w)
		im.Rect(fx, top, fx+fw, base, c)
		im.Polygon([]float64{fx - 2, top, fx + fw + 2, top, fx + fw/2, top - 9 - float64(r.IntN(5))}, roof)
		if r.Float64() < 0.6 {
			cx := fx + 6 + float64(r.IntN(max(w-18, 1)))
			im.Rect(cx, top-16, cx+5, top-2, roof.Scale(0.8))
		}
		for wy := top + 8; wy < base-8; wy += 16 {
			for wx := fx + 6; wx+5 < fx+fw-3; wx += 12 {
				im.Rect(wx, wy, wx+5, wy+8, c.Scale(0.45))
			}
		}
		x += w
	}
	campanile(im, 120)
	dome(im, 370, 62, 76)
	dome(im, 468, 30, 40)
	return im
}

// campanile is a brick bell tower with a belfry and a green pyramid roof, 20 px wide, standing on the rank.
func campanile(im *paint.Canvas, x float64) {
	brick, green := col{168, 88, 62}, col{98, 132, 112}
	im.Rect(x, 34, x+20, skylineH, brick)
	im.Rect(x-2, 30, x+22, 34, brick.Scale(1.15)) // the cornice under the belfry
	im.Rect(x+3, 14, x+17, 30, brick)             // the belfry...
	im.Rect(x+6, 17, x+9, 28, col{40, 30, 26})    // ...with its two arches
	im.Rect(x+11, 17, x+14, 28, col{40, 30, 26})
	im.Polygon([]float64{x + 1, 14, x + 19, 14, x + 10, -4}, green)
	im.Rect(x+9, -10, x+11, -3, col{214, 178, 70}) // a gilded angel, as a spike
	for wy := 48.0; wy < skylineH-20; wy += 26 {
		im.Rect(x+8, wy, x+12, wy+9, brick.Scale(0.45))
	}
}

// dome is a domed church: a drum with windows, a pale dome with a lantern on top, standing on the rank. cx is the
// centre, r the dome's radius and top the height of the drum's top edge in pixels.
func dome(im *paint.Canvas, cx, r, top float64) {
	stone, lead := col{226, 218, 200}, col{138, 160, 150}
	im.Rect(cx-r, top, cx+r, skylineH, stone)
	for wx := cx - r + 8; wx+6 < cx+r-4; wx += 16 {
		im.Rect(wx, top+8, wx+6, top+22, stone.Scale(0.45))
	}
	im.Chord(cx-r, top-r*0.95, cx+r, top+r*0.95, 180, 360, lead)
	im.Rect(cx-4, top-r*0.95-12, cx+4, top-r*0.95+2, stone)
	im.Polygon([]float64{cx - 5, top - r*0.95 - 12, cx + 5, top - r*0.95 - 12, cx, top - r*0.95 - 24}, lead)
}

// skylineFar is the farther layer, hazier and paler (the colours of the sky's haze) so it reads as distance: taller
// blocks, a pair of towers and big domes, with no windows. It stands 3 units behind the near layer, and shows
// through its gaps.
func skylineFar() *paint.Canvas {
	r := textures.Seeded("venice skyline far")
	im := paint.NewCanvas(skylineW, skylineH, see)
	const base = skylineH
	tones := []col{{196, 214, 240}, {204, 220, 244}, {188, 208, 238}, {210, 224, 246}}
	for x := 0; x < skylineW; {
		w := min(30+r.IntN(34), skylineW-x)
		top := float64(base - 84 - r.IntN(66))
		c := tones[r.IntN(len(tones))]
		fx, fw := float64(x), float64(w)
		im.Rect(fx, top, fx+fw, base, c)
		if r.Float64() < 0.7 {
			im.Polygon([]float64{fx, top, fx + fw, top, fx + fw/2, top - 7 - float64(r.IntN(6))}, c.Scale(0.94))
		}
		x += w
	}
	for _, x := range []float64{44, 300} { // two slim towers with pointed caps
		c := col{192, 212, 240}
		im.Rect(x, 40, x+12, base, c)
		im.Polygon([]float64{x - 1, 40, x + 13, 40, x + 6, 20}, c.Scale(0.92))
	}
	for _, d := range [][3]float64{{208, 46, 92}, {430, 58, 110}} { // domes: centre, radius, top of the drum
		c := col{212, 226, 246}
		im.Rect(d[0]-d[1], d[2], d[0]+d[1], base, c)
		im.Chord(d[0]-d[1], d[2]-d[1]*0.95, d[0]+d[1], d[2]+d[1]*0.95, 180, 360, c.Scale(0.94))
		im.Rect(d[0]-3, d[2]-d[1]*0.95-10, d[0]+3, d[2]-d[1]*0.95+2, c)
	}
	return im
}
