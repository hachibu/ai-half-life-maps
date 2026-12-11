package main

import (
	"fmt"

	"halflifemaps/tools/mapkit"
)

// Zone "canal": the swimmable water and its bed, both quays with their stone railings and the landing steps that lead
// out of it, five bridges (x = -500 and 500 covered), two chains of gondolas that sail up and down and can be hopped across, lamp posts, and what players pick up here.
func init() {
	var routes []mapkit.Route
	routes = append(routes,
		mapkit.Route{Name: "canal: along the north quay", FloorZ: 0, Points: []mapkit.V2{{-1400, 262}, {1400, 262}}},
		mapkit.Route{Name: "canal: along the south quay", FloorZ: 0, Points: []mapkit.V2{{-1400, -272}, {1400, -272}}},
	)
	for _, bx := range bridgeXs {
		routes = append(routes, mapkit.Route{
			Name: "canal: across the bridge at x=" + mapkit.G(bx), FloorZ: 0,
			Points: []mapkit.V2{{bx, 280}, {bx, 200}, {bx, 100}, {bx, -100}, {bx, -200}, {bx, -280}},
		})
	}
	// into the water by a landing, across the canal on its bed (the walker sinks), and out up the opposite landing
	routes = append(routes, mapkit.Route{
		Name: "canal: swim across at x=-1250", FloorZ: 0,
		Points: []mapkit.V2{{-1250, 200}, {-1250, 100}, {-1250, -100}, {-1250, -200}},
	}, mapkit.Route{
		Name: "canal: swim across at x=1250", FloorZ: 0,
		Points: []mapkit.V2{{1250, -200}, {1250, -100}, {1250, 100}, {1250, 200}},
	}, mapkit.Route{
		Name: "canal: along the bed under the bridges", FloorZ: bedTop,
		Points: []mapkit.V2{{-1400, 0}, {1400, 0}},
	})
	mapkit.AddZone(mapkit.Zone{
		Bounds: &[6]float64{-halfX - 2*wallT, -quayEdge, -200, halfX + 2*wallT, quayEdge, lidZ},
		Routes: routes,
		Views: []mapkit.View{
			{Name: "canal", Eye: mapkit.V3{-1420, 240, 110}, Target: mapkit.V3{300, -20, 10}},
			{Name: "bridge", Eye: mapkit.V3{-380, 250, 110}, Target: mapkit.V3{-500, 0, 90}},
			{Name: "gondolas", Eye: mapkit.V3{-560, 90, 30}, Target: mapkit.V3{-760, -20, -14}},
			{Name: "quay", Eye: mapkit.V3{700, -240, 50}, Target: mapkit.V3{900, 240, 30}},
			{Name: "bridge_interior", Eye: mapkit.V3{-500, -104, 118}, Target: mapkit.V3{-500, 110, 114}},
			{Name: "bridge_lantern", Eye: mapkit.V3{464, -98, 100}, Target: mapkit.V3{512, 60, 128}},
			{Name: "skyline", Eye: mapkit.V3{-300, -200, 590}, Target: mapkit.V3{300, 900, 470}},
			{Name: "skyline_end", Eye: mapkit.V3{1100, -60, 110}, Target: mapkit.V3{1500, 0, 330}},
			{Name: "underwater", Eye: mapkit.V3{-900, 0, -85}, Target: mapkit.V3{-740, 40, -45}},
			{Name: "landing", Eye: mapkit.V3{-1250, -60, -8}, Target: mapkit.V3{-1250, 150, -26}},
		},
		Build: buildCanal,
	})
}

