package main

import (
	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
)

// House exteriors in prairie style: the flat walkable roofs stay, and around them come the parts that make a box
// read as a house: deep eaves with fascia and gutters, corner boards, a foundation band, framed windows with
// sills, crossbars and shutters, a door frame and a small porch roof on posts, downspouts, a chimney cap.

const eave = 24.0 // how far the roof overhangs the walls

// roofAccess are the ways up to the roofs that run past a house wall (x0, y0, x1, y1, world): the exterior stairs
// and the snowbank (roofs()) and the steam-vent updraft (hall.go). No eave over them: it would block the climb.
var roofAccess = [][4]float64{
	{-1472, 1000, -1408, 1216},   // stairs up the west side of N0
	{1484, -320, 1712, -256},     // stairs up the south side of the east house
	{-1760, -1240, -1408, -1112}, // snowbank to S0
	{352, -1348, 416, -1286},     // steam vent behind S2
}

func overlaps(a, b [4]float64, grow float64) bool {
	return a[0] < b[2]+grow && b[0]-grow < a[2] && a[1] < b[3]+grow && b[1]-grow < a[3]
}

// eaveStrip is one side's overhang (x0, y0, x1, y1) and which side it is: 0 south, 1 north, 2 west, 3 east.
type eaveStrip struct {
	r    [4]float64
	side int
}

// eaveStrips are house h's roof overhangs, without the sides that have a way up to the roof.
func eaveStrips(h layout.House) []eaveStrip {
	f := layout.Footprint(h)
	x0, y0, x1, y1 := f[0], f[1], f[2], f[3]
	all := [][4]float64{
		{x0 - eave, y0 - eave, x1 + eave, y0}, // south (with the corners)
		{x0 - eave, y1, x1 + eave, y1 + eave}, // north (with the corners)
		{x0 - eave, y0, x0, y1},               // west
		{x1, y0, x1 + eave, y1},               // east
	}
	var out []eaveStrip
	for i, s := range all {
		blocked := false
		for _, a := range roofAccess {
			blocked = blocked || overlaps(s, a, 8)
		}
		if !blocked {
			out = append(out, eaveStrip{s, i})
		}
	}
	return out
}

// eaves adds the roof overhang around house h: solid (it's part of the walkable roof), snow on top, painted
// soffit below, a gutter along its outer edge.
func (g *gen) eaves(h layout.House) {
	top := mapkit.Sides{Top: mapkit.T(texRoofsnow), Bottom: mapkit.T(texTrim)}
	for _, e := range eaveStrips(h) {
		s, i := e.r, e.side
		g.w = append(g.w, g.box(s[0], s[1], roof-12, s[2], s[3], roof, texTrim, top))
		gut := [4]float64{s[0], s[1] - 3, s[2], s[1]} // gutter on the outer edge
		switch i {
		case 1:
			gut = [4]float64{s[0], s[3], s[2], s[3] + 3}
		case 2:
			gut = [4]float64{s[0] - 3, s[1], s[0], s[3]}
		case 3:
			gut = [4]float64{s[2], s[1], s[2] + 3, s[3]}
		}
		g.decor = append(g.decor, g.box(gut[0], gut[1], roof-16, gut[2], gut[3], roof-9, texMetal))
	}
}

// wallBox is a box against one of the house's outer walls, in house-local terms: side is "front" (y = -224),
// "back" (y = 224), "left" (x = -256) or "right" (x = 256); a..b runs along the wall; out0..out1 is the distance
// out from the wall's outer face (negative goes into the wall).
func (k houseKit) wallBox(side string, a, b, out0, out1, z0, z1 float64, tex string, f faces) {
	switch side {
	case "front":
		k.b(a, -224-out1, z0, b, -224-out0, z1, tex, f, &k.g.decor)
	case "back":
		k.b(a, 224+out0, z0, b, 224+out1, z1, tex, f, &k.g.decor)
	case "left":
		k.b(-256-out1, a, z0, -256-out0, b, z1, tex, f, &k.g.decor)
	default:
		k.b(256+out0, a, z0, 256+out1, b, z1, tex, f, &k.g.decor)
	}
}

