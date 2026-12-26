package main

import (
	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Small domestic stories follow the address, even on rotated lots. All the
// new names on the notes are either existing porch names or fictional labels.
type home struct {
	title, note, aside    string
	paper, fabric, accent col
	material              int
	furnish               func(*smMesh)
}

var homes = map[string]home{
	"N0": {"COIN CLUB", "SAVE QUARTERS", "for the laundry!", col{149, 177, 185}, col{89, 63, 116}, col{249, 175, 66}, bYellow, coinClub},
	"N1": {"NIGHT WATCH", "GREG'S LOG", "still snowing", col{112, 144, 180}, col{38, 80, 106}, col{246, 202, 103}, bGold, stargazer},
	"N2": {"HOST DESK", "32 CHAIRS", "33 RSVPs?!", col{160, 192, 193}, col{34, 94, 118}, col{249, 120, 90}, bRed, hostDesk},
	"N3": {"SUN ROOM", "WATER FERNS", "ice is not water", col{169, 193, 143}, col{134, 65, 44}, col{245, 211, 136}, bTeal, glassGarden},
	"S0": {"FLIGHT CLUB", "DUNCAN", "park on roof", col{180, 168, 141}, col{57, 79, 86}, col{235, 112, 61}, bRed, flightClub},
	"S1": {"DARKROOM", "ANDY'S FILM", "do not microwave", col{192, 149, 143}, col{71, 56, 71}, col{246, 169, 87}, bHairP, photoLab},
	"S2": {"COOKIE SWAP", "32 COOKIES", "one for QA", col{222, 188, 147}, col{139, 59, 68}, col{102, 190, 174}, bTeal, cookieSwap},
	"S3": {"HOME ICE", "THAW GLOVES", "before overtime", col{150, 181, 206}, col{40, 65, 110}, col{244, 96, 74}, bRed, homeIce},
	"E":  {"SOUND CHECK", "BRENT", "turn it down", col{188, 151, 114}, col{66, 83, 78}, col{249, 168, 70}, bYellow, soundCheck},
}

const (
	wallPattern  = "UE_WALL_"
	seatCloth    = "UE_SEAT_"
	areaRug      = "UE_RUG_"
	notePad      = "UE_NOTE_"
	cabinetFront = "UE_DRAWERS"
)

func livingPaper(id string, h home) tx.Draw {
	return func() *paint.Canvas {
		im := noiseTex(128, 128, 0.9, 0.85, 0.25, shade(h.paper, 0.94), shade(h.paper, 1.05))()
		// On a wall v runs down from z=128. A contrasting picture rail,
		// skirting and recessed panels meet cleanly at every outside corner.
		im.Rect(0, 88, 127, 127, shade(h.fabric, 0.83))
		for x := 0.0; x < 128; x += 32 {
			im.RectFillOutline(x+3, 94, x+29, 121, shade(h.fabric, 0.92), shade(h.fabric, 0.57), 1)
			im.Line([]float64{x + 4, 121, x + 29, 121, x + 29, 95}, shade(h.fabric, 1.26), 1)
		}
		im.Rect(0, 0, 127, 3, shade(h.paper, 1.24))
		im.Rect(0, 84, 127, 89, shade(h.fabric, 0.54))
		im.Rect(0, 85, 127, 87, shade(h.paper, 1.18))
		im.Rect(0, 124, 127, 127, shade(h.fabric, 0.45))
		for y := 14.0; y < 84; y += 19 {
			for x := 8.0; x < 128; x += 16 {
				c := shade(h.paper, 0.88)
				switch id {
				case "N0", "N2":
					im.RectOutline(x-4, y-4, x+4, y+4, c, 1)
					im.Rect(x-1, y-1, x+1, y+1, c)
				case "S3", "S0":
					im.Line([]float64{x - 6, y - 2, x, y + 2, x + 6, y - 2}, c, 2)
				case "N1", "S1":
					im.Line([]float64{x - 3, y, x + 3, y}, c, 1)
					im.Line([]float64{x, y - 4, x, y + 4}, c, 1)
				default:
					im.Ellipse(x-4, y-4, x, y, c)
					im.Ellipse(x, y, x+4, y+4, c)
					im.Line([]float64{x - 3, y + 5, x + 3, y - 5}, c, 1)
				}
			}
		}
		return im
	}
}

func upholstery(h home) tx.Draw {
	return func() *paint.Canvas {
		return tx.Paint(64, 64, func(x, y int) col {
			k := 0.93 + 0.10*float64((x+y)%2)
			if x%16 < 3 || y%16 < 3 {
				k *= 0.76
			}
			if x%16 == 5 || y%16 == 5 {
				k *= 1.25
			}
			if x%32 == 0 || y%32 == 0 {
				return shade(h.accent, 0.74)
			}
			return shade(h.fabric, k)
		})
	}
}

func woven(h home) tx.Draw {
	return func() *paint.Canvas {
		im := paint.NewCanvas(192, 160, shade(h.fabric, 0.66))
		for i := range 4 {
			p := float64(3 + 4*i)
			c := h.accent
			if i%2 == 1 {
				c = h.paper
			}
			im.RectOutline(p, p, 191-p, 159-p, c, 2)
		}
		for r := range 3 {
			for j := range 4 {
				x, y := 36+float64(j*40), 40+float64(r*40)
				c := h.paper
				if (j+r)%2 == 1 {
					c = h.accent
				}
				im.PolygonOutline([]float64{x - 17, y, x, y - 17, x + 17, y, x, y + 17}, c, 3)
				im.Polygon([]float64{x - 9, y, x, y - 9, x + 9, y, x, y + 9}, c)
			}
		}
		for y := 0; y < im.H; y += 3 {
			for x := range im.W {
				p := im.RGB(x, y)
				im.Set(x, y, col{float64(p[0]) * 0.8, float64(p[1]) * 0.8, float64(p[2]) * 0.8})
			}
		}
		return im
	}
}

func fridgeNote(h home) tx.Draw {
	return func() *paint.Canvas {
		im := noiseTex(160, 128, 1, 0.6, 0.25, col{204, 209, 201}, col{235, 234, 218})()
		im.Rect(5, 0, 8, 127, col{93, 105, 110})
		im.Rect(6, 3, 11, 123, col{250, 248, 227})
		im.Rect(21, 16, 151, 117, shade(h.fabric, 0.64))
		im.Polygon([]float64{18, 11, 148, 16, 146, 114, 16, 108}, col{255, 238, 164})
		for y := 47.0; y < 108; y += 18 {
			im.Line([]float64{20, y, 145, y + 3}, col{213, 197, 147}, 1)
		}
		im.Text(83, 40, h.note, col{30, 55, 77}, tx.Bold(13), "mm")
		im.Text(83, 61, h.aside, col{105, 52, 41}, tx.Bold(12), "mm")
		im.Line([]float64{50, 81, 109, 83}, col{198, 70, 52}, 2)
		im.Ellipse(70, 3, 92, 24, shade(h.fabric, 0.6))
		im.Ellipse(70, 2, 91, 21, h.accent)
		im.Ellipse(74, 5, 80, 10, col{255, 254, 221})
		return im
	}
}

func drawers() *paint.Canvas {
	im := paint.NewCanvas(256, 48, col{63, 45, 37})
	for i := range 8 {
		x := float64(i * 32)
		im.RectFillOutline(x+1, 1, x+30, 43, col{148, 99, 66}, col{205, 156, 99}, 1)
		im.RectOutline(x+4, 5, x+27, 38, col{97, 56, 41}, 1)
		im.Rect(x+9, 8, x+22, 11, col{58, 38, 29})
		im.Rect(x+9, 7, x+22, 9, col{219, 193, 128})
	}
	return im
}

func homeView(h layout.House, tag string, x, y, z, u, v, w float64) mapkit.View {
	a, b := layout.L2W(h, x, y)
	c, d := layout.L2W(h, u, v)
	return view(tag+h.Name, a, b, z, c, d, w)
}

func homeViews() []mapkit.View {
	var vs []mapkit.View
	for _, h := range layout.Houses {
		vs = append(vs, homeView(h, "parlour", 7, -157, 66, -172, -38, 42),
			homeView(h, "supper", 76, 58, 67, 180, -92, 41),
			homeView(h, "counter", 155, -159, 66, 211, -178, 54))
	}
	return vs
}

func homeTextures(add func(string, tx.Draw)) {
	for _, lot := range layout.Houses {
		id := lot.Name
		h := homes[id]
		add(wallPattern+id, livingPaper(id, h))
		add(seatCloth+id, upholstery(h))
		add(areaRug+id, woven(h))
		add(notePad+id, fridgeNote(h))
	}
	add(cabinetFront, drawers)
}

func (g *gen) addressDetails() {
	for _, h := range layout.Houses {
		k := houseKit{g, h}
		k.fitTop(-202, -161, 0, -49, -20, 1, areaRug+h.Name)
		k.s(notePad+h.Name, 204, 12, 41, 206, 49, 71, "w", &g.decor, texTrim)
		k.s(cabinetFront, 199, -200, 1, 200, 4, 36, "w", &g.decor, texStep)
		// A warm cone over the coffee table, on the same circuit as the room.
		k.lightNamed(-166, -65, 80, [3]int{255, 210, 154}, 105)
		k.lightNamed(-208, 7, 61, [3]int{255, 192, 119}, 87)
		x, y := k.world(0, 0)
		g.point("env_sprite", x, y, 36, "model", houseModelPath(h), "spawnflags", 1, "rendermode", 0, "renderamt", 255, "framerate", 1)
	}
}

func init() {
	register(feature{name: "after hours", build: (*gen).addressDetails, models: writeHomes, textures: homeTextures, views: homeViews()})
}
