package main

import (
	"fmt"
	"slices"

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
	room      room // how its hall is furnished
}

// rowOf is the buildings of the north (s = 1) or south (s = -1) bank: between the alleys that lead away from the
// bridges (each 2 * bridgeHalf wide).
func rowOf(s float64) []building {
	n := [...]building{
		{h: 384, facade: texOchre},
		{h: 512, facade: texRose, enter: true, weapon: "weapon_9mmAR", ammo: "ammo_9mmAR", room: roomDining},
		{h: 384, facade: texCream},
		{h: 256, facade: texRust},
		{h: 512, facade: texOchre, enter: true, weapon: "weapon_357", ammo: "ammo_357", room: roomLibrary},
		{h: 384, facade: texRose},
	}
	south := [...]building{
		{h: 512, facade: texCream},
		{h: 384, facade: texRust},
		{h: 384, facade: texOchre, enter: true, weapon: "weapon_shotgun", ammo: "ammo_buckshot", room: roomLounge},
		{h: 512, facade: texRose},
		{h: 256, facade: texCream, enter: true, weapon: "weapon_9mmAR", ammo: "ammo_9mmAR", room: roomCellar},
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
	ctx.Brush(box(-end, yb, 0, end, s*(halfY+wallT), wallTop, texWall))
	for _, x := range []float64{-1, 1} {
		ctx.Brush(box(x*halfX, yq, 0, x*end, s*(halfY+wallT), wallTop, texWall))
	}
	var roofs []string
	for _, b := range rowOf(s) {
		roofs = append(roofs, roofOf(s, b)...)
		if b.enter {
			palazzo(ctx, s, b)
			furnishHall(ctx, s, b)
		} else {
			skin(ctx, s, b)
			ctx.Brush(box(b.x0, s*(quayEdge+16), 0, b.x1, yb, b.h, texWall, endSkin(s, b, true, true, behindSkin(s))))
		}
	}
	ctx.BrushEntity("func_illusionary", roofs, "zhlt_noclip", "1")
	backdropEntity(ctx, append(sideBackdrop(ctx, s), endBackdrop(ctx, yq, s*(halfY+wallT))...))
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
	// A power weapon at the end of the middle alley: the farthest walk from every spawn, and the only way back is
	// down the alley in view of the quay.
	power, ammo := "weapon_gauss", "ammo_gaussclip"
	if s < 0 {
		power, ammo = "weapon_crossbow", "ammo_crossbow"
	}
	ctx.Point(power, 0, s*860, 8)
	ctx.Point(ammo, 40, s*820, 8)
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
	skin(ctx, s, b)
	// side walls, ceiling block, solid back
	ctx.Brush(box(b.x0, d(16), 0, b.x0+16, d(roomEnd), ceilZ, texWall, endSkin(s, b, true, false, mapkit.Sides{})))
	ctx.Brush(box(b.x1-16, d(16), 0, b.x1, d(roomEnd), ceilZ, texWall, endSkin(s, b, false, true, mapkit.Sides{})))
	ctx.Brush(box(b.x0, d(16), ceilZ, b.x1, d(roomEnd), b.h, texWall,
		endSkin(s, b, true, true, withFront(s, mapkit.Sides{Top: mapkit.T(texRoof), Bottom: mapkit.T(texCeil)}))))
	ctx.Brush(box(b.x0, d(roomEnd), 0, b.x1, s*halfY, b.h, texWall, endSkin(s, b, true, true, mapkit.Sides{Top: mapkit.T(texRoof)})))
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

// endSkin gives the faces of a building that look into the alleys (its west end, and its east end) the facade
// texture too, so the windows painted on the front carry round the sides (the sides used to be blank plaster).
// The pattern starts where the building's body does, so windows line up from storey to storey and from block to block.
func endSkin(s float64, b building, west, east bool, sd mapkit.Sides) mapkit.Sides {
	y0 := s * (quayEdge + 16)
	if west { // u runs towards -y on a face looking west
		sd.W = mapkit.T(b.facade).WithOU(y0)
	}
	if east { // and towards +y on one looking east
		sd.E = mapkit.T(b.facade).WithOU(-y0)
	}
	return sd
}

// behindSkin textures the solid block behind a facade: roof on top, and a dark face where the windows' recesses end.
func behindSkin(s float64) mapkit.Sides { return withFront(s, mapkit.Sides{Top: mapkit.T(texRoof)}) }

// withFront gives sides the dark recess-back texture on the face towards the canal.
func withFront(s float64, sd mapkit.Sides) mapkit.Sides {
	if s > 0 {
		sd.S = mapkit.T(texDark)
	} else {
		sd.N = mapkit.T(texDark)
	}
	return sd
}

// skin is a building's facade: a 16-unit wall with a window cut for every window painted on it, a storey at a
// time (and an open door in the second tile of an enterable building's ground floor). Every window has a pane of
// breakable glass in it, except the two open ground-floor windows of an enterable building; behind a window is the
// hall (ground floor of a palazzo) or a dark recess.
func skin(ctx *mapkit.Ctx, s float64, b building) {
	d := func(depth float64) float64 { return s * (quayEdge + depth) }
	tiles := int((b.x1 - b.x0) / 128)
	sides := faceSides(s, b)
	for band := range int(b.h / 128) {
		z0 := 128 * float64(band)
		var holes []opening
		for k := range tiles {
			lo, hi := 42.0, 86.0
			hz0, hz1 := z0+32, z0+100
			door := b.enter && band == 0 && k == 1
			if door {
				lo, hi, hz0, hz1 = 28, 100, 0, 104
			}
			h := opening{b.x0 + 128*float64(k) + lo, b.x0 + 128*float64(k) + hi, hz0, hz1}
			if s < 0 {
				h = opening{b.x1 - 128*float64(k) - hi, b.x1 - 128*float64(k) - lo, hz0, hz1}
			}
			holes = append(holes, h)
			// the ground-floor windows at both ends of a palazzo are open (no glass, a 32-unit sill): shoot out of them
			open := b.enter && band == 0 && (k == 0 || k == tiles-1)
			if !door && !open {
				ctx.BrushEntity("func_breakable", []string{box(h.lo, d(6), h.z0, h.hi, d(10), h.z1, texGlass)},
					"material", "0", "health", "5", "rendermode", "2", "renderamt", "150")
			}
		}
		if s < 0 {
			slices.Reverse(holes)
		}
		wallPieces(b.x0, b.x1, z0, z0+128, holes, func(lo, hi, zl, zh float64) {
			ctx.Brush(box(lo, d(0), zl, hi, d(16), zh, texWall, sides))
		})
	}
}
