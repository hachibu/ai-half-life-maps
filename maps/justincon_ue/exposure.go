package main

import (
	"path/filepath"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// A dark slide at the back of either two-storey house develops on the
// emergency circuit. The exits never depend on the current light state.
const (
	labX      = -1680
	labY      = -992
	labZ      = -1248
	labFilm   = "UE_FILM"
	labSlide  = "UE_SLIDE"
	labPrint  = "UE_PRINT"
	labEdge   = "UE_REEL"
	labReturn = "UE_LEAVE_"
	labSign   = "UE_EXPOSE"
	labModel  = snowDir + "/exhibit.mdl"
)

var laboratories = [...]struct {
	id, place string
	side      float64
}{{"N1", "NORTH YARD", 1}, {"S1", "SOUTH YARD", -1}}

func (g *gen) exposure() {
	const x0, x1, y0, y1, z, t = labX - 224, labX + 224, labY - 192, labY + 192, labZ, labZ + 224
	g.w = append(g.w,
		g.box(x0-16, y0-16, z-16, x1+16, y1+16, z, "sky", mapkit.Sides{Top: mapkit.T(texVideoCarpet)}),
		g.box(x0-16, y0-16, t, x1+16, y1+16, t+16, "sky", mapkit.Sides{Bottom: mapkit.T(texHallceil)}),
		g.box(x0-16, y0, z, x0, y1, t, "sky", mapkit.Sides{E: mapkit.T(texHallwall)}),
		g.box(x1, y0, z, x1+16, y1, t, "sky", mapkit.Sides{W: mapkit.T(texHallwall)}),
		g.box(x0-16, y0-16, z, x1+16, y0, t, "sky", mapkit.Sides{N: mapkit.T(texHallwall)}),
		g.box(x0-16, y1, z, x1+16, y1+16, t, "sky", mapkit.Sides{S: mapkit.T(texHallwall)}),
		g.box(labX-78, labY-40, z, labX+78, labY+40, z+45, texRewindBlue, mapkit.Sides{Top: mapkit.T(texRoofsnow)}),
	)
	g.decor = append(g.decor,
		g.sign("+0"+labPrint, x0+32, y1-4, z+16, x1-32, y1, z+208, "s"),
		g.sign(labSign, x0+48, y0, z+61, x1-48, y0+5, z+157, "n"),
		g.sign(labEdge, labX-78, labY-43, z+4, labX+78, labY-40, z+43, "s"),
		g.sign(labEdge, labX-78, labY+40, z+4, labX+78, labY+43, z+43, "n"),
	)
	for _, x := range []float64{labX - 122, labX + 122} {
		g.light(x, y1-86, z+105, [3]int{190, 229, 255}, 193)
		g.light(x, y0+80, z+138, [3]int{255, 120, 87}, 133)
	}
	g.light(labX, labY, z+128, [3]int{255, 224, 182}, 144)
	g.point("env_sprite", labX, labY, z+45, "model", labModel, "rendermode", 0, "renderamt", 255, "spawnflags", 1, "framerate", 1)
	for _, s := range laboratories {
		g.filmPad(s.id, s.side)
	}
}

func (g *gen) filmPad(id string, side float64) {
	k := houseKit{g, houseNamed(id)}
	k.fitTop(124, 126, 0, 196, 198, 1, labFilm+id)
	k.s("+0"+labSlide, 164, 203, 42, 236, 208, 93, "s", &g.scratch, texMetal)
	g.bent("func_wall", g.takeScratch(), "targetname", backupStatus)
	x, y := k.world(160, 160)
	g.light(x, y, 82, [3]int{121, 182, 255}, 103)
	in, out := "ue_lab_"+id, "ue_yard_"+id
	g.bent("trigger_teleport", []string{g.box(x-20, y-20, 1, x+20, y+20, 69, "AAATRIGGER")}, "target", in, "master", backupMaster)
	yy := labY - side*112
	g.point("info_teleport_destination", labX-144, yy, labZ, "targetname", in, "angles", "0 25 0")
	const exitX = labX + 128
	g.decor = append(g.decor,
		g.sign(labReturn+id, labX+219, yy-63, labZ+34, labX+224, yy+63, labZ+103, "w"),
		g.box(exitX-38, yy-38, labZ, exitX+38, yy+38, labZ+1, texTelepad))
	g.bent("trigger_teleport", []string{g.box(exitX-30, yy-30, labZ+1, exitX+30, yy+30, labZ+72, "AAATRIGGER")}, "target", out)
	g.point("info_teleport_destination", -384, side*1360, 0, "targetname", out, "angles", "0 0 0")
}

func filmCard(w, h int, small, big string, ink col) *paint.Canvas {
	im := paint.NewCanvas(w, h, col{21, 23, 39})
	for x := 6.0; x < float64(w)-10; x += 16 {
		im.Rect(x, 5, x+7, 11, ink)
		im.Rect(x, float64(h-12), x+7, float64(h-6), ink)
	}
	mid := float64(w) / 2
	im.Text(mid, float64(h)*0.35, small, col{241, 224, 190}, tx.Bold(float64(h)/6), "mm")
	im.Text(mid, float64(h)*0.64, big, ink, tx.Bold(float64(h)/4), "mm")
	return im
}

func filmArt(add func(string, tx.Draw)) {
	gold, teal := col{255, 182, 91}, col{113, 248, 238}
	frame := func() *paint.Canvas {
		im := paint.NewCanvas(160, 160, col{17, 23, 40})
		for a := 6.0; a < 160; a += 16 {
			for _, u := range []float64{6, 145} {
				im.Rect(u, a, u+8, a+7, gold)
			}
		}
		im.RectOutline(23, 8, 137, 152, gold, 2)
		im.Text(80, 80, "33", gold, tx.Bold(80), "mm")
		return im
	}
	add(labFilm+"N1", frame)
	add(labFilm+"S1", func() *paint.Canvas { return frame().Rotate90().Rotate90() })
	add(labEdge, func() *paint.Canvas { return filmCard(256, 64, "NEIMAN ROAD", "MODEL   NO. 33", gold) })
	add(labSign, func() *paint.Canvas { return filmCard(512, 144, "JUSTINCON PHOTO LAB", "THE 33rd EXPOSURE", gold) })
	for _, s := range laboratories {
		add(labReturn+s.id, func() *paint.Canvas { return filmCard(256, 128, "EXIT  /  ALWAYS ON", s.place, teal) })
	}
	for i, c := range "01AB" {
		add("+"+string(c)+labSlide, func() *paint.Canvas {
			if i < 2 {
				return filmCard(256, 144, "UNDEREXPOSED", "LIGHTS OUT", gold)
			}
			return filmCard(256, 144, "STEP ON FRAME", "33   /   OPEN", teal)
		})
		add(anim(i, labPrint), exposureMural(i))
	}
}

// The model is deliberately non-solid. The pedestal below it supplies one
// predictable hull, so miniature roofs can never catch a player.
func exhibit(valve string) error {
	m := newProp("s")
	m.sbox(-78, 78, -16, 16, 0, 1, bGrille)
	for i := range 10 {
		x := float64(-73 + i*15)
		m.sbox(x, x+8, -1, 1, 1, 1.5, bYellow)
	}
	m.sbox(-16, 16, -9, 9, 1, 2, bJeans)
	for j, y := range []float64{-29, 29} {
		for i := range 4 {
			x := float64(i*35 - 53)
			z := 12.0
			if i == 1 {
				z = 20
			}
			tint := []int{bRed, bTeal, bJeans, bYellow, bWood, bHairP, bWhite, bRed}[j*4+i]
			m.sbox(x-10, x+10, y-8, y+8, 0, z, tint)
			m.sbox(x-11, x+11, y-9, y+9, z, z+2, bWhite)
			for _, u := range []float64{x - 7, x + 4} {
				m.sbox(u, u+3, y-8.5, y+8.5, 5, 9, bLamp)
			}
			m.sbox(x+3, x+6, y-5, y-1, z+2, z+6, bTable)
		}
	}
	m.sbox(62, 75, -12, 12, 1, 14, bTeal)
	for _, x := range []float64{35, 42} {
		m.sbox(x, x+1, 5, 6, 1, 29, bSteel)
	}
	m.sbox(33, 45, 2, 10, 25, 34, bRed)
	m.sbox(32, 46, 1, 11, 34, 36, bWhite)
	m.piece()
	model := &mapkit.StudioModel{Name: filepath.Base(labModel), FPS: 1, Frames: 2, Bones: [][]mapkit.V3{{{}, {}}}, Tex: bandTexture(), Parts: m.parts}
	return model.WriteMDL(filepath.Join(valve, labModel))
}

func init() {
	register(feature{
		name: "frame 33", build: (*gen).exposure, textures: filmArt, models: exhibit,
		views: []mapkit.View{
			view("contactSheet", labX, labY-151, labZ+79, labX, labY+165, labZ+94),
			view("nightLab", labX-117, labY+98, labZ+86, labX+95, labY-65, labZ+64),
			view("modelTown", labX-54, labY-114, labZ+109, labX, labY, labZ+46),
			homeView(houseNamed("N1"), "film", 135, 64, 61, 185, 199, 48),
			homeView(houseNamed("S1"), "film", 135, 64, 61, 185, 199, 48),
		},
	})
}
