package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

// The west gate and the shaft share a straight, 96-unit lane north of the pine
// and flak gun. The existing dry friction volume reaches across the gate.
const (
	ldX0, ldX1 = ix0 + 4, ix0 + 60 // inside the stairs' width (ix0 .. ix0+64)
	ldY0, ldY1 = 80.0, 176.0
	ldCentre   = (ldY0 + ldY1) / 2
	ldRail     = 28.0 // too high to step over, low enough to jump
	texLanDrop = "SIGN_LANDROP"
	texLanGate = "RINK_LANDROP"
	texLanTurn = "LAN_STAIR_TURN"
)

func (g *gen) lanDrop() {
	// Stop a runner just inside the hole. A lip between the backstop and
	// the shaft would let a fast player catch the far edge instead of falling.
	const stop = ldX0 + 4
	g.w = append(g.w,
		g.box(stop, ldY0-6, 0, ldX1, ldY0, ldRail, texMetal),
		g.box(stop, ldY1, 0, ldX1, ldY1+6, ldRail, texMetal),
		g.Sign(texLanDrop, stop-8, ldY0-6, 0, stop, ldY1+6, 108, "e", texMetal),
	)
	// Mounted on the ice side of the boards, pointing north to the gap.
	g.decor = append(g.decor, g.Sign(texLanGate, -384, ldY0-116, 2, -382, ldY0-4, 27, "e", texMetal))
	// Runners land facing west, almost against the wall. Repeat the arrows
	// across the whole lane at eye level. The stairs descend north (+Y).
	g.decor = append(g.decor, g.sign(texLanTurn, ix0, ldY0, bf+52, ix0+1, ldY1, bf+76, "e"))
}

// lanDropHole is the shaft through the ground slab into the hall.
func lanDropHole() hole { return hole{ldX0, ldY0, ldX1, ldY1, hc, 0, texTunnelwall, ""} }

func lanDropSign() *paint.Canvas {
	im := paint.NewCanvas(128, 128, col{20, 16, 44})
	im.RectOutline(2, 2, 125, 125, col{255, 60, 190}, 4)
	im.Text(64, 23, "LAN HALL", col{60, 230, 255}, tx.Bold(20), "mm")
	im.Polygon([]float64{52, 42, 76, 42, 76, 65, 98, 65, 64, 96, 30, 65, 52, 65}, col{255, 215, 80})
	im.Text(64, 110, "ONE-WAY DROP", col{255, 255, 255}, tx.Bold(12), "mm")
	return im
}

func lanGateSign() *paint.Canvas {
	im := paint.NewCanvas(144, 32, col{20, 16, 44})
	cyan := col{60, 230, 255}
	im.RectOutline(1, 1, 142, 30, cyan, 2)
	im.Text(53, 16, "LAN DROP", cyan, tx.Bold(16), "mm")
	im.Polygon([]float64{103, 13, 121, 13, 121, 6, 135, 16, 121, 26, 121, 19, 103, 19}, col{255, 215, 80})
	return im
}

func lanTurnSign() *paint.Canvas {
	im := paint.NewCanvas(192, 48, col{20, 16, 44})
	im.RectOutline(1, 1, 190, 46, col{60, 230, 255}, 2)
	for x := 9.0; x < 180; x += 30 {
		im.Polygon([]float64{x, 9, x + 11, 9, x + 24, 24, x + 11, 39, x, 39, x + 13, 24}, col{255, 215, 80})
	}
	return im
}

func lanDropRoutes() []mapkit.Route {
	// Check both edges as well as the centre. A standing player needs 16
	// units on either side. The two outer runs leave just two extra units.
	cross := func(name string, y float64) mapkit.Route {
		return mapkit.Route{Name: name, FloorZ: 2, Points: []mapkit.V2{
			{-160, y}, {-792, y}, {-792, 348}, {-700, 348}, {-700, 20},
		}}
	}
	return []mapkit.Route{
		cross("ice -> west gate -> LAN drop -> BattleAxe aisle", ldCentre),
		cross("west gate south edge -> LAN drop -> BattleAxe aisle", ldY0+18),
		cross("west gate north edge -> LAN drop -> BattleAxe aisle", ldY1-18),
	}
}

func init() {
	register(feature{
		name: "LAN-hall drop", build: (*gen).lanDrop,
		textures: func(add func(string, tx.Draw)) {
			add(texLanDrop, lanDropSign)
			add(texLanGate, lanGateSign)
			add(texLanTurn, lanTurnSign)
		},
		views: []mapkit.View{
			view("westRinkGate", -138, 78, 66, -500, 94, 26),
			view("lanDrop", -620, 54, 80, -792, ldCentre, 25),
			view("lanDropLanding", ix0+17, ldCentre, bf+64, ix0, ldCentre, bf+64),
			view("lanDropTurn", ix0+102, ldCentre-38, bf+84, ix0, ldCentre+24, bf+42),
			view("lanDropFromHall", -700, 220, -380, -792, ldCentre, -150),
			view("stageUranium", 90, -174, hf+100, 96, -330, hf+42),
		},
	})
}
