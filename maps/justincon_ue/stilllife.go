package main

import (
	"math"
	"path/filepath"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
)

// One non-solid mesh per home. The solid desks, benches, counters and sofas
// below it keep their old hulls. Local origin is in free space over the floor.
func houseModelPath(h layout.House) string { return snowDir + "/life_" + h.Name + ".mdl" }

func writeHomes(valve string) error {
	for _, lot := range layout.Houses {
		h := homes[lot.Name]
		m := newProp(frontFacing(lot))
		m.housekeeping(h.material)
		m.piece()
		h.furnish(m)
		m.piece()
		// Lighting comes from the local lightmap. Don't give props the
		// stage instruments' self-illumination during a blackout.
		mat := bandTexture()
		mat.Flags = 0
		mat.Name = "stilllife.bmp"
		mdl := &mapkit.StudioModel{
			Name: filepath.Base(houseModelPath(lot)), FPS: 1, Frames: 2,
			Bones: [][]mapkit.V3{{{0, 0, -36}, {0, 0, -36}}}, Tex: mat, Parts: m.parts,
		}
		if err := mdl.WriteMDL(filepath.Join(valve, houseModelPath(lot))); err != nil {
			return err
		}
	}
	return nil
}

// A turned lampshade with a wider hem, two cushions, a tap over the inset
// basin and a mug someone abandoned at the dining bench.
func (m *smMesh) housekeeping(accent int) {
	m.drum(-219, -9, 8, 0, 3, bBlack, bGrille)
	m.sbox(-220, -218, -10, -8, 3, 59, bGold)
	point := func(i int, r, z float64) mapkit.V3 {
		a := math.Pi * float64(i) / 5
		return mapkit.V3{-219 + r*math.Cos(a), -9 + r*math.Sin(a), z}
	}
	for i := range 10 {
		p, q := point(i, 15, 50), point(i+1, 15, 50)
		n := p.Add(q).Mul(0.5).Sub(mapkit.V3{-219, -9, 45}).Unit()
		m.quad(p, q, point(i+1, 9, 72), point(i, 9, 72), n, bLamp)
		m.quad(p, q, point(i+1, 15, 52), point(i, 15, 52), n, accent)
	}
	for i, y := range []float64{-137, -56} {
		mat := []int{accent, bLamp}[i]
		m.sbox(-228, -219, y, y+20, 16, 36, mat)
		m.sbox(-219, -218, y+8, y+12, 23, 28, bGrille)
	}
	m.sbox(233, 236, -56, -53, 37, 51, bSteel)
	m.sbox(221, 236, -56, -53, 51, 54, bSteel)
	m.sbox(221, 224, -56, -53, 48, 51, bSteel)
	m.drum(102, -95, 4, 30, 39, accent, bHairD)
	m.sbox(105, 109, -96, -94, 32, 37, accent)
	m.sbox(117, 142, -100, -80, 30, 31, bKeyW)
	m.sbox(131, 139, -101, -98, 31, 32, bBlack)
}

func coinClub(m *smMesh) {
	// Two-player fight stick with red and yellow ball tops.
	m.sbox(-142, -106, -111, -69, 16, 22, bBlack)
	m.sbox(-142, -105, -111, -69, 22, 24, bPurple)
	for i, y := range []float64{-102, -81} {
		accent := []int{bRed, bYellow}[i]
		m.sbox(-132, -130, y-1, y+1, 24, 32, bSteel)
		m.sbox(-134, -128, y-3, y+3, 32, 37, accent)
		for j := range 3 {
			a := y - 6 + float64(j)*6
			m.sbox(-119, -114, a, a+4, 24, 26, accent)
		}
	}
	m.drum(-125, -90, 2, 24, 29, bSteel, bKnob)
}

