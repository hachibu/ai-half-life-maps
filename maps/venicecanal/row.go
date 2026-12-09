package main

import (
	"fmt"

	"halflifemaps/tools/mapkit"
)

// building is one palazzo of a row: where it stands along the canal, how tall, which facade, and (if it can be
// entered) what is on its gallery.
type building struct {
	x0, x1, h float64
	facade    string
	enter     bool
	weapon    string // gallery pick-ups of an enterable building
	ammo      string
}

// rowOf is the buildings of the north (s = 1) or south (s = -1) bank: between the alleys that lead away from the
// bridges (each 2 * bridgeHalf wide).
func rowOf(s float64) []building {
	n := [...]building{
		{h: 384, facade: texOchre},
		{h: 512, facade: texRose, enter: true, weapon: "weapon_9mmAR", ammo: "ammo_9mmAR"},
		{h: 384, facade: texCream},
		{h: 256, facade: texRust},
		{h: 512, facade: texOchre, enter: true, weapon: "weapon_357", ammo: "ammo_357"},
		{h: 384, facade: texRose},
	}
	south := [...]building{
		{h: 512, facade: texCream},
		{h: 384, facade: texRust},
		{h: 384, facade: texOchre, enter: true, weapon: "weapon_shotgun", ammo: "ammo_buckshot"},
		{h: 512, facade: texRose},
		{h: 256, facade: texCream, enter: true, weapon: "weapon_9mmAR", ammo: "ammo_9mmAR"},
		{h: 384, facade: texRust},
	}
	src := n
	if s < 0 {
		src = south
	}
	edges := []float64{-halfX}
	for _, bx := range bridgeXs {
		edges = append(edges, bx-bridgeHalf, bx+bridgeHalf)
	}
	edges = append(edges, halfX)
	out := make([]building, 0, len(src))
	for i, b := range src {
		b.x0, b.x1 = edges[2*i], edges[2*i+1]
		out = append(out, b)
	}
	return out
}

// rowRoutes are the walks of one row: into every alley, and into every enterable building up to its gallery.
func rowRoutes(s float64, name string) []mapkit.Route {
	var rs []mapkit.Route
	for _, bx := range bridgeXs {
		rs = append(rs, mapkit.Route{
			Name: fmt.Sprintf("%s: down the alley at x=%v", name, bx), FloorZ: 0,
			Points: []mapkit.V2{{bx, s * 280}, {bx, s * 400}, {bx, s * 860}},
		})
	}
	for _, b := range rowOf(s) {
		if !b.enter {
			continue
		}
		dx := doorX(s, b)
		sx := b.x0 + 44
		rs = append(rs, mapkit.Route{
			Name: fmt.Sprintf("%s: into the palazzo at x=%v and up to its gallery", name, b.x0), FloorZ: 0,
			Points: []mapkit.V2{{dx, s * 280}, {dx, s * 338}, {sx, s * 338}, {sx, s * 500}, {sx, s * 540}, {dx, s * 580}},
		})
	}
	return rs
}

// doorX is the middle of an enterable building's door (the second storey-tile along the facade).
func doorX(s float64, b building) float64 {
	if s > 0 {
		return b.x0 + 128 + 64
	}
	return b.x1 - 128 - 64
}

// buildRow builds one bank: paving, outer walls, the buildings and what is lying about in the alleys.
func buildRow(ctx *mapkit.Ctx, s float64) {
	end := halfX + wallT
	yq, yb := s*quayEdge, s*halfY
	ctx.Brush(box(-end, yq, -200, end, s*(halfY+wallT), 0, texPave))
	ctx.Brush(box(-end, yb, 0, end, s*(halfY+wallT), lidZ, texWall))
	for _, x := range []float64{-1, 1} {
		ctx.Brush(box(x*halfX, yq, 0, x*end, s*(halfY+wallT), lidZ, texWall))
	}
	for _, b := range rowOf(s) {
		if b.enter {
			palazzo(ctx, s, b)
		} else {
			ctx.Brush(box(b.x0, yq, 0, b.x1, yb, b.h, texWall, faceSides(s, b)))
		}
	}
	// tall inverted-cone chimneys, the Venetian skyline's signature
	for _, b := range rowOf(s) {
		for _, x := range []float64{b.x0 + 70, b.x1 - 70} {
			y := s * 600
			ctx.Brush(mk.Hull([]mapkit.V3{
				{x - 12, y - 12, b.h},
				{x + 12, y - 12, b.h},
				{x - 12, y + 12, b.h},
				{x + 12, y + 12, b.h},
				{x - 22, y - 22, b.h + 60},
				{x + 22, y - 22, b.h + 60},
				{x - 22, y + 22, b.h + 60},
				{x + 22, y + 22, b.h + 60},
			}, texRoof, texRoof))
		}
	}
	finish(ctx)

	// alleys: a few pick-ups and a place to start
	for _, bx := range []float64{-500, 500} {
		ctx.Point("item_healthkit", bx, s*820, 8)
	}
	ctx.Point("item_battery", s*-1000, s*820, 8)
	ctx.Point("weapon_rpg", s*1000, s*860, 8)
	ctx.Point("ammo_rpgclip", s*1000, s*820, 8)
	ctx.Point("weapon_9mmAR", s*-500, s*860, 8)
	ctx.Point("weapon_handgrenade", 0, s*860, 8)
	for _, p := range [][2]float64{{-1000, 600}, {500, 600}} {
		ctx.Point("info_player_deathmatch", p[0]*s, s*p[1], 37, "angles", "0 0 0")
	}
}

