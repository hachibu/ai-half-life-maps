package renderer

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
)

// Studio models (.mdl version 10) shown by env_sprite: the subset the maps here use and need to preview. Bones
// are posed from sequence 0 (translation and rotation, parents included), every bodypart's first submodel is
// drawn, and each triangle is drawn additively in its texture's average colour around its corners (flakes and
// other particles are a few pixels across).

var (
	errStudioShort   = errors.New("studio model: short file")
	errStudioVersion = errors.New("studio model: not IDST version 10")
	errStudioTex     = errors.New("studio model: needs its textures inside the file")
)

// Studio is a loaded studio model: its bones' animation for sequence 0 and its triangles.
type Studio struct {
	FPS    float64
	Frames int
	Loop   bool
	parent []int
	pos    [][][3]float64 // [bone][frame] translation
	rot    [][][3]float64 // [bone][frame] Euler angles (radians)
	tris   []studioTri
}

type studioTri struct {
	bone [3]int
	v    [3][3]float64
	col  [3]float64 // 0..255
}

type studioReader struct{ b []byte }

func (r studioReader) i32(o int) int {
	if o+4 > len(r.b) || o < 0 {
		return 0
	}
	return int(int32(binary.LittleEndian.Uint32(r.b[o:]))) //nolint:gosec // format field
}

func (r studioReader) f32(o int) float64 {
	if o+4 > len(r.b) || o < 0 {
		return 0
	}
	return float64(math.Float32frombits(binary.LittleEndian.Uint32(r.b[o:])))
}

func (r studioReader) i16(o int) int {
	if o+2 > len(r.b) || o < 0 {
		return 0
	}
	return int(int16(binary.LittleEndian.Uint16(r.b[o:]))) //nolint:gosec // format field
}

func (r studioReader) u16(o int) int {
	if o+2 > len(r.b) || o < 0 {
		return 0
	}
	return int(binary.LittleEndian.Uint16(r.b[o:]))
}

// animChannel decodes one compressed animation channel (RLE runs of shorts) to one value per frame.
func (r studioReader) animChannel(at, frames int) []int {
	out := make([]int, 0, frames)
	for len(out) < frames && at+2 <= len(r.b) {
		valid, total := int(r.b[at]), int(r.b[at+1])
		if total == 0 {
			break
		}
		for k := range total {
			out = append(out, r.i16(at+2+2*min(k, valid-1)))
		}
		at += 2 + 2*valid
	}
	for len(out) < frames {
		out = append(out, 0)
	}
	return out[:frames]
}

