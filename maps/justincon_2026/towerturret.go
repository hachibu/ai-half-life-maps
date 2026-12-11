package main

import (
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"

	tx "halflifemaps/tools/mapkit/textures"
)

const (
	towerGun    = "tower_turret"
	turretSkin  = "WT_CAST"
	turretPanel = "WT_SIDE"
	turretLabel = "WT_CONTROL"
	turretSteel = "WT_STEEL"
	turretX     = wtX + 48
	turretY     = wtY - 66
	turretZ     = wtRoofTop + 49
)

func turretSide() *paint.Canvas {
	im := noiseTex(128, 48, 1.3, 0.2, 0.8, col{47, 76, 81}, col{74, 105, 108})()
	im.RectOutline(2, 2, 125, 45, col{113, 135, 132}, 2)
	im.RectOutline(5, 5, 122, 42, col{32, 51, 57}, 1)
	for _, x := range []float64{9, 118} {
		for _, y := range []float64{9, 38} {
			im.Ellipse(x-2, y-2, x+2, y+2, col{178, 181, 167})
			im.Line([]float64{x - 1, y + 1, x + 1, y - 1}, col{44, 57, 61}, 1)
		}
	}
	im.Text(32, 24, "06", col{240, 219, 155}, tx.Bold(22), "mm")
	for x := 56.0; x < 106; x += 10 {
		im.Line([]float64{x, 31, x + 7, 16}, col{28, 44, 50}, 5)
		im.Line([]float64{x + 3, 32, x + 10, 17}, col{130, 153, 150}, 1)
	}
	return im
}

// turretGun is the turret's brush model, centred on its trunnion at (x, y, z). Local +X runs along the barrel
// and the origin brush is the trunnion, so the whole receiver, sight and grips turn with the player's aim. The
// water tower and the park's flak gun both use it, so the two mounted guns look alike. Two guns cost real leafs
// (brush models count too, and the map is at its limit): banding rings round the barrel cost 32 each, so it has none.
func (g *gen) turretGun(x, y, z float64) []string {
	part := func(x0, y0, z0, x1, y1, z1 float64, tex string) string {
		return g.box(x+x0, y+y0, z+z0, x+x1, y+y1, z+z1, tex)
	}
	sleeve := func(start, end, r0, r1 float64, tex string) string {
		var pts []mapkit.V3
		for i := range 8 {
			a := float64(i)*math.Pi/4 + math.Pi/8
			for _, ring := range [][2]float64{{start, r0}, {end, r1}} {
				pts = append(pts, mapkit.V3{x + ring[0], y + math.Round(ring[1]*math.Cos(a)), z + math.Round(ring[1]*math.Sin(a))})
			}
		}
		return g.Hull(pts, tex, "")
	}
	var hull []mapkit.V3
	for _, side := range []float64{-12, 12} {
		for _, p := range [][2]float64{{-22, -7}, {-15, -13}, {16, -13}, {23, -6}, {23, 7}, {14, 13}, {-16, 13}, {-22, 7}} {
			hull = append(hull, mapkit.V3{x + p[0], y + side, z + p[1]})
		}
	}
	var housing []mapkit.Face
	for _, plane := range mapkit.HullPlanes(hull) {
		skin := mapkit.T(turretSkin)
		if math.Abs(plane.N[1]) > .99 {
			lo, hi := mapkit.URange(plane.N, x-22, y-12, x+23, y+12)
			skin = g.Fit(turretPanel, lo, hi, z-13, z+13)
		}
		housing = append(housing, mapkit.Face{N: plane.N, D: plane.D, Tex: skin})
	}
	gun := []string{
		g.Brush(housing),
		sleeve(23, 48, 9, 7, turretSkin), sleeve(48, 66, 5, 5, turretSteel),
		sleeve(66, 73, 7, 7, turretSkin), sleeve(73, 74, 4, 4, texTire),
		part(-18, -5, 13, 5, 5, 15, turretSteel), part(-13, -4, 15, -9, 4, 20, turretSkin),
		part(8, -2, 13, 10, 2, 19, turretSteel),
		part(-27, -13, -2, -21, 13, 2, turretSteel),
		part(-3, -3, -3, 3, 3, 3, "ORIGIN"),
	}
	for _, side := range []float64{-12, 12} {
		gun = append(gun, part(-29, side-2, -9, -24, side+2, 5, texTire))
	}
	return gun
}

// turretPost is a studio model of the tower turret's fixed swivel column (the tower model's own rings and
// colours), for a turretGun whose trunnion is 49 units above the floor it stands on. A model costs no leafs; the
// map has almost none left.
const turretPost = "models/justincon_2026/turret_post.mdl"

