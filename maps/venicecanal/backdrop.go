package main

import "halflifemaps/tools/mapkit"

// The backdrop: above the plaster of the boundary walls (up to wallTop) the walls are sky, so the sky shows over
// the roofs, and two thin see-through sheets inside each wall carry the far city's skyline as silhouettes: a nearer,
// warmer layer 5 units in front of the wall and a hazier, paler one behind it, showing through its gaps. Each zone
// builds the stretch of wall it owns; the texture is placed by world position, so the stretches join up. The sheets
// are decoration (no collision).

// skylineOff is how far each wall's skyline is shifted along its wall, so the four walls don't show the same
// buildings: north, south, east, west. The far layer is shifted another 200, so its towers don't hide behind the
// near layer's.
var skylineOff = map[string]float64{"n": 0, "s": 300, "e": 150, "w": 450}

const farShift = 200.0

// skySheet is a sheet of skyline texture tex from (x0, y0) to (x1, y1), as a brush for the backdrop entity. The
// texture hangs from the lid, so its bottom row sits on wallTop.
func skySheet(tex string, x0, y0, x1, y1, off float64) string {
	t := mapkit.T(tex).WithScale(skylineScale, skylineScale).WithOU(off).WithOV(lidZ / skylineScale)
	return box(x0, y0, wallTop, x1, y1, lidZ, tex, mapkit.Sides{N: t, S: t, E: t, W: t})
}

// layers is the two sheets (near, then far) of one stretch of wall: the stretch's extent is from (x0, y0) to (x1, y1)
// and the far sheet stands inset further, behind. inset is the distance of the near sheet from the wall's inner
// face (positive towards the inside); dx, dy say which way is inside.
func layers(x0, y0, x1, y1, inset, dx, dy, off float64) []string {
	sheet := func(tex string, d, o float64) string {
		ax0, ay0, ax1, ay1 := x0, y0, x1, y1
		if dx != 0 { // an end wall: the sheet is thin in x, inside the wall by d
			ax0, ax1 = x0+dx*(inset-d)-1, x0+dx*(inset-d)+1
		} else {
			ay0, ay1 = y0+dy*(inset-d)-1, y0+dy*(inset-d)+1
		}
		return skySheet(tex, min(ax0, ax1), min(ay0, ay1), max(ax0, ax1), max(ay0, ay1), o)
	}
	return []string{sheet(texSkyline, 0, off), sheet(texSkyFar, 3, off+farShift)}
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
	out := layers(halfX, ya, halfX, yb, 5, -1, 0, skylineOff["e"])
	return append(out, layers(-halfX, ya, -halfX, yb, 5, 1, 0, skylineOff["w"])...)
}

// sideBackdrop is the sky and skyline of the north (s = 1) or south (s = -1) boundary wall.
func sideBackdrop(ctx *mapkit.Ctx, s float64) []string {
	end := halfX + wallT
	skyWall(ctx, -end, s*halfY, end, s*(halfY+wallT))
	off := skylineOff["n"]
	if s < 0 {
		off = skylineOff["s"]
	}
	return layers(-halfX, s*halfY, halfX, s*halfY, 5, 0, -s, off)
}
