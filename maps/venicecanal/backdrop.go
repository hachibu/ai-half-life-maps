package main

import "halflifemaps/tools/mapkit"

// The backdrop: above the plaster of the boundary walls (up to wallTop) the walls are sky, so the sky shows over
// the roofs, and a thin see-through sheet 4 units inside each wall carries the far city's skyline as a silhouette
// (the sky shows between the shapes). Each zone builds the stretch of wall it owns; the texture is placed by world
// position, so the stretches join up. The sheets are decoration (no collision).

// skylineOff is how far each wall's skyline is shifted along its wall, so the four walls don't show the same
// buildings: north, south, east, west.
var skylineOff = map[string]float64{"n": 0, "s": 300, "e": 150, "w": 450}

// skySheet is a sheet (its texture hangs from the lid, so its bottom row sits on wallTop) of skyline from (x0, y0) to (x1, y1), as a brush for the backdrop entity.
func skySheet(x0, y0, x1, y1, off float64) string {
	t := mapkit.T(texSkyline).WithScale(skylineScale, skylineScale).WithOU(off).WithOV(lidZ / skylineScale)
	return box(x0, y0, wallTop, x1, y1, lidZ, texSkyline, mapkit.Sides{N: t, S: t, E: t, W: t})
}

// skyWall is a boundary wall's sky, from wallTop to the lid.
func skyWall(ctx *mapkit.Ctx, x0, y0, x1, y1 float64) {
	ctx.Brush(box(min(x0, x1), min(y0, y1), wallTop, max(x0, x1), max(y0, y1), lidZ, "sky"))
}

// backdropEntity puts the sheets in one see-through decoration entity (a {texture needs rendermode 4).
func backdropEntity(ctx *mapkit.Ctx, sheets []string) {
	ctx.BrushEntity("func_illusionary", sheets, "zhlt_noclip", "1", "rendermode", "4", "renderamt", "255")
}

// endBackdrop is the sky and skyline of the end walls (x = -halfX and x = halfX) for y from ya to yb.
func endBackdrop(ctx *mapkit.Ctx, ya, yb float64) []string {
	end := halfX + wallT
	skyWall(ctx, halfX, ya, end, yb)
	skyWall(ctx, -end, ya, -halfX, yb)
	return []string{
		skySheet(halfX-6, min(ya, yb), halfX-4, max(ya, yb), skylineOff["e"]),
		skySheet(-halfX+4, min(ya, yb), -halfX+6, max(ya, yb), skylineOff["w"]),
	}
}

// sideBackdrop is the sky and skyline of the north (s = 1) or south (s = -1) boundary wall.
func sideBackdrop(ctx *mapkit.Ctx, s float64) []string {
	end := halfX + wallT
	skyWall(ctx, -end, s*halfY, end, s*(halfY+wallT))
	off := skylineOff["n"]
	if s < 0 {
		off = skylineOff["s"]
	}
	return []string{skySheet(-halfX, s*(halfY-5)-1, halfX, s*(halfY-5)+1, off)}
}
