// Package sdfprop turns shapes made with gsdf (signed distance functions: https://github.com/soypat/gsdf) into
// static studio models (.mdl) for props: rounded, filleted and smoothly blended solids that would take hundreds
// of brushes. A model costs the map nothing on its BSP limits (no leafs, no clipnodes, no lightmap), so give a prop
// a few simple solid brushes of its own for collision and cover.
//
// A prop is a list of parts, each a shape and a colour. The mesh is the union of the parts (marching cubes at the
// given resolution); each triangle takes the colour of the part nearest to it, and Paint can override that (glass
// bands, snow on top). Vertex normals come from the distance field, so the game's model lighting shades it smoothly.
package sdfprop

import (
	"errors"
	"fmt"
	"math"

	"github.com/soypat/geometry/ms3"
	"github.com/soypat/gsdf"
	"github.com/soypat/gsdf/gleval"
	"github.com/soypat/gsdf/glrender"
	"github.com/soypat/gsdf/gpusdf/glbuild"

	"halflifemaps/tools/mapkit"
)

// Colour is an 8-bit RGB colour.
type Colour [3]uint8

// Part is one piece of a prop and the colour it is painted. A Separate part is meshed on its own and drawn
// through the rest where they overlap, so its edge is crisp (bumpers, lights, wheels); the others are joined into
// one surface and each triangle takes the colour of the part nearest to it.
type Part struct {
	Shape    glbuild.Shader3D
	Colour   Colour
	Separate bool
}

// Prop describes a model to build.
type Prop struct {
	Name  string
	Parts []Part
	// Blend, if above 0, joins the parts that aren't Separate with a smooth union of this radius (a fillet).
	Blend float32
	// Res is the marching-cubes cell size in units: smaller is smoother and costs more triangles.
	Res float32
	// Paint, if set, may repaint a triangle: p is its centre, n its normal, part the index of the nearest part and
	// c that part's colour. It returns the colour to use.
	Paint func(p, n mapkit.V3, part int, c Colour) Colour
	// Transform, if set, maps each vertex and normal from the shape's frame to the model's (e.g. a turn).
	Transform func(p mapkit.V3) mapkit.V3
	// Cover, if set, blends a second colour over the paint per corner (0 none .. 1 all), smoothly across each
	// triangle: snow on the tops, dust, rust. p is the corner, n its normal.
	Cover       func(p, n mapkit.V3) float64
	CoverColour Colour
}

var errNoTriangles = errors.New("sdfprop: the shape has no surface")

// palette collects a model's colours into its texture: one column 4 texels wide per colour, coverRows tall,
// blending from the colour (top row) to the cover colour (bottom row).
type palette struct {
	cols  []Colour
	at    map[Colour]int
	cover Colour
}

const coverRows = 16

func (p *palette) index(c Colour) int {
	if i, ok := p.at[c]; ok {
		return i
	}
	p.at[c] = len(p.cols)
	p.cols = append(p.cols, c)
	return len(p.cols) - 1
}

func (p *palette) texture(name string) mapkit.MDLTexture {
	w := max(4, 4*len(p.cols))
	t := mapkit.MDLTexture{Name: name, W: w, H: coverRows, Pix: make([]byte, w*coverRows)}
	n := 0
	for i, c := range p.cols {
		for y := range coverRows {
			k := float64(y) / (coverRows - 1)
			var m Colour
			for q := range 3 {
				m[q] = uint8(math.Round(float64(c[q]) + (float64(p.cover[q])-float64(c[q]))*k))
			}
			pi := n % 256
			t.Pal[pi] = m
			n++
			for x := range 4 {
				t.Pix[y*w+4*i+x] = byte(pi)
			}
		}
	}
	return t
}

// Build makes the studio model.
func Build(p Prop) (*mapkit.StudioModel, error) {
	var joined []int
	var tris []ms3.Triangle
	var cols []Colour
	var norms [][3]mapkit.V3
	for i, pt := range p.Parts {
		if !pt.Separate {
			joined = append(joined, i)
			continue
		}
		t, c, n, err := surface(p, []int{i})
		if err != nil {
			return nil, err
		}
		tris, cols, norms = append(tris, t...), append(cols, c...), append(norms, n...)
	}
	if len(joined) > 0 {
		t, c, n, err := surface(p, joined)
		if err != nil {
			return nil, err
		}
		tris, cols, norms = append(tris, t...), append(cols, c...), append(norms, n...)
	}
	return model(p, tris, cols, norms), nil
}

// surface meshes the union of parts idx (smoothly blended if p.Blend) and colours and normals its triangles.
func surface(p Prop, idx []int) ([]ms3.Triangle, []Colour, [][3]mapkit.V3, error) {
	var bld gsdf.Builder
	whole := p.Parts[idx[0]].Shape
	for _, i := range idx[1:] {
		if p.Blend > 0 {
			whole = bld.SmoothUnion(p.Blend, whole, p.Parts[i].Shape)
		} else {
			whole = bld.Union(whole, p.Parts[i].Shape)
		}
	}
	if err := bld.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("sdfprop %s: %w", p.Name, err)
	}
	sdf, err := gleval.NewCPUSDF3(whole)
	if err != nil {
		return nil, nil, nil, err
	}
	tris, err := mesh(sdf, p.Res)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("sdfprop %s: %w", p.Name, err)
	}
	parts := make([]gleval.SDF3, len(idx))
	for k, i := range idx {
		if parts[k], err = gleval.NewCPUSDF3(p.Parts[i].Shape); err != nil {
			return nil, nil, nil, err
		}
	}
	cols, err := colours(p, idx, parts, tris)
	if err != nil {
		return nil, nil, nil, err
	}
	norms, err := normals(sdf, tris, p.Res)
	if err != nil {
		return nil, nil, nil, err
	}
	return tris, cols, norms, nil
}

