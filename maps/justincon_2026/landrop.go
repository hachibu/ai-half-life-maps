package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

// A one-way drop from the dry west approach to the rink into the LAN hall: a signed hole in the ground just north
// of the flak gun's sandbags, over the top of the hall's west stairs. A playtest found four-player games all but
// skipped the hall (5 kills in 90 minutes) because the way in is long; the stage-to-roof teleporter already sends
// players back out.
//
// The hole is over steps 3 to 7 (y 56 to 104), so a player's 32-unit box always lands on a step at most 200 units
// below the street: under Half-Life's safe fall (580 units/s, about 210 units), so the drop costs no health. From
// there the stairs run down into the hall, and up to the BattleAxe tunnel's door. Low rails on the north and south
// keep players from stepping in sideways; the side facing the rink is open.

const (
	ldX0, ldX1 = ix0 + 4, ix0 + 60 // inside the stairs' width (ix0 .. ix0+64)
	ldY0, ldY1 = 56.0, 104.0
	ldRail     = 28.0 // rail height: a step over it is impossible (18), a jump is fine
	texLanDrop = "SIGN_LANDROP"
)

func (g *gen) lanDrop() {
	g.w = append(g.w,
		g.box(ldX0-4, ldY0-6, 0, ldX1, ldY0, ldRail, texMetal), // south rail, beside the sandbags
		g.box(ldX0-4, ldY1, 0, ldX1, ldY1+6, ldRail, texMetal), // north rail
		g.box(ldX0-10, ldY0-6, 0, ldX0-4, ldY1+6, 80, texMetal, mapkit.Sides{E: g.FitBox(texLanDrop, "e", ldX0-10, ldY0-6, ldX0-4, ldY1+6, 0, 80)}),
	)
}

// lanDropHole is the shaft through the ground slab into the hall.
func lanDropHole() hole { return hole{ldX0, ldY0, ldX1, ldY1, hc, 0, texTunnelwall, ""} }

// lanDropSign is the sign on the west side: the hall's name, an arrow down, and a warning.
func lanDropSign() *paint.Canvas {
	im := paint.NewCanvas(96, 128, col{20, 16, 44}) // fitted to the whole 60 x 80 panel
	im.RectOutline(2, 2, 93, 125, col{255, 60, 190}, 3)
	im.Text(48, 18, "LAN", col{60, 230, 255}, tx.Bold(18), "mm")
	im.Text(48, 38, "HALL", col{60, 230, 255}, tx.Bold(18), "mm")
	im.Polygon([]float64{36, 52, 60, 52, 60, 76, 74, 76, 48, 102, 22, 76, 36, 76}, col{255, 215, 80})
	im.Text(48, 112, "ONE-WAY", col{255, 255, 255}, tx.Bold(10), "mm")
	im.Text(48, 122, "DROP", col{255, 255, 255}, tx.Bold(9), "mm")
	return im
}

// lanDropRoutes: in at the hole, down the stairs into the hall.
func lanDropRoutes() []mapkit.Route {
	return []mapkit.Route{
		{Name: "west rink approach -> LAN-hall drop -> stairs -> hall floor", Points: []mapkit.V2{
			{-640, 80}, {-792, 80}, {-792, 340}, {-600, 300},
		}},
	}
}

func init() {
	register(feature{
		name: "LAN-hall drop", build: (*gen).lanDrop,
		textures: func(add func(string, tx.Draw)) { add(texLanDrop, lanDropSign) },
		views: []mapkit.View{
			view("lanDrop", -620, 40, 80, -792, 80, 10),
			view("lanDropFromHall", -700, 220, -380, -792, 80, -150),
		},
	})
}
