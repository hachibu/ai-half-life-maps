package main

import (
	"fmt"
	"math"
	"path/filepath"

	"github.com/soypat/geometry/ms3"
	"github.com/soypat/gsdf"
	"github.com/soypat/gsdf/gpusdf/glbuild"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/sdfprop"
)

// The sedans as smooth studio models built from signed distance functions (tools/mapkit/sdfprop): a rounded body
// blended into a raked cabin, wheel arches, tyres with hubcaps, bumpers and lights, snow on the flat tops. Each car
// also gets invisible solid brushes (NULL, in a func_wall) in its body's and cabin's shape, so it's still cover.

// sdfCar is one parked sedan: centre, paint and whether it runs along x.
type sdfCar struct {
	x, y   float64
	paint  string
	alongX bool
}

var carPaints = map[string]sdfprop.Colour{
	texCarred:    {165, 28, 28},
	texCarblue:   {32, 72, 168},
	texCarsilver: {168, 172, 178},
}

func (c sdfCar) model() string {
	dir := "y"
	if c.alongX {
		dir = "x"
	}
	return fmt.Sprintf("car_%s_%s.mdl", c.paint, dir)
}

// carShape is the sedan in its own frame: u (x) along its length, front at +u, v (y) across, z up from the ground.
func carShape(paint sdfprop.Colour) []sdfprop.Part {
	var b gsdf.Builder
	at := func(s glbuild.Shader3D, u, v, z float64) glbuild.Shader3D {
		return b.Translate(s, float32(u), float32(v), float32(z))
	}
	// half-space x > 0 turned about y by a (radians), moved to (u, z): the cut for a raked glass plane
	half := func(a, u, z float64) glbuild.Shader3D {
		h := b.Translate(b.NewBox(800, 800, 800, 0), 400, 0, 0)
		return at(b.Rotate(h, float32(a), ms3.Vec{Y: 1}), u, 0, z)
	}
	axleY := func(s glbuild.Shader3D) glbuild.Shader3D { return b.Rotate(s, math.Pi/2, ms3.Vec{X: 1}) }

	body := at(b.NewBox(198, 82, 28, 10), 0, 0, 29)
	cabin := at(b.NewBox(116, 72, 42, 13), -10, 0, 62)
	cabin = b.Difference(cabin, half(-0.62, 46, 46))        // windshield, raked back
	cabin = b.Difference(cabin, half(math.Pi+0.5, -66, 46)) // rear window
	body = b.SmoothUnion(9, body, cabin)
	for _, u := range []float64{-62, 62} {
		body = b.Difference(body, at(axleY(b.NewCylinder(18, 120, 0)), u, 0, 14))
	}
	parts := []sdfprop.Part{{Shape: body, Colour: paint}}
	tyre := sdfprop.Colour{24, 24, 26}
	chrome := sdfprop.Colour{185, 188, 192}
	for _, u := range []float64{-62, 62} {
		for _, v := range []float64{-34, 34} {
			parts = append(parts,
				sdfprop.Part{Shape: at(axleY(b.NewCylinder(14, 13, 4)), u, v, 14), Colour: tyre, Separate: true},
				sdfprop.Part{Shape: at(axleY(b.NewCylinder(7, 14, 2)), u, v, 14), Colour: chrome, Separate: true})
		}
	}
	parts = append(parts,
		sdfprop.Part{Shape: at(b.NewBox(9, 84, 9, 3.5), 98, 0, 22), Colour: chrome},
		sdfprop.Part{Shape: at(b.NewBox(9, 84, 9, 3.5), -98, 0, 22), Colour: chrome, Separate: true})
	for _, v := range []float64{-27, 27} {
		parts = append(parts,
			sdfprop.Part{Shape: at(b.NewBox(5, 16, 7, 2), 98, v, 35), Colour: sdfprop.Colour{240, 232, 190}, Separate: true},
			sdfprop.Part{Shape: at(b.NewBox(5, 16, 8, 2), -98, v, 36), Colour: sdfprop.Colour{175, 25, 25}, Separate: true})
	}
	return parts
}

