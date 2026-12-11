package main

import (
	"math"

	"halflifemaps/tools/mapkit"
)

// The plough's snowbank on the dry southwest approach to the rink, between the park snowman and the south gate.
// A playtest (18 bot matches) found the rink the deadliest place to cross: at eight players its ice took 12.8% of
// all kills, most on the west half. The bank is angled so a player coming up from the south road can break sight
// with the west half of the ice before crossing; the gate, the ice and the plane's boarding pads stay clear. It is
// solid world brushes: clip brushes stop players but not bullets or sight, so they would be no cover.

const (
	bankX, bankY = -170.0, -320.0 // centre
	bankYaw      = 20.0           // degrees: the west end swings north, across the sight lines to the west ice
	bankH        = 84.0           // taller than a standing player (72)
)

// bankHull is one lump of the bank, in its own frame (x along the bank, y across it), rotated into place: a wide
// base tapering to a rounded crest.
func (g *gen) bankHull(x0, x1, base, crest, h float64) string {
	s, c := math.Sincos(bankYaw * math.Pi / 180)
	at := func(x, y, z float64) mapkit.V3 {
		return mapkit.V3{math.Round(bankX + x*c - y*s), math.Round(bankY + x*s + y*c), z}
	}
	taper := (x1 - x0) * 0.12
	return g.Hull([]mapkit.V3{
		at(x0, -base, -4), at(x1, -base, -4), at(x1, base, -4), at(x0, base, -4),
		at(x0+taper, -crest, h), at(x1-taper, -crest, h), at(x1-taper, crest, h), at(x0+taper, crest, h),
		at(x0+taper/2, -base*0.7, h*0.6), at(x1-taper/2, base*0.7, h*0.6),
	}, texSnow, "")
}

func (g *gen) rinkCover() {
	g.w = append(g.w,
		g.bankHull(-76, 30, 26, 9, bankH),   // the main heap
		g.bankHull(10, 76, 22, 8, bankH-14), // a lower shoulder at the east end, towards the gate
	)
}

func init() {
	register(feature{
		name: "rink cover", build: (*gen).rinkCover,
		views: []mapkit.View{
			view("rinkCover", -250, -560, 70, -170, -320, 40),
			view("rinkCoverBehind", -170, -440, 64, -192, 0, 30),
		},
	})
}
