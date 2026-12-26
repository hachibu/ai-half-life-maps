package main

import (
	"errors"
	"fmt"
	"strings"

	"halflifemaps/tools/renderer"
)

type boardPanel struct {
	ti          int16
	off, on     int32
	start, stop float64
}

func (p boardPanel) frame(t float64) int32 {
	if t >= p.start && t < p.stop {
		return p.on
	}
	return p.off
}

var errBoardFrame = errors.New("missing match-board model or alternate texture")

// matchBoard finds the two steady states of each stage display from its compiled
// brush face. Every panel has its own texture, so its texinfo can be switched
// without affecting the wall, the scoreboard or another renderer worker.
func matchBoard(r *renderer.Renderer) ([]boardPanel, error) {
	const tReset = tPower + 45
	windows := map[string][2]float64{
		"board_street": {tBreaker, tReset},
		"board_garage": {tGarage, tReset},
		"board_arcade": {tPower, tReset},
		"board_armory": {tArmoryOpen, tArmoryOpen + doorWait},
	}
	textures := map[string]int32{}
	for i, tex := range r.M.Textures {
		textures[strings.ToUpper(tex.Name)] = int32(i)
	}
	var panels []boardPanel
	for mi, kv := range r.MInfo {
		name := kv["targetname"]
		window, ok := windows[name]
		if !ok {
			continue
		}
		model := r.M.Models[mi]
		for _, face := range r.M.Faces[model.FirstFace : model.FirstFace+model.NumFaces] {
			off := r.M.TexInfo[face.TexInfo].Miptex
			texture := strings.ToUpper(r.M.Textures[off].Name)
			if !strings.HasPrefix(texture, "+0") {
				continue
			}
			on, ok := textures["+A"+texture[2:]]
			if !ok {
				return nil, fmt.Errorf("%w: %s", errBoardFrame, texture)
			}
			panels = append(panels, boardPanel{face.TexInfo, off, on, window[0], window[1]})
			delete(windows, name)
		}
	}
	if len(windows) != 0 {
		return nil, fmt.Errorf("%w: %v", errBoardFrame, windows)
	}
	return panels, nil
}