// carPaint repaints the body: glass round the cabin (with a pillar behind the front doors) and a dark grille.
func carPaint(p, n mapkit.V3, part int, c sdfprop.Colour) sdfprop.Colour {
	if part != 0 {
		return c
	}
	u, v, z := p[0], p[1], p[2]
	glass := sdfprop.Colour{38, 50, 66}
	switch {
	case z > 50 && z < 77 && math.Abs(n[1]) > 0.55 && u > -58 && u < 34 && math.Abs(u+12) > 3.5:
		return glass // side windows, a pillar between front and rear doors
	case z > 49 && z < 79 && n[0] > 0.3 && math.Abs(v) < 29:
		return glass // windshield
	case z > 49 && z < 79 && n[0] < -0.3 && math.Abs(v) < 29:
		return glass // rear window
	case n[0] > 0.8 && z > 22 && z < 40 && math.Abs(v) < 20:
		return sdfprop.Colour{40, 40, 44} // grille
	}
	return c
}

// carSnow is how much snow lies at a corner: on the flat tops (hood, roof, trunk), easing off over the curves.
func carSnow(p, n mapkit.V3) float64 {
	if p[2] < 38 {
		return 0
	}
	t := min(1, max(0, (n[2]-0.6)/0.25))
	return t * t * (3 - 2*t)
}

// sdfCars writes the sedans' models into valve/models/justincon_2026/ and places them, with their collision.
func (g *gen) sdfCars(cars []sdfCar) {
	for _, c := range cars {
		g.point("env_sprite", c.x, c.y, 1, "model", snowDir+"/"+c.model(), "spawnflags", 1, "framerate", 0,
			"rendermode", 0, "renderamt", 255)
		g.carCollision(c)
	}
	g.carModels = cars
}

// carCollision is the car's cover: invisible solid hulls round its body and cabin.
func (g *gen) carCollision(c sdfCar) {
	at := func(u, v, z float64) mapkit.V3 {
		if c.alongX {
			return mapkit.V3{c.x + u, c.y + v, z}
		}
		return mapkit.V3{c.x + v, c.y + u, z}
	}
	box := func(u0, u1, v, z0, z1 float64) []mapkit.V3 {
		var out []mapkit.V3
		for _, u := range []float64{u0, u1} {
			for _, sv := range []float64{-v, v} {
				out = append(out, at(u, sv, z0), at(u, sv, z1))
			}
		}
		return out
	}
	// a func_wall: solid to players and bullets, but (unlike world brushes) it casts no shadow, so the ground
	// under the car keeps its light and the game, which lights a model from the floor under it, lights the car
	g.bent("func_wall", []string{g.Hull(box(-100, 100, 41, 14, 44), texNull, ""), g.Hull(box(-62, 40, 33, 44, 80), texNull, "")})
}

// writeCarModels builds and saves the sedans' models (one per paint and direction).
func (g *gen) writeCarModels(valve string) error {
	done := map[string]bool{}
	for _, c := range g.carModels {
		name := c.model()
		if done[name] {
			continue
		}
		done[name] = true
		along := c.alongX
		m, err := sdfprop.Build(sdfprop.Prop{
			Name: name, Parts: carShape(carPaints[c.paint]), Res: 3.5, Paint: carPaint,
			Cover: carSnow, CoverColour: sdfprop.Colour{222, 226, 234},
			Transform: func(p mapkit.V3) mapkit.V3 {
				if along {
					return mapkit.V3{p[0], p[1], p[2] - 1}
				}
				return mapkit.V3{-p[1], p[0], p[2] - 1} // a quarter turn (a mirror would flip the faces inside out)
			},
		})
		if err != nil {
			return err
		}
		if err := m.WriteMDL(filepath.Join(valve, snowDir, name)); err != nil {
			return err
		}
		tris := 0
		for _, part := range m.Parts {
			tris += len(part)
		}
		fmt.Printf("car model %s: %d triangles in %d parts\n", name, tris, len(m.Parts))
	}
	return nil
}