func stargazer(m *smMesh) {
	// Brass telescope on folding legs, tilted up at the window.
	c := mapkit.V3{-123, -89, 42}
	for _, p := range []mapkit.V3{{-145, -108, 16}, {-114, -68, 16}, {-98, -106, 16}} {
		m.rod(p, c, 2.6, bWood)
	}
	m.rod(mapkit.V3{-94, -102, 31}, mapkit.V3{-155, -76, 58}, 8, bGold)
	m.rod(mapkit.V3{-145, -80, 54}, mapkit.V3{-160, -74, 60}, 12, bJeans)
	m.rod(mapkit.V3{-100, -99, 34}, mapkit.V3{-89, -104, 29}, 5, bBlack)
	m.drum(-107, -77, 6, 16, 18, bSteel, bJeans)
}

func hostDesk(m *smMesh) {
	// The host has run out of switch ports and is daisy-chaining hubs.
	for i := range 3 {
		z := 16 + float64(i)*6
		m.sbox(-143, -116, -108, -75, z, z+5, bGrille)
		m.sbox(-140, -119, -104, -80, z+5, z+6, bSteel)
		for j := range 5 {
			y := -103 + 5*float64(j)
			m.sbox(-116, -115, y, y+2, z+2, z+4, []int{bTeal, bYellow, bRed}[(i+j)%3])
		}
	}
	m.rod(mapkit.V3{-116, -106, 30}, mapkit.V3{-103, -106, 19}, 1.8, bYellow)
	m.rod(mapkit.V3{-103, -106, 19}, mapkit.V3{-103, -74, 19}, 1.8, bYellow)
	m.rod(mapkit.V3{-103, -74, 19}, mapkit.V3{-115, -78, 24}, 1.8, bYellow)
	for _, y := range []float64{-96, -80} {
		m.drum(141, y, 3, 30, 40, bRed, bSteel)
	}
}

func glassGarden(m *smMesh) {
	for i, x := range []float64{-137, -117, -109} {
		y := []float64{-85, -101, -78}[i]
		m.drum(x, y, 7, 16, 28, bCouch, bHairD)
		for j := range 5 {
			a := float64(j) * 2 * math.Pi / 5
			m.rod(mapkit.V3{x, y, 27}, mapkit.V3{x + 11*math.Cos(a), y + 11*math.Sin(a), 35 + float64(i)*4}, 3.5, bTeal)
		}
		m.sbox(x-2, x+2, y-2, y+2, 28, 48, bTeal)
		m.sbox(x-3, x+3, y-3, y+3, 48, 53, []int{bHairP, bYellow, bRed}[i])
	}
}

func flightClub(m *smMesh) {
	// A hand-built model of the jump plane on a wire display stand.
	m.drum(-122, -90, 10, 16, 18, bGrille, bBlack)
	m.sbox(-123, -121, -91, -89, 18, 36, bSteel)
	m.sbox(-150, -96, -94, -86, 36, 43, bWhite)
	m.sbox(-134, -123, -123, -57, 36, 38, bSteel)
	m.sbox(-104, -97, -102, -78, 39, 41, bWhite)
	m.sbox(-102, -97, -91, -89, 43, 53, bRed)
	m.sbox(-151, -141, -94, -86, 41, 45, bJeans)
	for _, y := range []float64{-111, -69} {
		m.sbox(-139, -132, y-3, y+3, 34, 41, bRed)
		m.rod(mapkit.V3{-140, y - 6, 32}, mapkit.V3{-140, y + 6, 43}, 2, bBlack)
	}
	for j := range 6 {
		x := -138 + float64(j)*6
		m.sbox(x, x+3, -95, -94, 39, 42, bBlack)
	}
}

