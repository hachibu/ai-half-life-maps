package main

import (
	"math"
	"path/filepath"

	"halflifemaps/tools/mapkit"
)

// The band room's dressing is one studio model, like the snowmen and the street furniture (the map is near its leaf
// and clipnode limits, and a model costs neither): the drum kit, the synth wall and keyboard, the amps and PA, the mic,
// the guitars, the four band members, the stage truss, the sofa and the merch table. It is built in the east house's
// local coordinates (x along the stage's long wall, y towards the stairs, z up from the basement floor), turned to the
// world, and stands at the house's centre. Bands of the texture are plain colours with baked shading.

// Bands of the texture (8 shades each, dark to bright; band 0 is unused: palette index 0 is the model's transparent colour).
const (
	bBlack, bShell, bGold, bWood, bSkin1, bSkin2, bJeans = 8, 16, 24, 32, 40, 48, 56
	bRed, bTeal, bYellow, bPurple                        = 64, 72, 80, 88
	bHairD, bHairB, bHairP, bWhite, bGrille, bSteel      = 96, 104, 112, 120, 128, 136
	bCouch, bTable, bKnob, bKeyW, bLamp                  = 144, 152, 160, 168, 176
)

func bandTexture() mapkit.MDLTexture {
	t := mapkit.MDLTexture{Name: "bandstage.bmp", W: 256, H: 16, Pix: make([]byte, 256*16), Flags: mapkit.MDLFullbright}
	band := func(base int, dark, bright [3]float64) {
		for i := range 8 {
			k := float64(i) / 7
			for c := range 3 {
				t.Pal[base+i][c] = uint8(dark[c] + (bright[c]-dark[c])*k)
			}
		}
	}
	band(bBlack, [3]float64{8, 8, 10}, [3]float64{52, 52, 58})
	band(bShell, [3]float64{70, 10, 20}, [3]float64{210, 45, 60})
	band(bGold, [3]float64{110, 85, 25}, [3]float64{245, 215, 100})
	band(bWood, [3]float64{70, 32, 14}, [3]float64{190, 100, 48})
	band(bSkin1, [3]float64{120, 80, 60}, [3]float64{232, 182, 150})
	band(bSkin2, [3]float64{70, 44, 30}, [3]float64{160, 112, 80})
	band(bJeans, [3]float64{20, 30, 64}, [3]float64{70, 98, 160})
	band(bRed, [3]float64{100, 14, 28}, [3]float64{225, 55, 80})
	band(bTeal, [3]float64{12, 72, 80}, [3]float64{60, 195, 200})
	band(bYellow, [3]float64{110, 84, 14}, [3]float64{250, 215, 70})
	band(bPurple, [3]float64{54, 24, 94}, [3]float64{160, 100, 225})
	band(bHairD, [3]float64{10, 7, 6}, [3]float64{60, 42, 34})
	band(bHairB, [3]float64{80, 52, 22}, [3]float64{215, 160, 90})
	band(bHairP, [3]float64{110, 14, 90}, [3]float64{250, 100, 215})
	band(bWhite, [3]float64{130, 128, 124}, [3]float64{248, 246, 238})
	band(bGrille, [3]float64{20, 18, 16}, [3]float64{92, 82, 68})
	band(bSteel, [3]float64{60, 62, 70}, [3]float64{200, 204, 214})
	band(bCouch, [3]float64{80, 30, 16}, [3]float64{185, 80, 40})
	band(bTable, [3]float64{60, 40, 26}, [3]float64{150, 105, 70})
	band(bKnob, [3]float64{150, 148, 142}, [3]float64{245, 242, 232})
	band(bKeyW, [3]float64{170, 166, 156}, [3]float64{250, 248, 238})
	band(bLamp, [3]float64{200, 190, 150}, [3]float64{255, 250, 225})
	for y := range 16 {
		for x := range 256 {
			t.Pix[y*256+x] = byte(x)
		}
	}
	return t
}

