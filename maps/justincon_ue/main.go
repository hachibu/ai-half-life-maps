// Command justincon_ue generates a snowy prairie neighbourhood for Half-Life deathmatch.
// The northwest arcade, east band room and blue house lead to a 32-PC underground LAN hall.
//
//	go run ./maps/justincon_ue    (or: make build MAP=justincon_ue)
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
)

const name = "justincon_ue"

func main() {
	mapkit.Main(mapkit.Program{Name: name, Generate: generate, Routes: routes, Views: views})
}

// Layout constants (the street plan itself is in package layout).
const (
	xw, xe, ys, yn = layout.XW, layout.XE, layout.YS, layout.YN
	roof           = layout.Roof
	eb             = -512.0         // earth bottom
	bf, bc         = -176.0, -64.0  // basement / tunnel floor and tunnel ceiling
	hf, hc         = -464.0, -48.0  // hall floor and ceiling
	px0, px1       = 464.0, 560.0   // the blue house's reveal passage
	gx0, gy0       = 1280.0, 448.0  // north garage
	gx1, gy1       = 1600.0, 704.0  //
	sdoorX0        = -620.0         // server room door
	sdoorX1        = -500.0         //
	tableH         = hf + 30        // LAN pod desks
	srvX0, srvY0   = -700.0, -560.0 // server room
	srvX1, srvY1   = -420.0, -384.0 //
	srvZ0, srvZ1   = hf, -336.0     //
	hallX0, hallY0 = -832.0, -384.0 // the hall
	hallX1, hallY1 = 832.0, 384.0   //
	lin            = 8.0            // hall wall lining
	ix0, ix1       = hallX0 + lin, hallX1 - lin
	iy0, iy1       = hallY0 + lin, hallY1 - lin
)

var (
	park    = [4]float64{-896, -448, 896, 448}
	road    = [4]float64{-1152, -704, 1152, 704} // outer edge of the loop road
	wstreet = [4]float64{-3072, -128, -1152, 128}
	scale   = map[string]float64{
		texSnow: 1, texHillsnow: 4, texSnowroad: 1, texSnowroadX: 1, texRoofsnow: 1, texTunnelwall: 1, texTunnelfloor: 1,
		texHallwall: 1, texHallceil: 2, texArcadecarpet: 1, texIce: 3, texCeiltile: 2, texCeiling: 2, texWallpaper: 1,
		texComicWall: 0.5, texComicSpin: 0.5, texTradeShelf: 0.5, texVCT: 0.75, texVideoCarpet: 0.75, texTerracotta: 0.75,
	}
)

type item struct {
	cls     string
	x, y, z float64
}

type spawnPoint struct {
	x, y, z float64
	yaw     int
}

// gen collects the map as it's built: world brushes, decoration (func_illusionary), entities, pickups, spawns.
type gen struct {
	*mapkit.Maker
	w, decor, glass []string
	water           []string   // world brushes with a ! texture: always structural (the compiler rejects water in func_detail)
	scratch         []string   // brushes on their way into a brush entity (houseKit helpers write to a list)
	tvScreens       []string   // dark screen faces during a neighborhood power cut
	shopGlass       []shopPane // shop windows: breakable, and they ring the shop's alarm
	terrain         []string   // the hills around the town: scenery behind the clip walls (func_illusionary)
	snowModels      []crossingSnowCell
	sashes          map[string][]string // world-space window crossbars converted to studio mesh
	groves          [8][]groveTree
	ents, bents     []string
	items           []item
	spawns          []spawnPoint
	earthN          int
	weaponN         int    // round-robin over the weapon/ammo lists
	handleSlots     [2]int // CRT handle screens placed per side (west, east)
}

func (g *gen) point(cls string, x, y, z float64, kv ...any) {
	g.ents = append(g.ents, mapkit.Point(cls, x, y, z, kv...))
}

func (g *gen) light(x, y, z float64, rgb [3]int, i int) {
	g.point("light", mapkit.Round(x), mapkit.Round(y), mapkit.Round(z), "_light", fmt.Sprintf("%d %d %d %d", rgb[0], rgb[1], rgb[2], dimBasement(z, i, basementDim)))
}

// The basement (everything between the LAN hall floor and the street: the hall, the house basements, the tunnels,
// the arcade and band room) is lit more dimly than its lights were first tuned: the regular lights at 80%, the
// battery emergency circuit at 40%. The secret level far below is not part of it.
const (
	basementDim          = 0.8
	basementEmergencyDim = 0.4
)