// ReadStudio loads a studio model.
func ReadStudio(path string) (*Studio, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(b) < 244 {
		return nil, errStudioShort
	}
	r := studioReader{b}
	if string(b[:4]) != "IDST" || r.i32(4) != 10 {
		return nil, errStudioVersion
	}
	const h = 140
	if r.i32(h+40) == 0 {
		return nil, errStudioTex
	}
	s := &Studio{}
	if ns, si := r.i32(h+24), r.i32(h+28); ns > 0 {
		s.FPS, s.Loop, s.Frames = r.f32(si+32), r.i32(si+36)&1 != 0, max(1, r.i32(si+56))
		s.readBones(r, r.i32(h), r.i32(h+4), r.i32(si+124))
	} else {
		s.Frames = 1
		s.readBones(r, r.i32(h), r.i32(h+4), -1)
	}
	texCol, err := r.textures(r.i32(h+40), r.i32(h+44))
	if err != nil {
		return nil, err
	}
	skins := func(skin int) int {
		tex := skin
		if skin < r.i32(h+52) {
			tex = r.i16(r.i32(h+60) + 2*skin)
		}
		if tex < 0 || tex >= len(texCol) {
			tex = 0
		}
		return tex
	}
	for p := range r.i32(h + 64) {
		po := r.i32(h+68) + 76*p
		if r.i32(po+64) < 1 {
			continue
		}
		if err := s.readSubmodel(r, r.i32(po+72), func(skin, sx, ty int) [3]float64 { return texCol[skins(skin)](sx, ty) }); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// readBones reads every bone's pose per frame of the sequence whose animation starts at animIdx (-1: none).
func (s *Studio) readBones(r studioReader, nb, bi, animIdx int) {
	s.parent, s.pos, s.rot = make([]int, nb), make([][][3]float64, nb), make([][][3]float64, nb)
	for bn := range nb {
		bo := bi + 112*bn
		s.parent[bn] = r.i32(bo + 32)
		ch := make([][]int, 6)
		for k := range 6 {
			if off := r.u16(animIdx + 12*bn + 2*k); animIdx >= 0 && off != 0 {
				ch[k] = r.animChannel(animIdx+12*bn+off, s.Frames)
			}
		}
		s.pos[bn], s.rot[bn] = make([][3]float64, s.Frames), make([][3]float64, s.Frames)
		for f := range s.Frames {
			for k := range 6 {
				v := r.f32(bo + 64 + 4*k)
				if ch[k] != nil {
					v += r.f32(bo+88+4*k) * float64(ch[k][f])
				}
				if k < 3 {
					s.pos[bn][f][k] = v
				} else {
					s.rot[bn][f][k-3] = v
				}
			}
		}
	}
}

// textures returns a texel lookup for each texture.
func (r studioReader) textures(nt, ti int) ([]func(sx, ty int) [3]float64, error) {
	out := make([]func(sx, ty int) [3]float64, nt)
	for t := range nt {
		to := ti + 80*t
		w, hh, idx := r.i32(to+68), r.i32(to+72), r.i32(to+76)
		if w <= 0 || hh <= 0 || idx < 0 || idx+w*hh+768 > len(r.b) {
			return nil, fmt.Errorf("%w: texture %d", errStudioShort, t)
		}
		pix, pal := r.b[idx:idx+w*hh], r.b[idx+w*hh:idx+w*hh+768]
		out[t] = func(sx, ty int) [3]float64 {
			x, y := ((sx%w)+w)%w, ((ty%hh)+hh)%hh
			p := int(pix[y*w+x])
			return [3]float64{float64(pal[3*p]), float64(pal[3*p+1]), float64(pal[3*p+2])}
		}
	}
	return out, nil
}

type studioCorner struct{ v, s, t int }

// readSubmodel reads the triangles of the submodel at mo; col gives a texel's colour for a mesh's skin.
func (s *Studio) readSubmodel(r studioReader, mo int, col func(skin, sx, ty int) [3]float64) error {
	nmesh, meshi := r.i32(mo+72), r.i32(mo+76)
	nv, vinfo, vi := r.i32(mo+80), r.i32(mo+84), r.i32(mo+88)
	if nv < 0 || vinfo < 0 || vinfo+nv > len(r.b) {
		return fmt.Errorf("%w: vertices", errStudioShort)
	}
	vbone := r.b[vinfo : vinfo+nv]
	for m := range nmesh {
		at, skin := r.i32(meshi+20*m+4), r.i32(meshi+20*m+8)
		for {
			n := r.i16(at)
			at += 2
			if n == 0 || at >= len(r.b) {
				break
			}
			fan := n < 0
			n = max(n, -n)
			cs := make([]studioCorner, n)
			for k := range n {
				cs[k] = studioCorner{r.i16(at), r.i16(at + 4), r.i16(at + 6)}
				at += 8
			}
			for k := 0; k+2 < n; k++ {
				c := [3]studioCorner{cs[k], cs[k+1], cs[k+2]}
				if fan {
					c[0] = cs[0]
				}
				var tri studioTri
				for j := range 3 {
					if c[j].v < 0 || c[j].v >= nv {
						return fmt.Errorf("%w: vertex index", errStudioShort)
					}
					i := c[j].v
					tri.bone[j], tri.v[j] = int(vbone[i]), [3]float64{r.f32(vi + 12*i), r.f32(vi + 12*i + 4), r.f32(vi + 12*i + 8)}
					cc := col(skin, c[j].s, c[j].t)
					for q := range 3 {
						tri.col[q] += cc[q] / 3
					}
				}
				s.tris = append(s.tris, tri)
			}
		}
	}
	return nil
}

// boneMats are the bone transforms (rotation rows, translation) at time t for a model playing at framerate
// rate, the way the game's studio renderer picks and blends frames.
func (s *Studio) boneMats(t, rate float64) ([][3][3]float64, [][3]float64) {
	n := len(s.pos)
	R, T := make([][3][3]float64, n), make([][3]float64, n)
	f := t * rate * s.FPS
	last := float64(s.Frames - 1)
	if s.Loop && s.Frames > 1 {
		f -= math.Floor(f/last) * last
	} else {
		f = math.Min(math.Max(f, 0), last)
	}
	f0 := int(f)
	fr := f - float64(f0)
	f1 := min(f0+1, s.Frames-1)
	for b := range n {
		var p, a [3]float64
		for k := range 3 {
			p[k] = s.pos[b][f0][k]*(1-fr) + s.pos[b][f1][k]*fr
			a[k] = s.rot[b][f0][k]*(1-fr) + s.rot[b][f1][k]*fr
		}
		// GoldSrc AngleMatrix order: angles are (x, y, z) = roll, pitch, yaw about x, y, z
		sr, cr := math.Sin(a[0]), math.Cos(a[0])
		sp, cp := math.Sin(a[1]), math.Cos(a[1])
		sy, cy := math.Sin(a[2]), math.Cos(a[2])
		m := [3][3]float64{
			{cp * cy, sr*sp*cy - cr*sy, cr*sp*cy + sr*sy},
			{cp * sy, sr*sp*sy + cr*cy, cr*sp*sy - sr*cy},
			{-sp, sr * cp, cr * cp},
		}
		if pb := s.parent[b]; pb >= 0 && pb < b {
			pm, pt := R[pb], T[pb]
			var mm [3][3]float64
			for i := range 3 {
				for j := range 3 {
					mm[i][j] = pm[i][0]*m[0][j] + pm[i][1]*m[1][j] + pm[i][2]*m[2][j]
				}
				T[b][i] = pm[i][0]*p[0] + pm[i][1]*p[1] + pm[i][2]*p[2] + pt[i]
			}
			R[b] = mm
		} else {
			R[b], T[b] = m, p
		}
	}
	return R, T
}

// WorldTris returns the model's triangles at time t, placed at origin (no rotation), and their colours.
func (s *Studio) WorldTris(t, rate float64, origin [3]float64) ([][3][3]float64, [][3]float64) {
	R, T := s.boneMats(t, rate)
	vs := make([][3][3]float64, len(s.tris))
	cols := make([][3]float64, len(s.tris))
	for i, tr := range s.tris {
		for j := range 3 {
			b := tr.bone[j]
			if b < 0 || b >= len(R) {
				b = 0
			}
			v := tr.v[j]
			for k := range 3 {
				vs[i][j][k] = R[b][k][0]*v[0] + R[b][k][1]*v[1] + R[b][k][2]*v[2] + T[b][k] + origin[k]
			}
		}
		cols[i] = tr.col
	}
	return vs, cols
}

// drawModels draws the env_sprite studio models, tested against the depth buffer: additive ones (particles: the
// snow) add their colour; opaque ones (props) are drawn nearest triangle first and write depth.
func (r *Renderer) drawModels(t float64, eye, fwd, right, up [3]float64, f float64, width, height int, zbuf []float64, img [][3]float64) {
	cam := camera{eye, fwd, right, up, f, width, height}
	for _, md := range r.models {
		if !md.on {
			continue
		}
		vs, cols := md.studio.WorldTris(t, md.rate, md.origin)
		if md.opaque {
			for _, i := range cam.nearFirst(vs) {
				cam.fillTri(vs[i], cols[i], zbuf, img)
			}
			continue
		}
		for i, tri := range vs {
			cam.drawTri(tri, [3]float64{cols[i][0] * md.amt, cols[i][1] * md.amt, cols[i][2] * md.amt}, zbuf, img)
		}
	}
}

// nearFirst orders triangles by their centres' distance along the view, nearest first.
func (c camera) nearFirst(vs [][3][3]float64) []int {
	d := make([]float64, len(vs))
	idx := make([]int, len(vs))
	for i, tri := range vs {
		idx[i] = i
		for j := range 3 {
			d[i] += dot(sub(tri[j], c.eye), c.fwd)
		}
	}
	sort.Slice(idx, func(a, b int) bool { return d[idx[a]] < d[idx[b]] })
	return idx
}

// fillTri paints one opaque triangle where it is nearer than the depth buffer, and records its depth.
func (c camera) fillTri(tri [3][3]float64, col [3]float64, zbuf []float64, img [][3]float64) {
	hw, hh := float64(c.w)/2, float64(c.h)/2
	var sx, sy, sz [3]float64
	for j := range 3 {
		rel := sub(tri[j], c.eye)
		sz[j] = dot(rel, c.fwd)
		if sz[j] < 4 {
			return
		}
		sx[j], sy[j] = hw+c.f*dot(rel, c.right)/sz[j], hh-c.f*dot(rel, c.up)/sz[j]
	}
	area := (sx[1]-sx[0])*(sy[2]-sy[0]) - (sx[2]-sx[0])*(sy[1]-sy[0])
	if area == 0 {
		return
	}
	x0, x1 := max(int(math.Floor(min(sx[0], sx[1], sx[2]))), 0), min(int(math.Ceil(max(sx[0], sx[1], sx[2]))), c.w-1)
	y0, y1 := max(int(math.Floor(min(sy[0], sy[1], sy[2]))), 0), min(int(math.Ceil(max(sy[0], sy[1], sy[2]))), c.h-1)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			var w [3]float64 // barycentric weights
			for j := range 3 {
				a, b := (j+1)%3, (j+2)%3
				w[j] = ((sx[b]-sx[a])*(py-sy[a]) - (sy[b]-sy[a])*(px-sx[a])) / area
			}
			if w[0] < 0 || w[1] < 0 || w[2] < 0 {
				continue
			}
			// depth: 1/z is linear across the screen
			z := 1 / (w[0]/sz[0] + w[1]/sz[1] + w[2]/sz[2])
			if idx := y*c.w + x; zbuf[idx]*c.f > z {
				img[idx] = col
				zbuf[idx] = z / c.f
			}
		}
	}
}