// box is an axis-aligned box in material band base.
func (m *smMesh) box(x0, x1, y0, y1, z0, z1 float64, base int) {
	v := func(x, y, z float64) mapkit.V3 { return mapkit.V3{x, y, z} }
	quad := func(a, b, c, d, n mapkit.V3) {
		m.tri(a, b, c, n, base)
		m.tri(a, c, d, n, base)
	}
	quad(v(x0, y0, z0), v(x1, y0, z0), v(x1, y0, z1), v(x0, y0, z1), mapkit.V3{0, -1, 0})
	quad(v(x0, y1, z0), v(x1, y1, z0), v(x1, y1, z1), v(x0, y1, z1), mapkit.V3{0, 1, 0})
	quad(v(x0, y0, z0), v(x0, y1, z0), v(x0, y1, z1), v(x0, y0, z1), mapkit.V3{-1, 0, 0})
	quad(v(x1, y0, z0), v(x1, y1, z0), v(x1, y1, z1), v(x1, y0, z1), mapkit.V3{1, 0, 0})
	quad(v(x0, y0, z1), v(x1, y0, z1), v(x1, y1, z1), v(x0, y1, z1), mapkit.V3{0, 0, 1})
	quad(v(x0, y0, z0), v(x1, y0, z0), v(x1, y1, z0), v(x0, y1, z0), mapkit.V3{0, 0, -1})
}

// drum is an upright drum (or cymbal) centred at (cx, cy): its side in material side, its top (the head) in material head.
func (m *smMesh) drum(cx, cy, r, z0, z1 float64, side, head int) {
	const n = 12
	p := func(j int, z float64) mapkit.V3 {
		a := 2 * math.Pi * float64(j) / n
		return mapkit.V3{cx + r*math.Cos(a), cy + r*math.Sin(a), z}
	}
	top := mapkit.V3{cx, cy, z1}
	for j := range n {
		a, b, c, d := p(j, z0), p(j+1, z0), p(j+1, z1), p(j, z1)
		nm := mapkit.V3{math.Cos(2 * math.Pi * (float64(j) + 0.5) / n), math.Sin(2 * math.Pi * (float64(j) + 0.5) / n), 0}
		m.tri(a, b, c, nm, side)
		m.tri(a, c, d, nm, side)
		m.tri(d, c, top, mapkit.V3{0, 0, 1}, head)
	}
}

// kick is a bass drum lying on its side with its head towards +x.
func (m *smMesh) kick(x0, x1, cy, cz, r float64, side, head int) {
	const n = 12
	p := func(j int, x float64) mapkit.V3 {
		a := 2 * math.Pi * float64(j) / n
		return mapkit.V3{x, cy + r*math.Cos(a), cz + r*math.Sin(a)}
	}
	front, back := mapkit.V3{x1, cy, cz}, mapkit.V3{x0, cy, cz}
	for j := range n {
		a, b, c, d := p(j, x0), p(j+1, x0), p(j+1, x1), p(j, x1)
		mid := 2 * math.Pi * (float64(j) + 0.5) / n
		nm := mapkit.V3{0, math.Cos(mid), math.Sin(mid)}
		m.tri(a, b, c, nm, side)
		m.tri(a, c, d, nm, side)
		m.tri(d, c, front, mapkit.V3{1, 0, 0}, head)
		m.tri(a, b, back, mapkit.V3{-1, 0, 0}, side)
	}
}