func buildCanal(ctx *mapkit.Ctx) {
	end := halfX + wallT
	// bed, water, quays and the lid's walls
	// The water is a world brush with a ! texture, so the compiler makes it real water (contents -3, in the clip
	// hulls too): players swim in it. It stops at the bed and the stairs' tops are carved out by the solid brushes.
	ctx.Brush(box(-end, -canalHalf, -200, end, canalHalf, bedTop, texBed))
	ctx.Brush(box(-halfX, -canalHalf, bedTop, halfX, canalHalf, waterTop, texWater))
	for _, s := range []float64{1, -1} {
		y0, y1 := canalHalf*s, quayEdge*s
		sides := mapkit.Sides{Top: mapkit.T(texPave)}
		if s > 0 {
			sides.S = mapkit.T(texStone)
		} else {
			sides.N = mapkit.T(texStone)
		}
		ctx.Brush(box(-end, y0, -200, end, y1, 0, texStone, sides))
	}
	for _, s := range []float64{1, -1} {
		ctx.Brush(box(s*halfX, -quayEdge, -200, s*(halfX+wallT), quayEdge, wallTop, texWall))
	}

	backdropEntity(ctx, endBackdrop(ctx, -quayEdge, quayEdge))
	quayRailings(ctx)
	landings(ctx)
	for _, bx := range bridgeXs {
		bridge(ctx, bx, bx == -500 || bx == 500)
	}
	// two chains of four gondolas, each on its own lane (so they never meet), sailing slowly up and down the canal
	for ci, cx := range []float64{-750, 250} {
		for i, cy := range []float64{120, 40, -40, -120} {
			dx := []float64{-30, 25, -20, 35}[i]
			sail(ctx, fmt.Sprintf("boat%d_%d", ci, i), cx+dx, cy, []float64{50, -40, 60, -50}[i], 20+4*float64(i))
		}
	}

	// lamp posts behind the railings
	for _, x := range []float64{-750, -250, 250, 750} {
		for _, s := range []float64{1, -1} {
			lampPost(ctx, x, s*186)
		}
	}

	// sun, lights under the covered bridges
	finish(ctx)

	ctx.Point("light_environment", 0, 0, 600, "_light", "255 238 205 260", "pitch", "-55", "angles", "0 215 0")
	for _, bx := range []float64{-500, 500} {
		ctx.Point("light", bx, 0, 140, "_light", "255 220 170 160")
	}

	// players and pick-ups on the water side of the map
	for _, p := range [][3]float64{{-1300, 230, 0}, {-250, 235, 0}, {900, 230, 0}, {1300, -230, 0}, {250, -235, 0}, {-900, -230, 0}} {
		ctx.Point("info_player_deathmatch", p[0], p[1], p[2]+37, "angles", "0 0 0")
	}
	// The bridges carry everyday weapons; the gauss and crossbow are at the far ends of the middle alleys (row.go),
	// the farthest walk from every spawn.
	ctx.Point("weapon_handgrenade", 500, 0, 74)
	ctx.Point("weapon_handgrenade", -500, 0, 74)
	ctx.Point("weapon_9mmAR", -1000, 0, 74)
	ctx.Point("ammo_9mmAR", 1000, 0, 74)
	ctx.Point("weapon_shotgun", 0, 0, 74)
	ctx.Point("ammo_buckshot", 0, 30, 74)
	ctx.Point("item_healthkit", -750+25, 40, -4)
	ctx.Point("item_healthkit", 250+25, 40, -4)
	ctx.Point("item_battery", -750-20, -40, -4)
	ctx.Point("item_battery", 250-20, -40, -4)
	ctx.Point("weapon_handgrenade", -1400, 200, 10)
	ctx.Point("weapon_handgrenade", 1400, -200, 10)
}

// quayRailings is the stone railing along both quays: 44 units high (a player crouches behind it), with a
// taller post every 240 units, broken where the bridges and landing steps are.
func quayRailings(ctx *mapkit.Ctx) {
	gaps := append(append([]float64(nil), bridgeXs...), landingXs...)
	for _, s := range []float64{1, -1} {
		y0, y1 := canalHalf, canalHalf+12
		if s < 0 {
			y0, y1 = -canalHalf-12, -canalHalf
		}
		for _, sp := range without(-halfX, halfX, gaps, 64) {
			ctx.Brush(box(sp.lo, y0, 0, sp.hi, y1, 44, texStone))
			ctx.Brush(box(sp.lo, y0-4, 44, sp.hi, y1+4, 52, texStone))
			n := max(1, int((sp.hi-sp.lo)/240+0.5))
			for i := 0; i <= n; i++ {
				px := sp.lo + 12 + (sp.hi-sp.lo-24)*float64(i)/float64(n)
				ctx.Brush(box(px-12, y0-4, 0, px+12, y1+4, 60, texStone))
				ctx.Brush(box(px-15, y0-7, 60, px+15, y1+7, 68, texStone))
			}
		}
	}
}

