package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

const (
	armoryOpenDelay = 2.5
	texBoardArmory  = "BRK_ARMORY"
)

// Ordered from the left of the north-facing scoreboard as seen from the hall.
var boardBreakers = [...]struct{ key, label, texture string }{
	{"garage", "GARAGE", "BRK_GARAGE"},
	{"arcade", "ARCADE", "BRK_ARCADE"},
	{"street", "WEST STREET", "BRK_STREET"},
}

func breakerTile(label string, online bool) tx.Draw {
	return func() *paint.Canvas {
		bg, fg := col{16, 25, 40}, col{205, 222, 235}
		im := paint.NewCanvas(160, 48, bg)
		im.RectOutline(1, 1, 158, 46, col{76, 103, 120}, 2)
		im.RectOutline(8, 14, 28, 34, col{126, 152, 166}, 2)
		if online {
			im.Rect(8, 14, 28, 34, col{96, 246, 166})
			im.Line([]float64{11, 23, 16, 28, 25, 18}, col{11, 55, 39}, 3)
		}
		im.Text(93, 24, label, fg, tx.Bold(17), "mm")
		return im
	}
}

func armoryStrip(open bool) tx.Draw {
	return func() *paint.Canvas {
		message := "SERVER ARMORY   /   LOCKED"
		bg, fg := col{24, 34, 52}, col{195, 216, 233}
		if open {
			message = "ARMORY OPEN   -   20 SECONDS"
			bg, fg = col{18, 76, 61}, col{201, 255, 220}
		}
		im := paint.NewCanvas(384, 32, bg)
		im.Text(192, 16, message, fg, tx.Bold(20), "mm")
		return im
	}
}

func breakerBoardTextures(add func(string, tx.Draw)) {
	// GoldSrc needs two frames in each normal and alternate sequence. Both
	// carry identical artwork so each status stays steady between events.
	frames := func(name string, off, on tx.Draw) {
		add("+0"+name, off)
		add("+1"+name, off)
		add("+A"+name, on)
		add("+B"+name, on)
	}
	for _, b := range boardBreakers {
		frames(b.texture, breakerTile(b.label, false), breakerTile(b.label, true))
	}
	frames(texBoardArmory, armoryStrip(false), armoryStrip(true))
}

func (g *gen) breakerBoard(switches []string) {
	panel := func(name, texture string, x0, z0, x1, z1 float64) {
		brush := g.sign("+0"+texture, x0, iy0+2, z0, x1, iy0+6, z1, "n")
		g.bent("func_wall", []string{brush}, "targetname", name)
	}
	for i, breaker := range boardBreakers {
		credit := breaker.key + "_credit"
		posted := breaker.key + "_posted"
		badge := "board_" + breaker.key
		x0 := 56 - 112*float64(i)
		panel(badge, breaker.texture, x0, -384, x0+112, -352)
		g.bent("func_button", []string{switches[i]}, "target", credit, "wait", 1, "spawnflags", 1, "sounds", 21)
		// This counter fires only on the first press per cycle. Each breaker has
		// its own dispatcher so simultaneous credits reach both the board and tally.
		g.point("game_counter", -1152, 0, -120, "targetname", credit, "target", posted, "health", 1)
		g.point("multi_manager", -1152, 0, -120, "targetname", posted, badge, 0, "breaker_credit", 0)
		g.point("game_counter_set", -1152, 0, -120, "targetname", "breaker_reset", "target", credit, "frags", 0)
		g.point("trigger_relay", -1152, 0, -120, "targetname", "breaker_reset", "target", badge, "triggerstate", 0)
	}
	panel("board_armory", texBoardArmory, -168, -412, 168, -384)
}

func init() {
	register(feature{
		name: "armory breaker match board", textures: breakerBoardTextures,
		views: []mapkit.View{view("breakerBoard", 12, -110, -335, 0, iy0+6, -339)},
	})
}
