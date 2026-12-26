package main

import (
	"fmt"
	"math"
	"path/filepath"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Period houses: every house is a Tudor (half-timbered stucco, a steep timbered cross-gable, a bay) or a Colonial
// (brick or lap siding, a columned portico with a pediment and carved sunburst), instead of a plain tract house. The look
// is textures and studio models, which cost no leafs (the map has few left); the brick foundations replace the
// concrete band the houses had.

const (
	texTudor           = "TUDOR_WALL"
	texTudorBase       = "TUDOR_BRICK"
	gablePaneHalfWidth = 20.0
	gablePaneHeight    = 22.0
	tudorGableSill     = roof + 7
	tudorTallGableSill = roof + 9
)

// houseStyle is each house's style: true for Tudor, false for Colonial.
var houseStyle = map[string]bool{
	"N0": true, "N1": false, "N2": false, "N3": true,
	"S0": false, "S1": true, "S2": false, "S3": true, "E": false,
}

func isTudor(h layout.House) bool { return houseStyle[h.Name] }

// sideTex is the texture of house h's side and back walls: timbered stucco, or its siding.
func sideTex(h layout.House) string {
	if isTudor(h) {
		return texTudor
	}
	return h.Siding
}

// tudorWall is cream stucco in a dark oak frame: posts every 64 units, rails every 64, a diagonal brace in each
// panel (the two directions alternate), the stucco lightly mottled.
func tudorWall() *paint.Canvas {
	r := tx.Seeded("tudor wall")
	mott := tx.TileNoise(r, 128, 128, 6, 6, 3)
	grain := tx.TileNoise(r, 128, 128, 2, 24, 2)
	oak := paint.Col{52, 36, 26}
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		px, py := x%64, y%64
		panel := (x/64 + y/64) % 2
		inFrame := px < 7 || py < 7
		d := px
		if panel == 1 {
			d = 63 - px
		}
		brace := math.Abs(float64(d-py)) < 3.2 && px > 6 && py > 6
		if inFrame || brace {
			shade := 0.8 + 0.5*grain.At(x, y)
			c := oak.Scale(shade)
			if px == 6 || py == 6 || px == 0 && inFrame { // a lit edge on the beams' inner side
				c = c.Scale(1.25)
			}
			return c
		}
		c := tx.Mix(paint.Col{206, 192, 160}, paint.Col{236, 226, 198}, 0.3+0.7*mott.At(x, y))
		if px < 10 || py < 10 { // shadow beside the beams
			c = c.Scale(0.86)
		}
		return c
	})
}

// ---------------------------------------------------------------- models (model space: -y is out of the wall)

// beam is a timber from (x0, z0) to (x1, z1) on the plane y, w thick.
func (m *smMesh) beam(x0, z0, x1, z1, y, w float64) {
	m.rod(mapkit.V3{x0, y, z0}, mapkit.V3{x1, y, z1}, w, sbWood)
}

