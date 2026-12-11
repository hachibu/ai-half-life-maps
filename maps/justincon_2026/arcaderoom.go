package main

import (
	"path/filepath"

	"halflifemaps/maps/justincon_2026/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The northwest basement arcade has a bank of upright machines on the west wall
// and another beside the air hockey table. Their painted screens and marquees
// are fitted to the same placement coordinates as the cabinet models.

const (
	texArcCarpet = "ARC_CARPET"
	texArcNeon   = "ARC_NEON"
	texArcScores = "ARC_SCORES"
	texArcPrizes = "ARC_PRIZES"
)

func init() {
	register(feature{
		name:     "arcade room",
		textures: arcadeTextures,
		models:   writeArcadeModel,
		build:    (*gen).arcadeRoom,
		views: []mapkit.View{
			n0View("arcadeDoor", 0, -250, 70, -90, 20, 40),
			n0View("arcadeCabinets", -123, -130, 58, -220, -102, 48),
			n0View("arcadeFighter", -149, -165, 59, -218, -167, 53),
			n0View("arcadeIsland", 44, -115, 66, -27, -22, 44),
			n0View("arcadePinball", 100, 20, 60, 215, -130, 36),
			n0View("arcadeHockey", 0, 100, 70, 85, 0, 20),
			n0View("arcadePrizes", 90, 10, 60, 228, 90, 30),
			cyberSoulViews[0], cyberSoulViews[1],
		},
	})
}

// houseNamed is the house with that name.
func houseNamed(name string) layout.House {
	for _, h := range layout.Houses {
		if h.Name == name {
			return h
		}
	}
	panic("no house " + name)
}

// n0View is a preview shot given in the arcade house's local coordinates (z is height above the basement floor).
func n0View(name string, ex, ey, ez, tx, ty, tz float64) mapkit.View {
	h := houseNamed("N0")
	ax, ay := layout.L2W(h, ex, ey)
	bx, by := layout.L2W(h, tx, ty)
	return view(name, ax, ay, bf+ez, bx, by, bf+tz)
}

func arcadeTextures(add func(string, tx.Draw)) {
	add(texArcCarpet, arcRoomCarpet)
	add(texArcNeon, arcRoomNeon)
	add(texArcScores, arcRoomScores)
	add(texArcPrizes, arcRoomPrizes)
	registerCabinetArt(add)
	cyberSoulTextures(add)
}

// arcRoomCarpet is the loud 90s carpet: squiggles, triangles and rings on navy.
func arcRoomCarpet() *paint.Canvas {
	im := paint.NewCanvas(64, 64, col{14, 10, 50})
	r := seeded(90)
	cols := []col{{255, 70, 190}, {60, 225, 255}, {255, 220, 70}, {110, 255, 140}, {170, 110, 255}}
	for i := range 26 {
		c := cols[i%len(cols)]
		x, y := r.Float64()*58, r.Float64()*58
		switch i % 3 {
		case 0:
			im.Polygon([]float64{x, y + 7, x + 4, y, x + 8, y + 7}, c)
		case 1:
			im.EllipseOutline(x, y, x+7, y+7, c, 1)
		default:
			im.Line([]float64{x, y + 3, x + 3, y, x + 6, y + 6, x + 9, y + 2}, c, 1)
		}
	}
	return im
}

func arcRoomNeon() *paint.Canvas {
	im := paint.NewCanvas(128, 32, col{16, 6, 28})
	im.RectOutline(1, 1, 126, 30, col{60, 225, 255}, 2)
	im.Text(64, 16, "ARCADE", col{255, 80, 200}, tx.Bold(22), "mm")
	return im
}

// arcRoomScores is the high-score board (drawn at 2 texels per unit so the initials read).
func arcRoomScores() *paint.Canvas {
	im := paint.NewCanvas(128, 64, col{10, 14, 30})
	im.RectOutline(0, 0, 127, 63, col{255, 220, 70}, 2)
	im.Text(64, 10, "HIGH SCORES", col{255, 220, 70}, tx.Bold(12), "mm")
	for i, row := range [][2]string{{"JJ", "999900"}, {"BS", "874200"}, {"RS", "761300"}} {
		y := 26 + 13*float64(i)
		im.Text(30, y, row[0], col{60, 230, 255}, tx.Bold(11), "mm")
		im.Text(80, y, row[1], col{255, 255, 255}, tx.Mono(10), "mm")
	}
	return im
}

func arcRoomPrizes() *paint.Canvas {
	im := paint.NewCanvas(64, 16, col{20, 8, 40})
	im.RectOutline(0, 0, 63, 15, col{255, 70, 190}, 1)
	im.Text(32, 8, "PRIZES  500 TIX", col{255, 230, 90}, tx.Bold(7), "mm")
	return im
}

// ------------------------------------------------------------------ the model

// Bands of the arcade model's texture (8 shades each; band 0 is unused).
const (
	aBlack, aRed, aBlue, aYellow, aPurple, aWhite, aSteel, aWood = 8, 16, 24, 32, 40, 48, 56, 64
	aGreenScr, aCyanScr, aPinkScr, aOrangeScr, aGlass            = 72, 80, 88, 96, 104
	aField, aRink, aGold, aPlush1, aPlush2                       = 112, 120, 128, 136, 144
)

func arcadeTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "arcade.bmp", W: 256, H: 16, Pix: make([]byte, 256*16), Flags: mapkit.MDLFullbright}
	band := func(base int, dark, bright [3]float64) {
		for i := range 8 {
			k := float64(i) / 7
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	band(aBlack, [3]float64{8, 8, 12}, [3]float64{56, 56, 66})
	band(aRed, [3]float64{90, 12, 24}, [3]float64{225, 50, 70})
	band(aBlue, [3]float64{16, 36, 100}, [3]float64{70, 120, 225})
	band(aYellow, [3]float64{120, 92, 12}, [3]float64{250, 215, 60})
	band(aPurple, [3]float64{50, 20, 90}, [3]float64{165, 100, 230})
	band(aWhite, [3]float64{120, 120, 126}, [3]float64{250, 250, 252})
	band(aSteel, [3]float64{60, 62, 70}, [3]float64{200, 204, 214})
	band(aWood, [3]float64{60, 36, 20}, [3]float64{160, 105, 60})
	band(aGreenScr, [3]float64{40, 150, 70}, [3]float64{150, 255, 170})
	band(aCyanScr, [3]float64{30, 140, 170}, [3]float64{150, 245, 255})
	band(aPinkScr, [3]float64{170, 40, 130}, [3]float64{255, 150, 230})
	band(aOrangeScr, [3]float64{190, 90, 20}, [3]float64{255, 200, 110})
	band(aGlass, [3]float64{90, 120, 140}, [3]float64{200, 230, 245})
	band(aField, [3]float64{20, 90, 60}, [3]float64{70, 190, 130})
	band(aRink, [3]float64{20, 60, 140}, [3]float64{90, 170, 245})
	band(aGold, [3]float64{140, 110, 30}, [3]float64{250, 220, 100})
	band(aPlush1, [3]float64{150, 60, 90}, [3]float64{250, 140, 170})
	band(aPlush2, [3]float64{60, 130, 80}, [3]float64{140, 230, 150})
	for y := range 16 {
		for x := range 256 {
			t.Pix[y*256+x] = byte(x)
		}
	}
	return t
}

// facer turns a local box (x towards the front, y across) round (ox, oy) so the front faces dir: 0 +x, 1 -x, 2 +y, 3 -y.
type facer struct {
	m      *smMesh
	ox, oy float64
	dir    int
}

func (f facer) box(lx0, lx1, ly0, ly1, z0, z1 float64, base int) {
	pt := func(lx, ly float64) (float64, float64) {
		switch f.dir {
		case 1:
			return f.ox - lx, f.oy - ly
		case 2:
			return f.ox - ly, f.oy + lx
		case 3:
			return f.ox + ly, f.oy - lx
		}
		return f.ox + lx, f.oy + ly
	}
	ax, ay := pt(lx0, ly0)
	bx, by := pt(lx1, ly1)
	f.m.box(min(ax, bx), max(ax, bx), min(ay, by), max(ay, by), z0, z1, base)
}

// cabinet is an upright arcade cabinet, 26 deep and 28 wide, its front facing dir, standing at (ox, oy) with its back at
// the origin's x.
func cabinet(m *smMesh, ox, oy float64, dir, body, screen, marquee int) {
	f := facer{m, ox, oy, dir}
	f.box(0, 26, -14, 14, 0, 30, body)      // the base
	f.box(26, 33, -12, 12, 28, 33, aBlack)  // the control panel
	f.box(31, 33, -9, -7, 33, 36, aSteel)   // joystick
	f.box(30.5, 34.5, -9, -5, 36, 40, aRed) // its ball
	f.box(31, 33, 2, 5, 33, 34, aYellow)    // buttons
	f.box(31, 33, 7, 10, 33, 34, aBlue)
	f.box(0, 22, -14, 14, 30, 66, body)      // the screen housing
	f.box(22, 23.5, -11, 11, 36, 62, screen) // the screen
	f.box(0, 24, -14, 14, 66, 76, marquee)   // the marquee
	m.piece()
}

// pinball is a pinball machine, 50 long and 28 wide, its front (the player's end) towards dir.
func pinball(m *smMesh, ox, oy float64, dir, field, back int) {
	f := facer{m, ox, oy, dir}
	for _, y := range []float64{-12, 12} { // legs
		f.box(2, 6, y-2, y+2, 0, 26, aSteel)
		f.box(44, 48, y-2, y+2, 0, 26, aSteel)
	}
	f.box(0, 50, -14, 14, 26, 31, aBlack)  // the cabinet
	f.box(8, 50, -12, 12, 31, 33, field)   // the playfield
	f.box(8, 50, -14, -12, 31, 36, aBlack) // rails
	f.box(8, 50, 12, 14, 31, 36, aBlack)
	f.box(14, 18, -4, 0, 33, 35, aYellow) // bumpers
	f.box(22, 26, 3, 7, 33, 35, aRed)
	f.box(30, 34, -6, -2, 33, 35, aWhite)
	f.box(0, 8, -14, 14, 31, 66, aBlack)   // the backbox
	f.box(8, 9.5, -12, 12, 38, 64, back)   // its artwork
	f.box(48, 50, -10, 10, 24, 28, aBlack) // the coin door
	m.piece()
}

// claw is a claw machine: a glass case of prizes over a red base with a claw on its rail.
func claw(m *smMesh, ox, oy float64, dir int) {
	f := facer{m, ox, oy, dir}
	f.box(0, 36, -18, 18, 0, 22, aRed)
	for _, p := range [][2]float64{{1, -17}, {1, 17}, {35, -17}, {35, 17}} {
		f.box(p[0]-1, p[0]+1, p[1]-1, p[1]+1, 22, 66, aSteel)
	}
	f.box(0, 36, -18, 18, 66, 74, aPurple)
	f.box(0, 36, -18, 18, 22, 24, aGlass)
	for i, p := range [][2]float64{{6, -10}, {14, 6}, {22, -6}, {10, 12}, {26, 8}, {20, -14}, {30, -2}} {
		base := aPlush1
		if i%2 == 1 {
			base = aPlush2
		}
		f.box(p[0]-4, p[0]+4, p[1]-4, p[1]+4, 24, 32, base)
	}
	f.box(14, 18, -2, 2, 50, 66, aSteel) // the claw
	f.box(10, 22, -4, 4, 46, 50, aSteel)
	m.piece()
}

// hockey is an air hockey table, 50 wide (x) and 90 long (y), at (ox, oy) its corner, 30 high.
func hockey(m *smMesh, x0, y0 float64) {
	for _, p := range [][2]float64{{4, 4}, {46, 4}, {4, 86}, {46, 86}} {
		m.box(x0+p[0]-2, x0+p[0]+2, y0+p[1]-2, y0+p[1]+2, 0, 26, aSteel)
	}
	m.box(x0, x0+50, y0, y0+90, 26, 30, aBlack)
	m.box(x0+3, x0+47, y0+3, y0+87, 30, 31, aRink)
	m.box(x0, x0+3, y0, y0+90, 30, 36, aWhite) // rails
	m.box(x0+47, x0+50, y0, y0+90, 30, 36, aWhite)
	m.box(x0, x0+50, y0, y0+3, 30, 36, aWhite)
	m.box(x0, x0+50, y0+87, y0+90, 30, 36, aWhite)
	m.box(x0+17, x0+33, y0, y0+3, 30, 34, aBlack) // the goals
	m.box(x0+17, x0+33, y0+87, y0+90, 30, 34, aBlack)
	m.box(x0+23, x0+27, y0+43, y0+47, 31, 33, aRed) // the puck
	m.box(x0+14, x0+20, y0+22, y0+28, 31, 36, aRed) // strikers
	m.box(x0+30, x0+36, y0+62, y0+68, 31, 36, aYellow)
	m.piece()
}

// kiosk is the prize counter: a wooden counter under a glass case of plush.
func kiosk(m *smMesh, ox, oy float64, dir int) {
	f := facer{m, ox, oy, dir}
	f.box(0, 26, -26, 26, 0, 30, aWood)
	f.box(0, 26, -26, 26, 30, 32, aBlack)
	f.box(0, 24, -24, 24, 32, 56, aGlass)
	for i := range 6 {
		y := -20 + 8*float64(i)
		base := []int{aPlush1, aPlush2, aYellow, aBlue, aRed, aPurple}[i]
		f.box(2, 12, y, y+6, 32, 40, base)
		f.box(14, 22, y, y+6, 32, 38, aGold)
	}
	m.piece()
}

type arcadeUpright struct {
	x, y float64
	body int
}

var arcadeUprights = []arcadeUpright{
	{-240, -170, aRed},
	{-240, -136, aBlue},
	{-240, -102, aPurple},
	{-240, -68, aBlack},
	{-240, -34, aYellow},
	{-240, 0, aBlue},
	{-240, 34, aRed},
	{-240, 68, aPurple},
	{-52, -52, aPurple},
	{-52, -18, aRed},
	{-52, 16, aBlue},
}

func arcadeModel() *mapkit.StudioModel {
	// house-local (x, y, z) to the world: N0 faces south, so local and world axes agree
	m := &smMesh{turn: func(p mapkit.V3) mapkit.V3 { return p }}
	for _, machine := range arcadeUprights {
		cabinet(m, machine.x, machine.y, 0, machine.body, aBlack, aBlack)
	}
	cabinet(m, cswX, cswY, 0, aPurple, aBlack, aBlack) // Cyber Soul Warriors (cybersoul.go)
	for i := range 4 {                                 // pinball down the east wall, backboxes to the wall
		pinball(m, 240, -172+34*float64(i), 1, []int{aField, aRink, aPlush1, aGold}[i], []int{aPinkScr, aOrangeScr, aCyanScr, aGreenScr}[i])
	}
	claw(m, 240, 28, 1)
	kiosk(m, 240, 90, 1)
	hockey(m, 60, -40)
	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{Name: "arcade.mdl", FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: arcadeTexture(), Parts: m.parts}
}

func writeArcadeModel(valve string) error {
	if err := writeCyberSoulPoster(valve); err != nil {
		return err
	}
	return arcadeModel().WriteMDL(filepath.Join(valve, "models", "justincon_2026", "arcade.mdl"))
}

// arcadeRoom builds the room in N0's basement (house-local coordinates; floor at bf).
func (g *gen) arcadeRoom() {
	k := houseKit{g, houseNamed("N0")}
	z := func(f float64) float64 { return bf + f }
	clip := func(x0, y0, x1, y1, z1 float64) { k.b(x0, y0, bf, x1, y1, z(z1), texClip, nil) }

	// the carpet, the neon sign, the high-score board
	k.b(-210, -200, z(0), 190, 120, z(1), texTunnelfloor, faces{sideTop: texArcCarpet}, &g.decor)
	k.s(texArcNeon, -240, -80, z(92), -238, 40, z(122), "e", &g.decor, texMetal)
	k.s(texArcScores, -120, 206, z(70), -60, 208, z(102), "s", &g.decor, texMetal)
	k.s(texArcPrizes, 238, 64, z(62), 240, 116, z(76), "w", &g.decor, texMetal)

	// the model, and the clip boxes round what is solid in it
	g.point("env_sprite", mapkit.Round(k.h.CX), mapkit.Round(k.h.CY), bf, "model", "models/justincon_2026/arcade.mdl",
		"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	clip(-240, -184, -206, 116, 76) // the west wall's cabinets, Cyber Soul Warriors last
	clip(-52, -66, -18, 30, 76)     // freestanding cabinet bank between the two playing lanes
	clip(190, -186, 240, -56, 76)   // the pinball machines
	clip(204, 10, 240, 46, 74)      // the claw machine
	clip(214, 64, 240, 116, 56)     // the prize counter
	clip(60, -40, 110, 50, 36)      // the air hockey table

	// Fitted art stays visible in the BSP previews and on the modeled machines in game.
	g.arcadeFaces(k)
	g.cyberSoul(k)

	// The switch controls steady coloured lights. Cabinet screens stay readable in the dark.
	g.roomSwitch(k, 56)
	for _, l := range []struct {
		x, y, f float64
		rgb     [3]int
	}{
		{-150, -60, 120, [3]int{255, 60, 200}},
		{40, -120, 120, [3]int{60, 220, 255}},
		{140, 20, 120, [3]int{150, 90, 255}},
		{-120, 120, 120, [3]int{255, 200, 80}},
	} {
		g.roomLight(k, l.x, l.y, z(l.f), l.rgb, 230)
	}
	k.light(-200, -20, z(100), [3]int{255, 60, 190}, 155)
	g.roomSound(k, 0, 0, z(50), "arcade", 5)
}
