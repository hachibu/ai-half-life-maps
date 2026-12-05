package mapkit

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
)

// Snowfall builds 3-D snow: studio models full of small flakes that fall and drift with the wind, shown by
// stock env_sprite entities (an env_sprite plays a .mdl's sequence from the game clock).
//
// Each flake belongs to a column: copies of it spaced one loop's travel apart along its bone's path. Over one
// loop every copy moves exactly onto the next one down, so when the loop wraps and the bone snaps back the
// picture is unchanged, except at the column's two ends: the lowest copy disappears and the top one appears.
// So every column ends inside something solid (the ground's top layer, a roof slab), where the vanishing flake
// can't be seen, and starts near the sky or the edge of the world. A column whose path would ever enter a room,
// pass under a roof or bridge, or leave the world is thrown away and another one is tried.
type Snowfall struct {
	X0, Y0, X1, Y1 float64 // the area to fill (the world's open sky)
	Top            float64 // flakes appear at most this high (keep it below the sky ceiling)
	Sector         float64 // the area is split into roughly Sector-sized squares, one model each
	Flakes         int     // flake copies in total (each is 4 vertices: about this many visible flakes)
	Loop           float64 // seconds per animation loop
	Frames         int     // keyframes per loop (the game interpolates between them)
	Bones          int     // bones per model; each bone has its own speed, wind and sway
	Fall           [2]float64
	Wind           V3      // mean wind, units a second (horizontal)
	WindJitter     float64 // per-bone wind variation, units a second
	Sway           float64 // sideways sway amplitude, units
	Gust           float64 // along-wind surge amplitude, units: each bone speeds up and slows down through the loop
	Size           [2]float64
	Seed           uint64
	// End returns the heights between which a column may end at (x, y): a solid layer at least a few units
	// thick, below any open air. ok is false where no column may end.
	End func(x, y float64) (z0, z1 float64, ok bool)
	// Bad reports a point no flake may pass through: inside a room, under a roof or bridge, below the ground's
	// solid layer. Points inside solid brushes are fine (flakes there are hidden).
	Bad func(p V3) bool
	// Density, if set, is how thick the snow is at (x, y), 0..1 (flakes are placed in proportion): patches of
	// heavy and light snow instead of an even curtain.
	Density func(x, y float64) float64
}

// SnowModel is one generated model and the entity origin that places it.
type SnowModel struct {
	Origin V3
	Model  *StudioModel
	Copies int
}

type snowBone struct {
	d      V3 // travel over one loop
	sway   V3 // sway direction * amplitude
	phase  float64
	waves  float64
	gust   V3 // along-wind surge * amplitude
	gphase float64
	gwaves float64
}

// offset is the bone's offset at loop fraction u (0 at u = 0, d at u = 1).
func (b snowBone) offset(u float64) V3 {
	s := math.Sin(2*math.Pi*b.waves*u+b.phase) - math.Sin(b.phase)
	g := math.Sin(2*math.Pi*b.gwaves*u+b.gphase) - math.Sin(b.gphase)
	return b.d.Mul(u).Add(b.sway.Mul(s)).Add(b.gust.Mul(g))
}

// snowTexture is a brightness ramp: a flake's texture column sets how bright it is (flakes vary in size and
// distance anyway; this adds sparkle).
func snowTexture() MDLTexture {
	const w, h = 32, 4
	t := MDLTexture{Name: "flake.bmp", W: w, H: h, Pix: make([]byte, w*h), Flags: MDLFullbright}
	for i := range 256 {
		k := float64(i) / 255
		t.Pal[i] = [3]uint8{uint8(math.Round(200 * k)), uint8(math.Round(212 * k)), uint8(math.Round(235 * k))}
	}
	for x := range w {
		v := byte(math.Round(255 * (0.5 + 0.5*float64(x)/(w-1))))
		for y := range h {
			t.Pix[y*w+x] = v
		}
	}
	return t
}