// landings are four steps down from the quay into the water; the lowest tread is 8 under the surface, so a swimmer
// climbs out here (a swimmer can't climb straight onto the quay, which is 24 above the water).
func landings(ctx *mapkit.Ctx) {
	for _, x := range landingXs {
		for _, s := range []float64{1, -1} {
			for i := range 4 {
				a, b := canalHalf-12*float64(i+1), canalHalf-12*float64(i)
				top := -8 - 8*float64(i)
				if s > 0 {
					ctx.Brush(box(x-48, a, bedTop, x+48, b, top, texStone))
				} else {
					ctx.Brush(box(x-48, -b, bedTop, x+48, -a, top, texStone))
				}
			}
		}
	}
}

// bridge is a stone bridge at x = bx: a deck 64 units up over the water (72 units of headroom under it), with
// stairs of 8-unit risers down to both quays. A covered bridge has walls with windows and a tiled roof; an open
// one has low parapets.
func bridge(ctx *mapkit.Ctx, bx float64, covered bool) {
	x0, x1 := bx-bridgeHalf, bx+bridgeHalf
	ctx.Brush(box(x0, -112, deckTop-40, x1, 112, deckTop, texStone, mapkit.Sides{Top: mapkit.T(texPave)}))
	for _, s := range []float64{1, -1} {
		for i := range 8 {
			a, b := 112+20*float64(i), 112+20*float64(i+1)
			base := bedTop
			if a >= canalHalf {
				base = 0
			}
			top := deckTop - 8 - 8*float64(i)
			if top <= base { // the last tread is the quay itself
				continue
			}
			if s > 0 {
				ctx.Brush(box(x0, a, base, x1, b, top, texStone, mapkit.Sides{Top: mapkit.T(texPave)}))
			} else {
				ctx.Brush(box(x0, -b, base, x1, -a, top, texStone, mapkit.Sides{Top: mapkit.T(texPave)}))
			}
		}
	}
	if !covered {
		for _, wx := range []float64{x0, x1 - 12} {
			ctx.Brush(box(wx, -112, deckTop, wx+12, 112, deckTop+44, texStone))
			ctx.Brush(box(wx-3, -112, deckTop+44, wx+15, 112, deckTop+50, texStone))
		}
		return
	}
	holes := []opening{{-88, -40, deckTop + 32, deckTop + 96}, {-24, 24, deckTop + 32, deckTop + 96}, {40, 88, deckTop + 32, deckTop + 96}}
	for _, wx := range []float64{x0, x1 - 12} {
		wallPieces(-112, 112, deckTop, deckTop+112, holes, func(lo, hi, z0, z1 float64) {
			ctx.Brush(box(wx, lo, z0, wx+12, hi, z1, texWood))
		})
		for _, h := range holes {
			ctx.BrushEntity("func_breakable", []string{box(wx+4, h.lo, h.z0, wx+8, h.hi, h.z1, texGlass)},
				"material", "0", "health", "5", "rendermode", "2", "renderamt", "150")
		}
	}
	ctx.Brush(box(x0-8, -120, deckTop+112, x1+8, 120, deckTop+128, texRoof, mapkit.Sides{Bottom: mapkit.T(texWood)}))
	coveredInside(ctx, bx)
}