// The house windows' sill and head heights (houseWalls cuts the openings).
const winZ0, winZ1 = 40.0, 100.0

// window frames the window a..b on side: trim around it, a sill, crossbars over the glass, and shutters if asked.
func (k houseKit) window(side string, a, b float64, shutters bool) {
	k.windowAt(side, a, b, winZ0, winZ1, shutters)
}

// windowAt is window with the sill and head at z0 and z1 (upper-floor windows).
func (k houseKit) windowAt(side string, a, b, z0, z1 float64, shutters bool) {
	k.wallBox(side, a-4, a, 0, 2, z0, z1, texTrim, nil)
	k.wallBox(side, b, b+4, 0, 2, z0, z1, texTrim, nil)
	k.wallBox(side, a-4, b+4, 0, 2, z1, z1+5, texTrim, nil)
	k.wallBox(side, a-7, b+7, 0, 4, z0-4, z0, texTrim, nil) // sill
	m := (a + b) / 2
	start := len(k.g.decor)
	k.wallBox(side, m-1, m+1, -6, -5, z0, z1, texTrim, nil) // crossbars, just outside the glass
	k.wallBox(side, a, b, -6, -5, (z0+z1)/2-1, (z0+z1)/2+1, texTrim, nil)
	// Fold just the trim into the existing facade entity. Keep each
	// pane independent so it can still break and leave a clear opening.
	if k.g.sashes == nil {
		k.g.sashes = make(map[string][]string)
	}
	k.g.sashes[k.h.Name] = append(k.g.sashes[k.h.Name], k.g.decor[start:]...)
	k.g.decor = k.g.decor[:start]
	if shutters {
		k.wallBox(side, a-30, a-6, 0, 3, z0-2, z1+2, texShutter, nil)
		k.wallBox(side, b+6, b+30, 0, 3, z0-2, z1+2, texShutter, nil)
	}
}

// exterior adds house h's exterior details (all decoration players walk through, except the eaves).
func (g *gen) exterior(k houseKit) {
	g.eaves(k.h)
	// windows (the openings houseWalls cuts)
	k.window("front", -200, -104, true)
	k.window("front", 104, 200, true)
	bw := backWindow(k.h)
	k.window("back", bw[0], bw[1], false)
	k.window("left", -120, -24, false)
	k.window("right", -120, -24, false)
	// door frame and porch roof on two posts
	k.wallBox("front", -46, -40, 0, 3, 8, 112, texTrim, nil)
	k.wallBox("front", 40, 46, 0, 3, 8, 112, texTrim, nil)
	k.wallBox("front", -46, 46, 0, 3, 112, 118, texTrim, nil)
	k.wallBox("front", -70, 70, 0, 50, 118, 124, texTrim, faces{sideTop: texRoofsnow})
	for _, a := range []float64{-64, 58} {
		k.wallBox("front", a, a+6, 42, 48, 8, 118, texTrim, nil)
	}
	// foundation band (not across the door) and corner boards
	k.wallBox("front", -258, -46, 0, 2, 0, 14, texTudorBase, nil)
	k.wallBox("front", 46, 258, 0, 2, 0, 14, texTudorBase, nil)
	k.wallBox("back", -258, 258, 0, 2, 0, 14, texTudorBase, nil)
	k.wallBox("left", -224, 224, 0, 2, 0, 14, texTudorBase, nil)
	k.wallBox("right", -224, 224, 0, 2, 0, 14, texTudorBase, nil)
	for _, c := range [][2]float64{{-258, -226}, {250, -226}, {-258, 218}, {250, 218}} {
		k.b(c[0], c[1], 14, c[0]+8, c[1]+8, 128, texTrim, nil, &g.decor)
	}
	// downspouts at the front corners, under the gutter
	k.wallBox("front", -252, -248, 1, 5, 0, roof-14, texMetal, nil)
	k.wallBox("front", 248, 252, 1, 5, 0, roof-14, texMetal, nil)
	// chimney cap
	ct := chimneyTop(k.h)
	k.b(-193, 37, ct, -137, 93, ct+4, texMetal, nil, &g.decor)
}
