package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/textures"
)

// Zone "room": four lit rooms around a pillar, joined in a ring by doorways, with a spawn in each, a crate you climb
// by 8-unit stairs and two weapons. Copy this file to add a zone.
//
// Things new maps get wrong (see AGENTS.md: Lessons and References):
//   - Stairs: use stairs() from helpers.go (8-unit risers); every walkable area needs a route in Routes.
//   - Strong weapons (RPG, gauss, egon, crossbow) go in exposed or dead-end spots, well away from spawns.
//   - No spawn may see another (make play fails the build): the pillar and walls screen these four, and the
//     doorways sit off every line between them.
//   - Outdoors: one zone must register the lowercase sky texture, e.g. {Name: "sky", Draw: textures.Base("sky")}.
//   - Small brushes (furniture, trim, steps) go in a func_detail entity so full VIS stays fast.
func init() {
	mapkit.AddZone(mapkit.Zone{
		Bounds: &[6]float64{-528, -528, -16, 528, 528, 272}, // this zone's space; other zones must not overlap it
		Textures: []mapkit.Texture{ // zone-prefixed names
			{Name: "ROOM_FLOOR", Draw: textures.Base("WOODFLOOR")},
			{Name: roomWall, Draw: textures.Base("WALLPAPER")},
			{Name: "ROOM_CEIL", Draw: textures.Base("CEILING")},
			{Name: roomCrate, Draw: textures.Base("CONCRETE")},
		},
		Routes: []mapkit.Route{
			{
				Name: "room: round the ring of rooms through the four doorways", FloorZ: 0,
				Points: []mapkit.V2{{-300, -300}, {-300, -192}, {192, -192}, {192, 192}, {-192, 192}, {-192, -300}},
			},
			{Name: "room: up the stairs onto the crate", FloorZ: 0, Points: []mapkit.V2{{400, -240}, {400, -320}, {400, -400}}},
		},
		Views: []mapkit.View{{Name: "room", Eye: mapkit.V3{150, -150, 120}, Target: mapkit.V3{400, -400, 40}}},
		Build: buildRoom,
	})
}

const (
	roomWall  = "ROOM_WALL"
	roomCrate = "ROOM_CRATE"
)

func buildRoom(ctx *mapkit.Ctx) {
	const r, h = 512, 256
	for _, b := range []struct {
		x0, y0, z0, x1, y1, z1 float64
		tex                    string
	}{
		{-r - 16, -r - 16, -16, r + 16, r + 16, 0, "ROOM_FLOOR"},
		{-r - 16, -r - 16, h, r + 16, r + 16, h + 16, "ROOM_CEIL"},
		{r, -r, 0, r + 16, r, h, roomWall},
		{-r - 16, -r, 0, -r, r, h, roomWall},
		{-r, r, 0, r, r + 16, h, roomWall},
		{-r, -r - 16, 0, r, -r, h, roomWall},
		{-64, -64, 0, 64, 64, h, roomWall}, // the pillar in the middle
		{352, -448, 0, 448, -352, 48, roomCrate},
	} {
		ctx.Brush(box(b.x0, b.y0, b.z0, b.x1, b.y1, b.z1, b.tex))
	}
	// The walls between the rooms run out from the pillar along both axes, each with a doorway at 160..224 from
	// the middle: off the lines between the spawns, so no spawn sees another.
	for _, sg := range []float64{-1, 1} {
		lo, hi := []float64{64, 224}, []float64{160, r}
		for _, seg := range [][2]float64{{lo[0], hi[0]}, {lo[1], hi[1]}} {
			a, b := min(sg*seg[0], sg*seg[1]), max(sg*seg[0], sg*seg[1])
			ctx.Brush(box(a, -8, 0, b, 8, h, roomWall)) // along y = 0
			ctx.Brush(box(-8, a, 0, 8, b, h, roomWall)) // along x = 0
		}
	}
	// 8-unit stairs up the crate's north side, as func_detail (small brushes don't cut VIS)
	ctx.BrushEntity("func_detail", stairs(368, -352, 432, -280, 0, 48, roomCrate, 8, "-y"), "zhlt_detaillevel", "1")
	for _, p := range [][2]float64{{-300, -300}, {300, -300}, {-300, 300}, {300, 300}} {
		ctx.Point("info_player_deathmatch", p[0], p[1], 37, "angles", "0 0 0") // floor + 37
	}
	ctx.Point("weapon_shotgun", 400, -400, 58) // on the crate
	ctx.Point("weapon_9mmAR", -300, 400, 10)
	for _, p := range [][2]float64{{-300, -300}, {300, -300}, {-300, 300}, {300, 300}} {
		ctx.Point("light", p[0], p[1], 200, "_light", "255 240 220 200")
	}
}