func photoLab(m *smMesh) {
	m.sbox(-137, -120, -104, -76, 16, 36, bBlack)
	m.sbox(-137, -120, -104, -76, 32, 36, bSteel)
	m.sbox(-130, -121, -97, -83, 36, 41, bGrille)
	m.kick(-120, -109, -90, 26, 9, bGrille, bSteel)
	m.kick(-109, -106, -90, 26, 7, bBlack, bJeans)
	m.sbox(-140, -138, -108, -72, 16, 17, bKeyW)
	m.rod(mapkit.V3{-234, 0, 83}, mapkit.V3{-234, 104, 94}, 1, bBlack)
	for i := range 4 {
		y := float64(7 + i*23)
		z := 84 + float64(i)*2.5
		m.sbox(-235, -233, y, y+18, z-22, z, bWhite)
		m.sbox(-233, -232, y+2, y+16, z-17, z-2, []int{bJeans, bTeal, bPurple, bRed}[i])
		m.sbox(-234, -231, y+7, y+10, z-4, z+5, bWood)
	}
}

func cookieSwap(m *smMesh) {
	// An icing-covered gingerbread house on a tray.
	m.sbox(-146, -98, -110, -70, 16, 18, bSteel)
	m.sbox(-137, -110, -104, -76, 18, 37, bCouch)
	for _, d := range []float64{-1, 1} {
		a, b := mapkit.V3{-141, -90, 51}, mapkit.V3{-106, -90, 51}
		p, q := mapkit.V3{-141, -90 + d*19, 34}, mapkit.V3{-106, -90 + d*19, 34}
		m.quad(a, b, q, p, mapkit.V3{0, d, 1}.Unit(), bWhite)
		m.rod(b, q, 3, bRed)
	}
	m.tri(mapkit.V3{-110, -104, 37}, mapkit.V3{-110, -76, 37}, mapkit.V3{-110, -90, 50}, mapkit.V3{1, 0, 0}, bWood)
	m.sbox(-110, -108, -94, -86, 18, 33, bRed)
	for _, y := range []float64{-100, -80} {
		m.sbox(-110, -108, y-2, y+2, 26, 33, bYellow)
	}
	m.sbox(-133, -128, -86, -80, 40, 53, bCouch)
	m.sbox(-134, -127, -87, -79, 52, 55, bWhite)
}

func homeIce(m *smMesh) {
	// Table hockey, down by one, goalie pulled.
	m.sbox(-150, -94, -115, -65, 16, 19, bJeans)
	m.sbox(-147, -97, -112, -68, 19, 20, bWhite)
	m.sbox(-147, -97, -91, -89, 20, 20.5, bRed)
	for i, p := range [][2]float64{{-114, -99}, {-134, -103}, {-110, -74}, {-131, -77}, {-125, -109}} {
		mat := bJeans
		if i%4 < 2 {
			mat = bRed
		}
		m.sbox(p[0]-2, p[0]+2, p[1]-2, p[1]+2, 20, 27, mat)
		m.sbox(p[0]-1, p[0]+1, p[1]-1, p[1]+1, 27, 30, bLamp)
	}
	m.drum(-113, -85, 1.7, 20, 21, bBlack, bBlack)
	for _, x := range []float64{-235, -228} {
		m.rod(mapkit.V3{x, 69, 3}, mapkit.V3{x, 42, 99}, 4, bTable)
		m.rod(mapkit.V3{x, 69, 3}, mapkit.V3{x, 84, 3}, 5, bBlack)
	}
}

func soundCheck(m *smMesh) {
	m.sbox(-144, -101, -112, -68, 16, 22, bTable)
	m.sbox(-143, -102, -111, -69, 22, 23, bGrille)
	m.drum(-124, -92, 16, 23, 25, bBlack, bBlack)
	m.drum(-124, -92, 5, 25, 26, bYellow, bRed)
	m.rod(mapkit.V3{-139, -73, 28}, mapkit.V3{-118, -80, 28}, 1.7, bSteel)
	m.drum(-139, -73, 3, 23, 30, bSteel, bGrille)
	for i := range 6 {
		y := float64(-104 + 5*i)
		m.sbox(116, 137, y, y+4, 31, 32, bBlack)
		m.sbox(118, 125, y, y+4, 32, 33, []int{bYellow, bRed, bTeal}[i%3])
	}
}