// faceSides textures a building: facade towards the canal (its pattern starts at the building's own edge so
// windows never run out), roof on top.
func faceSides(s float64, b building) mapkit.Sides {
	if s > 0 {
		return mapkit.Sides{Top: mapkit.T(texRoof), S: mapkit.T(b.facade).WithOU(-b.x0)}
	}
	return mapkit.Sides{Top: mapkit.T(texRoof), N: mapkit.T(b.facade).WithOU(b.x1)}
}

// palazzo is a building you can walk into: a facade with an open door and open windows on the ground floor, a
// hall behind it with a gallery (stairs along the left wall, a railing to crouch behind) and a solid block
// behind that.
func palazzo(ctx *mapkit.Ctx, s float64, b building) {
	d := func(depth float64) float64 { return s * (quayEdge + depth) } // y at this depth behind the facade
	const roomEnd, ceilZ = 320.0, 192.0
	// facade, pieces around the openings
	var holes []opening
	tiles := int((b.x1 - b.x0) / 128)
	for k := range tiles {
		lo, hi := 42.0, 86.0
		z1 := 104.0
		if k == 1 {
			lo, hi = 28, 100
		}
		var h opening
		if s > 0 {
			h = opening{b.x0 + 128*float64(k) + lo, b.x0 + 128*float64(k) + hi, 32, 104}
		} else {
			h = opening{b.x1 - 128*float64(k) - hi, b.x1 - 128*float64(k) - lo, 32, 104}
		}
		if k == 1 {
			h.z0, h.z1 = 0, z1
		}
		holes = append(holes, h)
	}
	if s < 0 {
		for i, j := 0, len(holes)-1; i < j; i, j = i+1, j-1 {
			holes[i], holes[j] = holes[j], holes[i]
		}
	}
	sides := faceSides(s, b)
	wallPieces(b.x0, b.x1, 0, b.h, holes, func(lo, hi, z0, z1 float64) {
		ctx.Brush(box(lo, d(0), z0, hi, d(16), z1, texWall, sides))
	})
	// side walls, ceiling block, solid back
	for _, wx := range []float64{b.x0, b.x1 - 16} {
		ctx.Brush(box(wx, d(16), 0, wx+16, d(roomEnd), ceilZ, texWall))
	}
	ctx.Brush(box(b.x0, d(16), ceilZ, b.x1, d(roomEnd), b.h, texWall, mapkit.Sides{Top: mapkit.T(texRoof), Bottom: mapkit.T(texCeil)}))
	ctx.Brush(box(b.x0, d(roomEnd), 0, b.x1, s*halfY, b.h, texWall, mapkit.Sides{Top: mapkit.T(texRoof)}))
	// gallery: stairs along the left wall (12 steps of 12 deep, 8 high), a floor with a railing
	for _, st := range steps(axisOf(s), d(56), 12, b.x0+16, b.x0+72, 0, 0, 8, 12, texWood) {
		ctx.Brush(st)
	}
	ctx.Brush(box(b.x0+16, d(200), 80, b.x1-16, d(roomEnd), 96, texWood))
	ctx.Brush(box(b.x0+72, d(200), 96, b.x1-16, d(212), 140, texStone))
	cx := (b.x0 + b.x1) / 2
	ctx.Point("light", cx, d(100), 150, "_light", "255 225 180 220")
	ctx.Point("light", cx, d(250), 168, "_light", "255 225 180 220")
	ctx.Point("light", cx, d(260), 40, "_light", "255 225 180 140") // under the gallery
	ctx.Point(b.weapon, cx, d(250), 108)
	ctx.Point(b.ammo, cx+40, d(250), 108)
	ctx.Point("info_player_deathmatch", cx, d(120), 37, "angles", "0 90 0")
}

func axisOf(s float64) string {
	if s > 0 {
		return "+y"
	}
	return "-y"
}