// person is a blocky band member standing (or sitting) at (x, y) on the stage facing +x.
func (m *smMesh) person(x, y float64, shirt, skin, hair int, seated bool) {
	const z0 = bandStageZ
	dz := 0.0
	if seated {
		dz = -14
		m.box(x, x+14, y-8, y-1, z0+14, z0+22, bJeans) // thighs and calves
		m.box(x, x+14, y+1, y+8, z0+14, z0+22, bJeans)
		m.box(x+10, x+16, y-8, y-1, z0, z0+14, bJeans)
		m.box(x+10, x+16, y+1, y+8, z0, z0+14, bJeans)
	} else {
		m.box(x-3, x+3, y-8, y-1, z0, z0+30, bJeans)
		m.box(x-3, x+3, y+1, y+8, z0, z0+30, bJeans)
	}
	m.box(x-4, x+4, y-10, y+10, z0+30+dz, z0+58+dz, shirt)
	m.box(x-3, x+3, y-14, y-10, z0+32+dz, z0+58+dz, shirt) // arms
	m.box(x-3, x+3, y+10, y+14, z0+32+dz, z0+58+dz, shirt)
	m.box(x-3, x+3, y-14, y-10, z0+28+dz, z0+32+dz, skin) // hands
	m.box(x-3, x+3, y+10, y+14, z0+28+dz, z0+32+dz, skin)
	m.box(x-5, x+5, y-5, y+5, z0+58+dz, z0+70+dz, skin)
	m.box(x-6, x+5, y-6, y+6, z0+70+dz, z0+73+dz, hair)
	m.box(x-6, x-5, y-6, y+6, z0+58+dz, z0+70+dz, hair)
	m.piece()
}