type camera struct {
	eye, fwd, right, up [3]float64
	f                   float64
	w, h                int
}

// drawTri adds one triangle's colour to the pixels it covers in front of the depth buffer (one depth for the
// whole triangle: they're tiny). A triangle smaller than a pixel adds its share of one pixel.
func (c camera) drawTri(tri [3][3]float64, col [3]float64, zbuf []float64, img [][3]float64) {
	hw, hh := float64(c.w)/2, float64(c.h)/2
	var sx, sy [3]float64
	depth := 0.0
	for j := range 3 {
		rel := sub(tri[j], c.eye)
		cz := dot(rel, c.fwd)
		if cz < 4 {
			return
		}
		sx[j], sy[j] = hw+c.f*dot(rel, c.right)/cz, hh-c.f*dot(rel, c.up)/cz
		depth += cz / 3
	}
	area := ((sx[1]-sx[0])*(sy[2]-sy[0]) - (sx[2]-sx[0])*(sy[1]-sy[0])) / 2
	if area == 0 { // the zero-area triangles that join strips
		return
	}
	x0, x1 := max(int(math.Floor(min(sx[0], sx[1], sx[2]))), 0), min(int(math.Ceil(max(sx[0], sx[1], sx[2]))), c.w-1)
	y0, y1 := max(int(math.Floor(min(sy[0], sy[1], sy[2]))), 0), min(int(math.Ceil(max(sy[0], sy[1], sy[2]))), c.h-1)
	if x0 > x1 || y0 > y1 {
		return
	}
	add := func(x, y int, k float64) {
		if idx := y*c.w + x; zbuf[idx]*c.f > depth {
			for q := range 3 {
				img[idx][q] += col[q] * k
			}
		}
	}
	if math.Abs(area) < 1 {
		if px, py := int((sx[0]+sx[1]+sx[2])/3), int((sy[0]+sy[1]+sy[2])/3); px >= 0 && py >= 0 && px < c.w && py < c.h {
			add(px, py, math.Abs(area))
		}
		return
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			in := true
			for j := range 3 {
				a, b := j, (j+1)%3
				if ((sx[b]-sx[a])*(py-sy[a])-(sy[b]-sy[a])*(px-sx[a]))*area < 0 {
					in = false
				}
			}
			if in {
				add(x, y, 1)
			}
		}
	}
}

type studioEnt struct {
	on     bool
	origin [3]float64
	studio *Studio
	amt    float64
	rate   float64
	opaque bool // render mode normal: a solid prop (drawn and depth-tested per triangle), not additive particles
}