// dimBasement is brightness i scaled by k when the light at height z is in the basement.
func dimBasement(z float64, i int, k float64) int {
	if z >= 0 || z < hf-100 {
		return i
	}
	return int(math.Round(float64(i) * k))
}

func (g *gen) bent(cls string, brushes []string, kv ...any) {
	g.bents = append(g.bents, mapkit.BrushEntity(cls, brushes, kv...))
}

func (g *gen) item(cls string, x, y, z float64) { g.items = append(g.items, item{cls, x, y, z}) }

func (g *gen) spawn(x, y, floorZ float64) {
	yaw := mapkit.PyMod(int(mapkit.Deg(atan2(-y, -x))), 360)
	g.spawnFacing(x, y, floorZ, yaw)
}

func (g *gen) spawnFacing(x, y, floorZ float64, yaw int) {
	g.spawns = append(g.spawns, spawnPoint{x, y, floorZ + 37, yaw})
}

func (g *gen) box(x0, y0, z0, x1, y1, z1 float64, tex string, sides ...mapkit.Sides) string {
	return g.Box(x0, y0, z0, x1, y1, z1, tex, sides...)
}

func (g *gen) sign(tex string, x0, y0, z0, x1, y1, z1 float64, facing string) string {
	return g.Sign(tex, x0, y0, z0, x1, y1, z1, facing, texMetal)
}

// wall cuts openings (a, b, z0, z1) out of a wall running from lo to hi; mk makes the box spanning a..b
// along the wall and z0..z1 in height.
func wall(lo, hi, z0, z1 float64, openings [][4]float64, mk func(a, b, z0, z1 float64) string) []string {
	var out []string
	cur := lo
	for _, o := range sortedOpenings(openings) {
		a, b, oz0, oz1 := o[0], o[1], o[2], o[3]
		if a > cur {
			out = append(out, mk(cur, a, z0, z1))
		}
		if oz0 > z0 {
			out = append(out, mk(a, b, z0, oz0))
		}
		if oz1 < z1 {
			out = append(out, mk(a, b, oz1, z1))
		}
		cur = b
	}
	if cur < hi {
		out = append(out, mk(cur, hi, z0, z1))
	}
	return out
}

// wallX is a wall along x (y0..y1 thick) with openings cut out of it.
func (g *gen) wallX(x0, x1, y0, y1, z0, z1 float64, tex string, openings [][4]float64, sides ...mapkit.Sides) []string {
	return wall(x0, x1, z0, z1, openings, func(a, b, za, zb float64) string { return g.box(a, y0, za, b, y1, zb, tex, sides...) })
}

// wallY is a wall along y (x0..x1 thick) with openings cut out of it.
func (g *gen) wallY(y0, y1, x0, x1, z0, z1 float64, tex string, openings [][4]float64, sides ...mapkit.Sides) []string {
	return wall(y0, y1, z0, z1, openings, func(a, b, za, zb float64) string { return g.box(x0, a, za, x1, b, zb, tex, sides...) })
}

func sortedOpenings(o [][4]float64) [][4]float64 {
	s := append([][4]float64(nil), o...)
	sort.SliceStable(s, func(i, j int) bool {
		for k := range 4 {
			if s[i][k] != s[j][k] {
				return s[i][k] < s[j][k]
			}
		}
		return false
	})
	return s
}

func generate(out string) error {
	sizes, err := mapkit.WriteWAD(filepath.Join(out, name+".wad"), textureList(), mapkit.MipCentre)
	if err != nil {
		return err
	}
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: sizes}}
	g.earth()
	g.skyShell()
	for _, h := range layout.Houses {
		g.house(h)
	}
	for _, b := range g.glass {
		g.bent("func_breakable", []string{b}, "rendermode", 5, "renderamt", 32, "material", 0, "health", 20)
	}
	g.garages()
	g.roofs()
	g.outdoors()
	g.eliteComics()
	g.rewindVideo()
	g.tacoTower()
	g.shopAlarms()
	g.jumpPlane()
	g.tunnelDressing()
	g.hall()
	g.restoreThePower()
	g.neighborhoodGrid()
	g.fun()
	g.hills()
	if err := g.weather(); err != nil {
		return err
	}
	g.weaponsAndSpawns()
	return g.write(out)
}