// tudorGable is a steep timbered gable with its foot at zb, hw half-wide and zt at the apex: cream stucco between
// oak rafters, a tie beam, a king post, braces and a diamond-paned window, over slate slopes back to the wall.
func tudorGable(zb, zt, hw float64) func(m *smMesh) {
	return func(m *smMesh) {
		front := mapkit.V3{0, -1, 0}
		const depth = 60.0
		// Build the stucco around the glass opening, including its sloped shoulders.
		const ww = gablePaneHalfWidth
		z0, z1 := zb+7, zb+7+gablePaneHeight
		at := func(x, z float64) mapkit.V3 { return mapkit.V3{x, -7, z} }
		width := func(z float64) float64 { return hw * (zt - z) / (zt - zb) }
		m.quad(at(-hw, zb), at(hw, zb), at(width(z0), z0), at(-width(z0), z0), front, sbCream)
		m.quad(at(-width(z0), z0), at(-ww, z0), at(-ww, z1), at(-width(z1), z1), front, sbCream)
		m.quad(at(ww, z0), at(width(z0), z0), at(width(z1), z1), at(ww, z1), front, sbCream)
		m.tri(at(-width(z1), z1), at(width(z1), z1), at(0, zt), front, sbCream)
		// slate slopes back to the wall, with a rafter board along each edge
		for _, s := range []float64{-1, 1} {
			n := mapkit.V3{s * (zt - zb), 0, hw}.Unit()
			m.quad(mapkit.V3{s * hw, -7, zb}, mapkit.V3{s * hw, depth, zb}, mapkit.V3{0, depth, zt}, mapkit.V3{0, -7, zt}, n, sbGrey)
			m.beam(s*hw, zb, 0, zt, -9, 6)
			m.beam(s*(hw-14), zb, 0, zt-24, -9, 4)
		}
		m.sbox(-hw-4, hw+4, -10, -4, zb-4, zb+2, sbWood) // the sill beam
		tie := zb + (zt-zb)*0.36
		m.sbox(-hw*0.62, hw*0.62, -9.5, -6.5, tie-3, tie+3, sbWood) // the tie beam
		m.sbox(-3, 3, -9.5, -6.5, z1+3, zt-6, sbWood)               // the king post
		m.beam(-hw*0.62, tie, -hw+6, zb+4, -8.5, 4)                 // braces down to the sill
		m.beam(hw*0.62, tie, hw-6, zb+4, -8.5, 4)
		m.beam(-hw*0.3, tie+3, 0, zt-30, -8.5, 3.5) // and up to the king post
		m.beam(hw*0.3, tie+3, 0, zt-30, -8.5, 3.5)
		// Two diamonds of slender lead came. The glass itself is a breakable brush.
		for _, mid := range []float64{-ww / 2, ww / 2} {
			m.beam(mid-ww/2, (z0+z1)/2, mid, z1, -8.8, 1.4)
			m.beam(mid, z1, mid+ww/2, (z0+z1)/2, -8.8, 1.4)
			m.beam(mid-ww/2, (z0+z1)/2, mid, z0, -8.8, 1.4)
			m.beam(mid, z0, mid+ww/2, (z0+z1)/2, -8.8, 1.4)
		}
		m.sbox(-ww-3, ww+3, -10, -8, z1, z1+3, sbWood)
		m.sbox(-ww-3, ww+3, -10, -8, z0-3, z0, sbWood)
		m.sbox(-ww-3, -ww, -10, -8, z0, z1, sbWood)
		m.sbox(ww, ww+3, -10, -8, z0, z1, sbWood)
	}
}

// colonialPortico is a pedimented portico over the front door: four square-section columns with bases and capitals
// (two at the porch posts, two at the wall), an entablature with a dentil row, a slate pediment with a carved sunburst
// in its tympanum. zb is the porch roof's top and the pediment's foot.
func colonialPortico(zb, rise float64) func(m *smMesh) {
	return func(m *smMesh) {
		const hw, out = 76.0, 52.0
		front := mapkit.V3{0, -1, 0}
		for _, x := range []float64{-61, 61} {
			m.sbox(x-6.5, x+6.5, -out+4, -out+17, 8, 13, sbWhite) // base
			m.sbox(x-4.5, x+4.5, -out+6, -out+15, 13, 112, sbWhite)
			m.sbox(x-4.5, x-3.5, -out+5.5, -out+6, 13, 112, sbGrey) // a fluting line each side
			m.sbox(x+3.5, x+4.5, -out+5.5, -out+6, 13, 112, sbGrey)
			m.sbox(x-8, x+8, -out+2, -out+19, 112, 119, sbWhite) // capital
		}
		for _, x := range []float64{-50, 50} { // pilasters at the door
			m.sbox(x-3, x+3, -3, 0, 12, 116, sbWhite)
		}
		m.sbox(-hw, hw, -out, -out+4, zb, zb+7, sbWhite) // the entablature
		for x := -hw + 4; x < hw-3; x += 9 {             // dentils
			m.sbox(x, x+4.5, -out-1.5, -out, zb+1, zb+5, sbCream)
		}
		z0 := zb + 7
		m.tri(mapkit.V3{-hw, -out, z0}, mapkit.V3{hw, -out, z0}, mapkit.V3{0, -out, z0 + rise}, front, sbWhite)
		k := math.Sqrt(1 + (rise/hw)*(rise/hw))
		s := rise / hw
		in := hw - (6+6*k)/s
		m.tri(mapkit.V3{-in, -out - 0.8, z0 + 6}, mapkit.V3{in, -out - 0.8, z0 + 6}, mapkit.V3{0, -out - 0.8, z0 + rise - 6*k}, front, sbCream)
		m.fanRelief(-out-1.6, z0+7, math.Min(15, rise*0.4))
		for _, sg := range []float64{-1, 1} { // slate slopes back to the wall
			n := mapkit.V3{sg * rise, 0, hw}.Unit()
			m.quad(mapkit.V3{sg * hw, -out, z0}, mapkit.V3{sg * hw, -2, z0}, mapkit.V3{0, -2, z0 + rise}, mapkit.V3{0, -out, z0 + rise}, n, sbGrey)
		}
	}
}