func mesh(sdf gleval.SDF3, res float32) ([]ms3.Triangle, error) {
	// The flat (whole-grid) marching-cubes renderer: props are small, and gsdf v0.1.0's octree renderer panics
	// on shapes only a few cells across.
	var r glrender.FlatRenderer
	if err := r.Reset(sdf, res, 1<<14, 1); err != nil {
		return nil, err
	}
	vp, _ := gleval.GetVecPool(sdf)
	tris, err := glrender.RenderAll(&r, vp)
	if err != nil {
		return nil, err
	}
	out := tris[:0]
	for _, t := range tris { // drop the degenerate slivers marching cubes leaves
		if ms3.Norm(ms3.Cross(ms3.Sub(t[1], t[0]), ms3.Sub(t[2], t[0]))) > 1e-4 {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil, errNoTriangles
	}
	return out, nil
}

func v3(v ms3.Vec) mapkit.V3 { return mapkit.V3{float64(v.X), float64(v.Y), float64(v.Z)} }

func eval(s gleval.SDF3, pos []ms3.Vec) ([]float32, error) {
	d := make([]float32, len(pos))
	vp, _ := gleval.GetVecPool(s)
	return d, s.Evaluate(pos, d, vp)
}

// colours paints each triangle with its nearest part's colour (parts are p.Parts[idx...]), then Paint.
func colours(p Prop, idx []int, parts []gleval.SDF3, tris []ms3.Triangle) ([]Colour, error) {
	cent := make([]ms3.Vec, len(tris))
	for i, t := range tris {
		cent[i] = ms3.Scale(1.0/3, ms3.Add(ms3.Add(t[0], t[1]), t[2]))
	}
	best := make([]int, len(tris))
	bestD := make([]float32, len(tris))
	for i := range bestD {
		bestD[i] = float32(math.Inf(1))
	}
	for pi, s := range parts {
		d, err := eval(s, cent)
		if err != nil {
			return nil, err
		}
		for i, v := range d {
			if v < bestD[i] {
				bestD[i], best[i] = v, pi
			}
		}
	}
	out := make([]Colour, len(tris))
	for i, t := range tris {
		pi := idx[best[i]]
		c := p.Parts[pi].Colour
		if p.Paint != nil {
			n := ms3.Unit(ms3.Cross(ms3.Sub(t[1], t[0]), ms3.Sub(t[2], t[0])))
			c = p.Paint(v3(cent[i]), v3(n), pi, c)
		}
		out[i] = c
	}
	return out, nil
}

// normals are the distance field's gradients at the triangles' corners (central differences).
func normals(sdf gleval.SDF3, tris []ms3.Triangle, res float32) ([][3]mapkit.V3, error) {
	h := res / 4
	off := []ms3.Vec{{X: h}, {X: -h}, {Y: h}, {Y: -h}, {Z: h}, {Z: -h}}
	pos := make([]ms3.Vec, 0, len(tris)*3*6)
	for _, t := range tris {
		for _, v := range t {
			for _, o := range off {
				pos = append(pos, ms3.Add(v, o))
			}
		}
	}
	d, err := eval(sdf, pos)
	if err != nil {
		return nil, err
	}
	out := make([][3]mapkit.V3, len(tris))
	for i := range tris {
		for j := range 3 {
			k := (i*3 + j) * 6
			g := mapkit.V3{float64(d[k] - d[k+1]), float64(d[k+2] - d[k+3]), float64(d[k+4] - d[k+5])}
			if n := g.Norm(); n > 0 {
				out[i][j] = g.Mul(1 / n)
			}
		}
	}
	return out, nil
}

// model packs the triangles into bodyparts of at most MDLMaxVerts vertices, one 3-corner strip per triangle,
// wound clockwise seen from outside (the game's front face; gsdf winds them counter-clockwise).
func model(p Prop, tris []ms3.Triangle, cols []Colour, norms [][3]mapkit.V3) *mapkit.StudioModel {
	pal := &palette{at: map[Colour]int{}, cover: p.CoverColour}
	tf := p.Transform
	if tf == nil {
		tf = func(v mapkit.V3) mapkit.V3 { return v }
	}
	var parts []mapkit.MDLPart
	var cur mapkit.MDLPart
	seen := map[[3]float32]bool{}
	for i, t := range tris {
		var st mapkit.MDLStrip
		ci := pal.index(cols[i])
		fresh := 0
		for _, j := range []int{0, 2, 1} {
			k := [3]float32{t[j].X, t[j].Y, t[j].Z}
			if !seen[k] {
				fresh++
			}
			n := tf(norms[i][j]).Sub(tf(mapkit.V3{}))
			row := 0
			if p.Cover != nil {
				row = int(math.Round(math.Min(1, math.Max(0, p.Cover(v3(t[j]), norms[i][j]))) * (coverRows - 1)))
			}
			st = append(st, mapkit.MDLVert{Pos: tf(v3(t[j])), S: 4*ci + 2, T: row, N: n})
		}
		if len(seen)+fresh > mapkit.MDLMaxVerts {
			parts = append(parts, cur)
			cur, seen = nil, map[[3]float32]bool{}
		}
		for _, j := range []int{0, 2, 1} {
			seen[[3]float32{t[j].X, t[j].Y, t[j].Z}] = true
		}
		cur = append(cur, st)
	}
	parts = append(parts, cur)
	return &mapkit.StudioModel{
		Name: p.Name, FPS: 1, Frames: 2,
		Bones: [][]mapkit.V3{{{}, {}}},
		Tex:   pal.texture(p.Name),
		Parts: parts,
	}
}
