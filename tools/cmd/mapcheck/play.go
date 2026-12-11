package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/play"
)

// maxPlayNodes caps the walk grid of `mapcheck play`, the gameplay report (a node is 32 x 32 units; the biggest maps
// use about 25,000).
const maxPlayNodes = 400_000

// playReport prints the gameplay report and, given a path, draws the plan. It never fails the build: its
// "look at" list is for a designer to weigh.
func playReport(m *bspfile.BSP, bspPath string, args []string) {
	var spawns, pickups []play.Thing
	for _, e := range m.Entities {
		cls := e.Get("classname")
		p, ok := origin(e)
		if !ok {
			continue
		}
		switch {
		case cls == "info_player_deathmatch":
			spawns = append(spawns, play.Thing{Class: cls, Pos: p})
		case strings.HasPrefix(cls, "weapon_") || strings.HasPrefix(cls, "ammo_") || strings.HasPrefix(cls, "item_"):
			pickups = append(pickups, play.Thing{Class: cls, Pos: p})
		}
	}
	name := strings.TrimSuffix(filepath.Base(bspPath), ".bsp")
	r := play.Analyze(name, m, spawns, pickups, maxPlayNodes)
	if err := r.Print(os.Stdout, m); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(args) > 0 {
		if err := r.Plan(args[0]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println("\nplan:", args[0])
	}
}