func periodKey(h layout.House) string {
	k := "co"
	if isTudor(h) {
		k = "tu"
	}
	if h.TwoStory {
		k += "2"
	}
	return k
}

func periodBuild(key string) func(m *smMesh) {
	switch key {
	case "tu":
		return func(m *smMesh) { tudorGable(144, 236, 78)(m); m.piece(); buildBay(m) }
	case "tu2":
		return func(m *smMesh) { tudorGable(146, 226, 70)(m); m.piece(); buildBay(m) }
	case "co":
		return colonialPortico(124, 34)
	default:
		return colonialPortico(124, 34)
	}
}

// appendStatic joins meshes which share a palette and stationary bone.
// Vertices are relative to the target origin. All inputs are newly built.
func appendStatic(dst, src *mapkit.StudioModel, offset mapkit.V3) {
	for _, part := range src.Parts {
		for _, strip := range part {
			for i := range strip {
				strip[i].Pos = strip[i].Pos.Add(offset)
			}
		}
		dst.Parts = append(dst.Parts, part)
	}
}

func facadePath(h layout.House) string { return fmt.Sprintf("%s/porch_%s.mdl", snowDir, h.Name) }

// One instance per address carries the porch, its mailbox and all narrow
// mullions. These pieces cost neither separate packet entries nor BSP leafs.
func (g *gen) writeFacades(valve string) error {
	for _, h := range layout.Houses {
		facing := frontFacing(h)
		file := facadePath(h)
		model := suburbModel(filepath.Base(file), facing, periodBuild(periodKey(h)))
		px, py := layout.L2W(h, 0, -224)
		x, y := layout.L2W(h, 118, -340)
		appendStatic(model, suburbModel("mail", facing, buildMailbox), mapkit.V3{x - px, y - py, 0})
		trim := suburbModel("sash", "s", func(m *smMesh) {
			for _, b := range g.sashes[h.Name] {
				lo, hi := mapkit.BrushBBox(b)
				m.sbox(lo[0]-px, hi[0]-px, lo[1]-py, hi[1]-py, lo[2], hi[2], sbCream)
			}
		})
		appendStatic(model, trim, mapkit.V3{})
		if err := model.WriteMDL(filepath.Join(valve, file)); err != nil {
			return err
		}
	}
	return nil
}

// buildPeriod places each house's gable or portico.
func (g *gen) buildPeriod() {
	for _, h := range layout.Houses {
		if _, ok := houseStyle[h.Name]; !ok {
			continue
		}
		x, y := layout.L2W(h, 0, -224)
		g.point("env_sprite", x, y, 0, "model", facadePath(h),
			"spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	}
}

func init() {
	register(feature{
		name: "period houses",
		textures: func(add func(string, tx.Draw)) {
			add(texTudor, tudorWall)
			add(texTudorBase, tx.Bricks("tudorbase", paint.Col{96, 84, 76}, paint.Col{150, 134, 120}, paint.Col{176, 170, 158}))
		},

		build: (*gen).buildPeriod,
		views: []mapkit.View{
			view("tudorBayIn", -210, -720, 62, -242, -1035, 55),
			view("tudorBayOut", -230, -977, 68, -221, -635, 62),
			view("arcadeHouseBay", -1315, 765, 66, -1320, 965, 56),
			view("tudorFront", -1152, 640, 150, -1152, 840, 140),
			view("colonialFront", -384, 640, 100, -384, 840, 90),
			view("tudorTall", -384, -600, 150, -384, -840, 160),
			view("colonialSiding", 384, 640, 100, 384, 840, 90),
			view("tudorSide", -1700, 900, 90, -1408, 1050, 80),
		},
	})
}