// coveredInside dresses the inside of a covered bridge: wooden beams across the roof every 48 units and two lanterns
// hanging on chains with a warm light each. All of it is decoration (no collision) 100 units or more over the deck,
// above a player's head.
func coveredInside(ctx *mapkit.Ctx, bx float64) {
	x0, x1 := bx-bridgeHalf+12, bx+bridgeHalf-12 // between the walls
	var deco []string
	for i := range 5 {
		y := -96 + 48*float64(i)
		deco = append(deco, box(x0, y-6, deckTop+100, x1, y+6, deckTop+112, texWood))
	}
	for _, ly := range []float64{-48, 48} {
		deco = append(deco,
			box(bx-1.5, ly-1.5, deckTop+96, bx+1.5, ly+1.5, deckTop+100, texIron), // the chain, from the beam
			box(bx-7, ly-7, deckTop+78, bx+7, ly+7, deckTop+96, texLamp),
			box(bx-9, ly-9, deckTop+96, bx+9, ly+9, deckTop+99, texIron))
		ctx.Point("light", bx, ly, deckTop+84, "_light", "255 205 140 150")
	}
	deco = append(deco, bridgeRoof(bx))
	ctx.BrushEntity("func_illusionary", deco, "zhlt_noclip", "1")
}

// sail is a gondola at (cx, cy) that glides back and forth along the canal, run units either way from where it
// starts (negative: it goes the other way first), at speed units a second. Its deck is a stepping stone, and
// riders are carried. A func_train puts the centre of its bounding box on each path corner (whatever its
// brushes' own position), so the corners are at the gondola's centre: where it is built, and run units along.
func sail(ctx *mapkit.Ctx, name string, cx, cy, run, speed float64) {
	brushes := gondola(cx, cy)
	lo, hi := mapkit.BrushBBox(brushes[0])
	for _, b := range brushes[1:] {
		l, h := mapkit.BrushBBox(b)
		for k := range 3 {
			lo[k], hi[k] = min(lo[k], l[k]), max(hi[k], h[k])
		}
	}
	c := [3]float64{(lo[0] + hi[0]) / 2, (lo[1] + hi[1]) / 2, (lo[2] + hi[2]) / 2}
	there, back := ctx.Name(name+"_a"), ctx.Name(name+"_b")
	ctx.BrushEntity("func_train", brushes, "target", there, "speed", mapkit.G(speed), "dmg", "0")
	ctx.Point("path_corner", c[0]+run, c[1], c[2], "targetname", there, "target", back)
	ctx.Point("path_corner", c[0], c[1], c[2], "targetname", back, "target", there)
}

// gondola is the brushes of one gondola centred at (cx, cy), 224 long along x: a black hull whose deck is 14
// units under the quay, a prow and stern that curve up, and a velvet seat.
func gondola(cx, cy float64) []string {
	p := func(x, y, z float64) mapkit.V3 { return mapkit.V3{cx + x, cy + y, z} }
	var hull []mapkit.V3
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			hull = append(hull, p(sx*80, sy*12, -44), p(sx*96, sy*20, -14), p(sx*100, sy*3, -14))
		}
	}
	out := []string{mk.Hull(hull, texHull, texHull)}
	for _, sx := range []float64{-1, 1} {
		var pts []mapkit.V3
		for _, sy := range []float64{-1, 1} {
			pts = append(pts, p(sx*92, sy*3, -14), p(sx*92, sy*3, -6), p(sx*118, sy*2, 30), p(sx*118, sy*2, 22))
		}
		out = append(out, mk.Hull(pts, texHull, texHull))
	}
	return append(out,
		box(cx-24, cy-12, -14, cx+24, cy+12, -4, texVelvet),
		box(cx-24, cy-12, -4, cx-18, cy+12, 14, texVelvet),
		box(cx+116, cy-4, 30, cx+119, cy+4, 54, texIron), // the ferro: a steel comb on the prow
		box(cx-92, cy+16, -14, cx-84, cy+24, 8, texWood)) // the forcola, the oarlock the gondolier rows from
}

// lampPost is an iron post with a glowing lantern.
func lampPost(ctx *mapkit.Ctx, x, y float64) {
	ctx.Brush(box(x-6, y-6, 0, x+6, y+6, 112, texIron))
	ctx.Brush(box(x-10, y-10, 112, x+10, y+10, 134, texLamp))
	ctx.Brush(box(x-12, y-12, 134, x+12, y+12, 140, texIron))
}
