package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

// A patch of the rink's ice is thin: shoot it or crowbar it and it breaks into a pool of freezing water you can swim
// in. The LAN hall is right under the park (its ceiling is 48 units below the ice), so the pool's tank hangs into the
// hall as a boxed-in bulkhead under the ceiling.

const (
	texRinkWater = "!RINKWATER"
	texThinIce   = "RINK_THIN"  // cracked: the hint that this patch breaks
	rhX0, rhX1   = 176.0, 304.0 // the thin patch, in the east half of the rink
	rhY0, rhY1   = -64.0, 64.0
	rhBed        = -120.0 // the pool's floor: deeper than a player is tall
	rhWall       = 8.0    // the tank's walls and floor, seen from the hall
)

// rinkHole is the pit under the patch, its water, the breakable ice and the tank under the hall ceiling.
func (g *gen) rinkHole() {
	g.w = append(g.w,
		g.box(rhX0-rhWall, rhY0-rhWall, rhBed-rhWall, rhX1+rhWall, rhY1+rhWall, rhBed, texTunnelwall, mapkit.Sides{Bottom: mapkit.T(texHallceil)}),
		g.box(rhX0-rhWall, rhY0-rhWall, rhBed, rhX0, rhY1+rhWall, hc, texTunnelwall, mapkit.Sides{W: mapkit.T(texHallwall)}),
		g.box(rhX1, rhY0-rhWall, rhBed, rhX1+rhWall, rhY1+rhWall, hc, texTunnelwall, mapkit.Sides{E: mapkit.T(texHallwall)}),
		g.box(rhX0, rhY0-rhWall, rhBed, rhX1, rhY0, hc, texTunnelwall, mapkit.Sides{S: mapkit.T(texHallwall)}),
		g.box(rhX0, rhY1, rhBed, rhX1, rhY1+rhWall, hc, texTunnelwall, mapkit.Sides{N: mapkit.T(texHallwall)}),
	)
	// The water is a world brush with a ! texture (lesson 2026-12-09-water-is-a-world-brush): swimmable, and the route
	// walker sees it. Its surface is 2 units below the ice round it, so a swimmer can climb out anywhere. It goes in
	// g.water, not g.w: SplitDetail would make a box this small func_detail, and the compiler rejects detail water.
	g.water = append(g.water, g.box(rhX0, rhY0, rhBed, rhX1, rhY1, 0, texRinkWater))
	g.bent("func_breakable", []string{g.box(rhX0, rhY0, 0, rhX1, rhY1, 2, texIce,
		mapkit.Sides{Top: g.Fit(texThinIce, rhX0, rhX1, rhY0, rhY1)})}, "material", 0, "health", 30)
}

// thinIce is the rink's ice with dark water showing through and cracks running out from the middle, so players can
// see which patch will give.
func thinIce() *paint.Canvas {
	im := ice()
	r := tx.Seeded("thin ice")
	for range 9 {
		x, y := 64.0, 64.0
		pts := []float64{x, y}
		a := r.Float64() * 2 * math.Pi
		for range 6 {
			a += (r.Float64() - 0.5) * 0.9
			x, y = x+9*math.Cos(a), y+9*math.Sin(a)
			pts = append(pts, x, y)
		}
		im.Line(pts, col{60, 90, 110}, 2)
		im.Line(pts, col{245, 250, 255}, 1)
	}
	im.Ellipse(50, 50, 78, 78, col{70, 110, 130}) // the thinnest spot, darker where the water shows
	im.Ellipse(56, 56, 72, 72, col{45, 85, 105})
	return im
}

// rinkWater is dark, cold water under ice: deep blue-green with pale streaks.
func rinkWater() *paint.Canvas {
	im := paint.Colorize(tx.Noise(64, 64, 3).Mul(0.5).Plus(0.5), col{10, 40, 60}, col{40, 90, 110}).Canvas()
	for i := range 12 {
		y := float64(i*5 + 2)
		im.Line([]float64{0, y, 64, y + 3*math.Sin(float64(i))}, col{80, 140, 160}, 1)
	}
	return im
}

// rinkHoleRoutes: the walker ignores breakables, so it walks into the pool as if the ice were broken, swims across
// and climbs out on the far side.
func rinkHoleRoutes() []mapkit.Route {
	return []mapkit.Route{
		{Name: "ice -> through the broken thin ice -> swim -> climb out east", FloorZ: 2, Points: []mapkit.V2{
			{100, 0}, {240, 0}, {340, 0},
		}},
		{Name: "pool -> climb out north", FloorZ: rhBed, Points: []mapkit.V2{{240, 0}, {240, 120}}},
	}
}

func init() {
	register(feature{
		name: "thin ice", build: (*gen).rinkHole,
		textures: func(add func(string, tx.Draw)) { add(texRinkWater, rinkWater); add(texThinIce, thinIce) },
		views: []mapkit.View{
			view("thinIce", 120, -150, 70, 240, 0, 0),
			view("thinIceFromHall", 120, -150, -300, 240, 0, -90),
		},
	})
}
