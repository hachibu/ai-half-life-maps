package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"

	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Each 128×96 tile contains one machine's original marquee and gameplay art.
// The fixed tile positions match the west bank, island and pinball row in arcadeRoom.
//
//go:embed arcade_art/cabinet_faces.png
var arcadeArtwork []byte

func registerCabinetArt(add func(string, tx.Draw)) {
	sheet, err := png.Decode(bytes.NewReader(arcadeArtwork))
	if err != nil {
		panic(fmt.Errorf("decoding arcade cabinet art: %w", err))
	}
	crop := func(name string, tile, x, y, w, h, outW, outH int, clockwise bool) {
		origin := image.Pt(tile%4*128+x, 16+tile/4*96+y)
		add(name, func() *paint.Canvas {
			im := paint.NewTransparent(w, h)
			dst := image.RGBA{Pix: im.Pix, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}
			draw.Draw(&dst, dst.Bounds(), sheet, origin, draw.Src)
			im = im.ResizeNearest(outW, outH)
			if clockwise {
				im = im.Rotate90().Rotate90().Rotate90()
			}
			return im
		})
	}
	for i := range arcadeUprights {
		crop(arcadeFace("GAME", i), i, 2, 32, 80, 60, 80, 64, false)
		crop(arcadeFace("LOGO", i), i, 2, 2, 124, 26, 128, 32, false)
	}
	for i := range 4 {
		crop(arcadeFace("FIELD", i), 11+i, 2, 2, 52, 88, 64, 96, true)
		crop(arcadeFace("GLASS", i), 11+i, 57, 2, 68, 84, 64, 80, false)
	}
	crop("ARC_ORBIT_GRAB", 15, 2, 2, 124, 26, 128, 32, false)
	crop("ARC_POLAR_PUCK", 16, 2, 2, 64, 92, 64, 96, false)
}

func arcadeFace(kind string, index int) string {
	return fmt.Sprintf("ARC_%s%02d", kind, index)
}

// The on-screen illustrations use brush faces so the scene renderer can show
// the same pixel artwork as the engine. The machine bodies stay in one model.
func (g *gen) arcadeFaces(k houseKit) {
	for i, machine := range arcadeUprights {
		x, y := machine.x, machine.y
		k.s(arcadeFace("GAME", i), x+23, y-11, bf+36, x+25, y+11, bf+62, "e", &g.decor, texMetal)
		k.s(arcadeFace("LOGO", i), x+24, y-14, bf+66, x+26, y+14, bf+76, "e", &g.decor, texMetal)
	}
	for i := range 4 {
		y := float64(-172 + 34*i)
		k.fitTop(191, y-12, bf+33, 231, y+12, bf+34, arcadeFace("FIELD", i))
		k.s(arcadeFace("GLASS", i), 229, y-12, bf+38, 231, y+12, bf+64, "w", &g.decor, texMetal)
	}
	k.s("ARC_ORBIT_GRAB", 202, 10, bf+66, 204, 46, bf+74, "w", &g.decor, texMetal)
	k.fitTop(63, -37, bf+31, 107, 47, bf+32, "ARC_POLAR_PUCK")
}
