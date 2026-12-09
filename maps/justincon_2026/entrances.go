package main

import (
	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

const texLANTonight = "LAN_TONIGHT"

// lanInvite is a handbill on the blue house's porch post.
func lanInvite() *paint.Canvas {
	im := paint.NewCanvas(128, 64, col{242, 226, 180})
	ink := col{30, 38, 64}
	im.RectOutline(2, 2, 125, 61, ink, 2)
	im.Text(64, 20, "JustinCon", ink, tx.Bold(21), "mm")
	im.Text(64, 44, "LAN Tonight", col{132, 42, 64}, tx.Bold(17), "mm")
	return im
}

func (g *gen) entranceSigns() {
	for _, h := range layout.Houses {
		k := houseKit{g, h}
		switch {
		case h.Name == "N0":
			// Hang in the flat front window, just outside its crossbars.
			k.s(texArcNeon, 108, -222, 70, 196, -219, 92, "s", &g.decor, texMetal)
		case h.Name == "E":
			k.s(texBandPoster, 48, -275, 52, 80, -272, 100, "s", &g.decor, texTrim)
			k.light(64, -302, 105, [3]int{255, 216, 168}, 105)
		case h.Blue:
			k.s(texLANTonight, -88, -275, 64, -40, -272, 88, "s", &g.decor, texTrim)
		}
	}
}

func init() {
	register(feature{
		name: "basement entrance signs",
		textures: func(add func(string, tx.Draw)) {
			add(texLANTonight, lanInvite)
		},
		build: (*gen).entranceSigns,
		views: []mapkit.View{
			view("arcadeWindow", -1042, 676, 70, -1000, 834, 81),
			view("bandFlyer", 1088, -104, 64, 1229, -64, 76),
			view("lanInvite", 294, 653, 64, 320, 781, 76),
		},
	})
}