func bandStageModel() *mapkit.StudioModel {
	// house-local (x, y, z) to the model's world offsets: the east house's front faces -x, so local x is world -y
	m := &smMesh{turn: func(p mapkit.V3) mapkit.V3 { return mapkit.V3{p[1], -p[0], p[2]} }}
	const sz = bandStageZ

	// the drum kit
	m.kick(-212, -186, -10, sz+14, 14, bShell, bWhite)
	m.drum(-200, -14, 7, sz+28, sz+36, bShell, bWhite) // rack toms
	m.drum(-200, 4, 7, sz+28, sz+36, bShell, bWhite)
	m.drum(-195, 19, 9, sz, sz+22, bShell, bWhite) // floor tom
	m.drum(-214, -26, 8, sz+20, sz+26, bBlack, bWhite)
	m.box(-215, -213, -27, -25, sz, sz+20, bSteel) // stands
	m.box(-224, -222, -41, -39, sz, sz+30, bSteel)
	m.drum(-223, -40, 6, sz+30, sz+31.5, bGold, bGold) // hi-hat
	m.box(-199, -197, 36, 38, sz, sz+52, bSteel)
	m.drum(-198, 37, 10, sz+52, sz+53.5, bGold, bGold) // crash
	m.box(-197, -195, -46, -44, sz, sz+46, bSteel)
	m.drum(-196, -45, 11, sz+46, sz+47.5, bGold, bGold) // ride
	m.box(-232, -218, -17, -3, sz, sz+16, bBlack)       // the stool
	m.piece()

	// the synth wall (wood cheeks, a panel, rows of knobs, patch cables) and the keyboard
	m.box(-236, -212, 50, 110, sz, sz+76, bBlack)
	m.box(-212, -210, 50, 54, sz, sz+76, bWood)
	m.box(-212, -210, 106, 110, sz, sz+76, bWood)
	for r := range 4 {
		zc := sz + 14 + 15*float64(r)
		m.box(-212, -210.5, 56, 104, zc-6, zc+6, bGrille)
		for c := range 6 {
			yc := 62 + 8*float64(c)
			m.box(-211, -208.5, yc-2, yc+2, zc-2, zc+2, bKnob)
		}
		m.box(-211, -209.5, 101, 103, zc-1, zc+1, bShell) // an LED
	}
	m.box(-209.5, -208.5, 64, 66, sz+14, sz+44, bRed) // patch cables
	m.box(-209.5, -208.5, 80, 82, sz+22, sz+60, bYellow)
	m.box(-209.5, -208.5, 92, 94, sz+10, sz+50, bTeal)
	m.box(-168, -140, 50, 110, sz+30, sz+38, bBlack) // the keyboard
	m.box(-166, -144, 52, 108, sz+38, sz+39, bKeyW)
	for i := range 14 {
		if i%7 != 0 && i%7 != 3 {
			y := 52 + 56*float64(i)/14
			m.box(-158, -145, y-1, y+1, sz+39, sz+40.5, bBlack)
		}
	}
	m.box(-160, -156, 56, 60, sz, sz+30, bSteel)
	m.box(-160, -156, 100, 104, sz, sz+30, bSteel)
	m.piece()

	// the amps, the monitors, the PA, the mic stand, the guitars
	m.box(-236, -212, -186, -150, sz, sz+40, bBlack)
	m.box(-212, -210.5, -183, -153, sz+3, sz+37, bGrille)
	m.box(-236, -218, -186, -150, sz+40, sz+52, bBlack)
	m.box(-218, -216.5, -183, -153, sz+43, sz+49, bGold)
	m.box(-236, -212, -146, -108, sz, sz+56, bBlack)
	m.box(-212, -210.5, -143, -111, sz+3, sz+53, bGrille)
	for _, y := range []float64{-60, 36} {
		m.box(-138, -124, y, y+16, sz, sz+10, bBlack)
		m.box(-124, -123, y+2, y+14, sz+1, sz+9, bGrille)
	}
	for _, y := range [][2]float64{{-196, -170}, {86, 112}} { // the PA
		m.box(-118, -92, y[0], y[1], 0, 70, bBlack)
		m.box(-92, -90.5, y[0]+3, y[1]-3, 38, 67, bGrille)
		m.box(-92, -90.5, y[0]+3, y[1]-3, 3, 33, bGrille)
	}
	m.box(-133, -131, -7, -5, sz, sz+52, bSteel) // mic stand
	m.box(-135, -129, -9, -3, sz+52, sz+58, bKnob)
	m.box(-141, -138, -18, -2, sz+24, sz+38, bWood) // the guitarist's guitar
	m.box(-141, -139, -42, -18, sz+36, sz+39, bBlack)
	m.box(-155, -152, -132, -118, sz+24, sz+38, bWood) // the bass
	m.box(-155, -153, -166, -132, sz+36, sz+39, bBlack)
	m.piece()

	// the band
	m.person(-146, -6, bRed, bSkin1, bHairD, false)
	m.person(-160, -120, bTeal, bSkin2, bHairD, false)
	m.person(-186, 78, bPurple, bSkin1, bHairP, false)
	m.person(-228, -10, bYellow, bSkin2, bHairB, true)

	// the stage truss and four lamps
	m.box(-144, -136, -196, 112, -34, -28, bSteel)
	for _, y := range []float64{-150, -70, 10, 90} {
		m.drum(-140, y, 7, -48, -34, bBlack, bLamp)
	}
	m.piece()

	// the sofa and the merch table
	m.box(130, 166, -130, -40, 0, 20, bCouch)
	m.box(160, 170, -130, -40, 0, 42, bCouch)
	m.box(130, 166, -134, -130, 0, 30, bCouch)
	m.box(130, 166, -40, -36, 0, 30, bCouch)
	m.box(80, 170, -200, -176, 28, 32, bTable)
	m.box(82, 90, -198, -178, 0, 28, bTable)
	m.box(160, 168, -198, -178, 0, 28, bTable)
	for i, s := range [][2]float64{{96, 110}, {118, 132}, {140, 154}} { // folded tees on the table
		shirt := []int{bRed, bTeal, bYellow}[i]
		m.box(s[0], s[1], -194, -182, 32, 35, shirt)
	}
	m.piece()

	zero := []mapkit.V3{{}, {}}
	return &mapkit.StudioModel{Name: "bandstage.mdl", FPS: 1, Frames: 2, Bones: [][]mapkit.V3{zero}, Tex: bandTexture(), Parts: m.parts}
}

func writeBandModel(valve string) error {
	return bandStageModel().WriteMDL(filepath.Join(valve, "models", "justincon_2026", "bandstage.mdl"))
}