// flakeShape is a small randomly turned tetrahedron (seen from any side it covers about the same area): its
// corners' offsets from the flake's centre.
func flakeShape(rng *rand.Rand, size float64) [4]V3 {
	base := [4]V3{{1, 1, 1}, {1, -1, -1}, {-1, 1, -1}, {-1, -1, 1}}
	a, b, g := rng.Float64()*2*math.Pi, rng.Float64()*2*math.Pi, rng.Float64()*2*math.Pi
	k := size / (2 * math.Sqrt2) // edge length = size
	var out [4]V3
	for i, p := range base {
		x, y := p[0]*math.Cos(a)-p[1]*math.Sin(a), p[0]*math.Sin(a)+p[1]*math.Cos(a)
		p = V3{x, y, p[2]}
		y, z := p[1]*math.Cos(b)-p[2]*math.Sin(b), p[1]*math.Sin(b)+p[2]*math.Cos(b)
		p = V3{p[0], y, z}
		x, z = p[0]*math.Cos(g)-p[2]*math.Sin(g), p[0]*math.Sin(g)+p[2]*math.Cos(g)
		out[i] = V3{x, p[1], z}.Mul(k)
	}
	return out
}

// tetra is a flake at c as one 6-corner strip, which covers all four faces.
func tetra(shape [4]V3, c V3, bone, s int) MDLStrip {
	var v [4]MDLVert
	for i, o := range shape {
		q := c.Add(o)
		v[i] = MDLVert{Bone: bone, Pos: q, S: s, T: 1 + i%2}
	}
	return MDLStrip{v[0], v[1], v[2], v[3], v[0], v[1]}
}

var errSnowfallFull = errors.New("snowfall: no room for the flakes (End or Bad rule out too much)")

// newBones draws one sector's bones: speed, wind, sway.
func (sf Snowfall) newBones(rng *rand.Rand) []snowBone {
	bs := make([]snowBone, sf.Bones)
	for j := range bs {
		fall := sf.Fall[0] + rng.Float64()*(sf.Fall[1]-sf.Fall[0])
		wind := sf.Wind.Add(V3{rng.NormFloat64() * sf.WindJitter, rng.NormFloat64() * sf.WindJitter, 0})
		side, along := V3{1, 0, 0}, V3{0, 1, 0}
		if n := math.Hypot(wind[0], wind[1]); n > 0 {
			side, along = V3{-wind[1] / n, wind[0] / n, 0}, V3{wind[0] / n, wind[1] / n, 0}
		}
		bs[j] = snowBone{
			d:     V3{wind[0] * sf.Loop, wind[1] * sf.Loop, -fall * sf.Loop},
			sway:  side.Mul(sf.Sway * (0.4 + 0.6*rng.Float64())).Add(V3{0, 0, sf.Sway * 0.3 * (rng.Float64() - 0.5)}),
			phase: rng.Float64() * 2 * math.Pi,
			waves: float64(1 + rng.IntN(2)),
			// a surge along the wind, with a little lift: a gust
			gust:   along.Mul(sf.Gust * rng.Float64()).Add(V3{0, 0, sf.Gust * 0.25 * (rng.Float64() - 0.3)}),
			gphase: rng.Float64() * 2 * math.Pi,
			gwaves: float64(1 + rng.IntN(3)),
		}
	}
	return bs
}

func (sf Snowfall) inside(p V3) bool {
	return sf.X0 <= p[0] && p[0] <= sf.X1 && sf.Y0 <= p[1] && p[1] <= sf.Y1
}

// column returns the start positions of a column of copies on bone b whose lowest copy ends at end when the
// loop wraps, from the bottom up; nil if any copy's path would cross a Bad point or leave the area.
func (sf Snowfall) column(b snowBone, end V3) []V3 {
	const samples = 24
	var starts []V3
	for k := 0; ; k++ {
		st := end.Sub(b.d.Mul(float64(k + 1)))
		if st[2] > sf.Top || !sf.inside(st) {
			return starts
		}
		for i := 0; i <= samples; i++ {
			if p := st.Add(b.offset(float64(i) / samples)); !sf.inside(p) || sf.Bad(p) {
				return nil
			}
		}
		starts = append(starts, st)
	}
}