// Keep the large outdoor cuts first. Inside, let the BSP split along
// room walls, and below grade along tunnel walls and landings too. In the
// LAN hall a single missed cut can put almost the whole town in view.
func (g *gen) visibilityWalls() (structural, detail []string) {
	structural, candidates := mapkit.SplitDetail(g.w, 256)
	structural = append(structural, g.water...)
	for _, b := range candidates {
		lo, hi := mapkit.BrushBBox(b)
		span := 128.0
		if lo[2]+hi[2] < 0 {
			span = 32
		}
		faces := 0
		for j := range 3 {
			if hi[j]-lo[j] >= span {
				faces++
			}
		}
		if faces >= 2 {
			structural = append(structural, b)
		} else {
			detail = append(detail, b)
		}
	}
	return structural, detail
}

func (g *gen) write(out string) error {
	// Some older servers stop packing entities when the packet is full.
	// Emit supplies before scenery without disturbing target firing order.
	var supplies strings.Builder
	for _, it := range g.items {
		supplies.WriteString(mapkit.Point(it.cls, mapkit.Round1(it.x), mapkit.Round1(it.y), it.z, "angles", fmt.Sprintf("0 %d 0", angle45(it.x, it.y))))
	}
	for _, s := range g.spawns {
		g.point("info_player_deathmatch", mapkit.Round1(s.x), mapkit.Round1(s.y), s.z, "angles",
			fmt.Sprintf("0 %d 0", s.yaw))
	}
	// The hills need no collision (players can't reach them): zhlt_noclip keeps them out of the clip hulls; in chunks
	// so each one's
	// bbox is small enough to cull.
	for _, part := range mapkit.Chunks(g.terrain, 2048) {
		g.bent("func_illusionary", part, "zhlt_noclip", 1)
	}
	for _, part := range mapkit.Chunks(g.decor, 2048) {
		g.bent("func_illusionary", part, "zhlt_noclip", 1)
	}
	structural, detail := g.visibilityWalls()
	tl, err := mapkit.Texlights(filepath.Join(out, name+".wad"), emissive(), 2)
	if err != nil {
		return err
	}
	// MaxRange is how far the game draws (sv_zmax; 4096 if unset): with the hills the world is about 10,000 corner
	// to corner.
	world := mapkit.Worldspawn(structural, "mapversion", "220", "wad", name+".wad", "skyname", name,
		"message", "JustinCon Ultimate Edition", "MaxRange", 12288)
	text := world + mapkit.DetailEntity(detail) + supplies.String() + strings.Join(g.bents, "") + strings.Join(g.ents, "") + switchedTexlights(tl)
	if err := mapkit.WriteMapFile(filepath.Join(out, name+".map"), text); err != nil {
		return err
	}
	// generated assets in the game's valve/ layout (sky, sprites, sounds)
	valve := filepath.Join(out, "valve")
	for _, sub := range []string{"gfx/env", "sprites", "sound/justincon_ue", snowDir} {
		if err := os.MkdirAll(filepath.Join(valve, sub), 0o750); err != nil {
			return err
		}
	}
	if err := writeSkybox(filepath.Join(valve, "gfx", "env", name)); err != nil {
		return err
	}
	if err := mapkit.WriteSPR(filepath.Join(valve, "sprites", "justincon_ue_steam.spr"), 64, 64, steamFrames(), snowPal, 32); err != nil {
		return err
	}
	if err := mapkit.WriteSPR(filepath.Join(valve, "sprites", "justincon_ue_board.spr"), 32, 32, boardGlow(), greenPal, 16); err != nil {
		return err
	}
	if err := makeSounds(filepath.Join(valve, "sound", "justincon_ue")); err != nil {
		return err
	}
	if err := writeFeatureModels(valve); err != nil {
		return err
	}
	if err := g.writeFacades(valve); err != nil {
		return err
	}
	if err := g.writeGroves(valve); err != nil {
		return err
	}
	if err := g.writeSnow(valve); err != nil {
		return err
	}
	fmt.Printf("world brushes %d (detail %d, earth %d)  decor %d  brush ents %d  items %d  spawns %d  snow models %d  point ents %d\n",
		len(structural), len(detail), g.earthN, len(g.decor), len(g.bents), len(g.items), len(g.spawns), len(g.snowModels), len(g.ents))
	return nil
}
