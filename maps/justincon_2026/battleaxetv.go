package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	"image/gif"
	"os"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

const battleaxeChannel = "sprites/justincon_2026_battleaxe.spr"

//go:embed tv_art/battleaxe_2.gif
var battleaxeGIF []byte

// The source is a two-colour pixel animation with transparent delta frames.
// Composite them on the CRT and retain the holds in the original 10 Hz timing.
func writeBattleaxeTV(valve string) error {
	show, err := gif.DecodeAll(bytes.NewReader(battleaxeGIF))
	if err != nil {
		return err
	}
	const size = 48
	screen := image.NewRGBA(image.Rect(0, 0, show.Config.Width, show.Config.Height))
	var frames [][]byte
	var palette [256][3]uint8
	for i, patch := range show.Image {
		draw.Draw(screen, patch.Bounds(), patch, patch.Bounds().Min, draw.Over)
		pixels := make([]byte, size*size)
		for y := range screen.Rect.Dy() {
			for x := range screen.Rect.Dx() {
				c := screen.RGBAAt(x, y)
				if c.G != 0 {
					palette[1] = [3]uint8{c.R, c.G, c.B}
					pixels[(y+(size-screen.Rect.Dy())/2)*size+x+(size-screen.Rect.Dx())/2] = 1
				}
			}
		}
		for range show.Delay[i] / 10 {
			frames = append(frames, pixels)
		}
	}
	// CSprite loops modulo (frameCount-1). Supply a duplicate loop endpoint.
	frames = append(frames, frames[0])
	path := filepath.Join(valve, battleaxeChannel)
	if err := mapkit.WriteSPR(path, size, size, frames, palette, size/2); err != nil {
		return err
	}
	// The standard writer creates billboard sprites. A TV has a fixed world
	// orientation (SPR_ORIENTED = 3 in the GoldSrc v2 header).
	sprite, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if _, err = sprite.WriteAt([]byte{3, 0, 0, 0}, 8); err != nil {
		_ = sprite.Close()
		return err
	}
	return sprite.Close()
}

func init() { register(feature{name: "BattleAxe TV broadcast", models: writeBattleaxeTV}) }