// Build generates the models.
func (sf Snowfall) Build() ([]SnowModel, error) {
	rng := rand.New(rand.NewPCG(sf.Seed, 0x5eed)) //nolint:gosec // map decoration, not security
	nx := max(1, int(math.Round((sf.X1-sf.X0)/sf.Sector)))
	ny := max(1, int(math.Round((sf.Y1-sf.Y0)/sf.Sector)))
	sw, sh := (sf.X1-sf.X0)/float64(nx), (sf.Y1-sf.Y0)/float64(ny)
	bones := make([][]snowBone, nx*ny)
	strips := make([][]MDLStrip, nx*ny)
	for i := range bones {
		bones[i] = sf.newBones(rng)
	}
	for placed, tries := 0, 0; placed < sf.Flakes; tries++ {
		if tries > sf.Flakes*50 {
			return nil, fmt.Errorf("%w: placed %d of %d", errSnowfallFull, placed, sf.Flakes)
		}
		x, y := sf.X0+rng.Float64()*(sf.X1-sf.X0), sf.Y0+rng.Float64()*(sf.Y1-sf.Y0)
		if sf.Density != nil && rng.Float64() > sf.Density(x, y) {
			continue
		}
		z0, z1, ok := sf.End(x, y)
		if !ok {
			continue
		}
		si := min(int((x-sf.X0)/sw), nx-1) + nx*min(int((y-sf.Y0)/sh), ny-1)
		bi := rng.IntN(sf.Bones)
		starts := sf.column(bones[si][bi], V3{x, y, z0 + rng.Float64()*(z1-z0)})
		if len(starts) == 0 {
			continue
		}
		// every copy is the same flake, so the copy that takes another's place at the wrap looks identical
		shape := flakeShape(rng, sf.Size[0]+rng.Float64()*(sf.Size[1]-sf.Size[0]))
		bright := rng.IntN(32)
		for _, st := range starts {
			strips[si] = append(strips[si], tetra(shape, st, bi, bright))
		}
		placed += len(starts)
	}
	var out []SnowModel
	for i := range strips {
		if len(strips[i]) == 0 {
			continue
		}
		org := V3{math.Round(sf.X0 + (float64(i%nx)+0.5)*sw), math.Round(sf.Y0 + (float64(i/nx)+0.5)*sh), math.Round(sf.Top / 2)}
		out = append(out, SnowModel{Origin: org, Model: sf.model(i, bones[i], strips[i], org), Copies: len(strips[i])})
	}
	return out, nil
}

// model packs one sector's flakes (positions relative to org) into a studio model.
func (sf Snowfall) model(i int, bones []snowBone, strips []MDLStrip, org V3) *StudioModel {
	m := &StudioModel{Name: fmt.Sprintf("snow%02d.mdl", i), FPS: float64(sf.Frames-1) / sf.Loop, Frames: sf.Frames, Tex: snowTexture()}
	for _, b := range bones {
		fr := make([]V3, sf.Frames)
		for f := range fr {
			fr[f] = b.offset(float64(f) / float64(sf.Frames-1))
		}
		m.Bones = append(m.Bones, fr)
	}
	// Flakes are chained into long strips (zero-area joining triangles between them): the game issues one draw
	// call per strip, so one strip per flake would be tens of thousands of calls a frame.
	const perStrip = 64
	var part MDLPart
	var cur MDLStrip
	n, inPart := 0, 0
	flush := func() {
		if len(cur) > 0 {
			part = append(part, cur)
			cur, n = nil, 0
		}
	}
	for _, st := range strips {
		if 4*(inPart+1) > MDLMaxVerts {
			flush()
			m.Parts = append(m.Parts, part)
			part, inPart = nil, 0
		}
		if n == perStrip {
			flush()
		}
		rel := make(MDLStrip, len(st))
		for j, v := range st {
			v.Pos = v.Pos.Sub(org)
			rel[j] = v
		}
		if len(cur) > 0 {
			cur = append(cur, cur[len(cur)-1], rel[0])
			if len(cur)%2 != 0 { // keep each flake's own triangles in the same winding order
				cur = append(cur, rel[0])
			}
		}
		cur = append(cur, rel...)
		n++
		inPart++
	}
	flush()
	m.Parts = append(m.Parts, part)
	return m
}