func writeTurretModels(valve string) error {
	if err := writeTowerFlash(valve); err != nil {
		return err
	}
	mdl := propModel("turret_post.mdl", "s", func(m *smMesh) {
		for _, ring := range [][4]float64{{0, 5, 18, sbGrey}, {5, 30, 12, sbTank}, {30, 37, 16, sbGrey}} {
			m.rod(mapkit.V3{0, 0, ring[0]}, mapkit.V3{0, 0, ring[1]}, ring[2], int(ring[3]))
		}
	})
	mdl.Tex = suburbTexture()
	return mdl.WriteMDL(filepath.Join(valve, turretPost))
}

// placeTurretPost stands the post at (x, y) on floor z inside an invisible solid the width of its column.
func (g *gen) placeTurretPost(x, y, z float64) {
	g.point("env_sprite", x, y, z, "model", turretPost, "spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	g.bent("func_wall", []string{g.box(x-11, y-11, z, x+11, y+11, z+36, texMetal)}, "rendermode", 2, "renderamt", 0)
}

func (g *gen) towerTurret() {
	const x, y, z = turretX, turretY, turretZ
	// The fixed base is part of the tower model. A narrow solid matches its column.
	g.bent("func_wall", []string{g.box(x-11, y-11, wtRoofTop, x+11, y+11, z-12, texMetal)}, "rendermode", 2, "renderamt", 0)
	gun := g.turretGun(x, y, z)
	g.bent("func_tank", gun, "targetname", towerGun, "spawnflags", 32, "angles", "0 215 0",
		"yawrange", 65, "yawrate", 100, "yawtolerance", 3, "pitchrange", 50, "pitchrate", 75, "pitchtolerance", 3,
		"barrel", 75, "firerate", 5, "bullet", 2, "bullet_damage", 12, "spread", 1,
		"spriteflash", towerFlash, "spritescale", 0.55, "target", "tower_turret_report")
	g.point("ambient_generic", x, y, z, "targetname", "tower_turret_report", "message", "weapons/hks1.wav", "health", 8, "spawnflags", 2+16+32)
	// The control volume is by the fixed operator station, clear of the upper ladder landing.
	g.bent("func_tankcontrols", []string{
		g.box(x+16, y+12, wtRoofTop+16, x+58, y+53, wtRoofTop+68, "AAATRIGGER"),
		g.box(x+34, y+30, wtRoofTop+50, x+38, y+34, wtRoofTop+54, "ORIGIN"),
	}, "target", towerGun)
	g.bent("func_wall", []string{
		g.box(x+14, y+29, wtRoofTop, x+20, y+35, wtRoofTop+30, turretSkin),
		g.Sign(turretLabel, x+5, y+29, wtRoofTop+29, x+31, y+36, wtRoofTop+43, "n", turretSteel),
	})
}

const towerFlash = "sprites/justincon_2026_towerflash.spr"

// Three additive frames give each shot a short amber flash at the barrel tip.
func writeTowerFlash(valve string) error {
	const size = 32
	var palette [256][3]uint8
	for i := range palette {
		t := float64(i) / 255
		palette[i] = [3]uint8{uint8(255 * math.Sqrt(t)), uint8(216 * t), uint8(128 * t * t)}
	}
	var frames [][]byte
	for frame := range 3 {
		pixels := make([]byte, size*size)
		for y := range size {
			for x := range size {
				dx, dy := float64(x)-15.5, float64(y)-15.5
				r := math.Hypot(dx, dy)
				a := math.Atan2(dy, dx)
				reach := (11 - float64(frame)*3) * (0.67 + 0.33*math.Cos(5*a+float64(frame)*0.4))
				pixels[y*size+x] = byte(255 * max(0, 1-r/reach))
			}
		}
		frames = append(frames, pixels)
	}
	return mapkit.WriteSPR(filepath.Join(valve, towerFlash), size, size, frames, palette, size/2)
}

func init() {
	register(feature{
		name: "water tower turret", build: (*gen).towerTurret, models: writeTurretModels,
		textures: func(add func(string, tx.Draw)) {
			add(turretSkin, noiseTex(64, 64, 1.2, 0.2, 0.8, col{46, 72, 78}, col{76, 104, 104}))
			add(turretSteel, noiseTex(32, 32, 1, 0.2, 0.8, col{77, 83, 85}, col{149, 151, 143}))
			add(turretPanel, turretSide)
			add(turretLabel, func() *paint.Canvas {
				im := paint.NewCanvas(64, 32, col{29, 46, 51})
				im.RectOutline(1, 1, 62, 30, col{224, 173, 67}, 2)
				im.Text(32, 10, "USE", col{255, 227, 159}, tx.Bold(14), "mm")
				im.Text(32, 23, "TURRET", col{230, 234, 217}, tx.Bold(9), "mm")
				return im
			})
		},
		views: []mapkit.View{view("towerTurret", 1851, 1074, 857, turretX, turretY, turretZ)},
	})
}
