package mapkit

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
)

// Studio model (.mdl, GoldSrc version 10) limits the game's renderer is built around.
const (
	MDLMaxVerts     = 2048 // vertices in one submodel (bodypart)
	MDLMaxBones     = 128
	MDLMaxBodyparts = 32
	mdlMaxFrames    = 255 // one animation run per channel holds at most 255 frames
)

// Studio texture flags.
const (
	MDLFullbright = 4 // drawn unlit (HL25 and later; older builds light it from the floor under the entity)
)

// MDLVert is one corner of a triangle strip: the bone it rides on, its position in the model at frame 0 (bone
// positions are relative to their frame-0 pose), its texture coordinates in texels and its normal.
type MDLVert struct {
	Bone int
	Pos  V3
	S, T int
	N    V3 // the vertex normal (for the game's model lighting); zero means straight up
}

// MDLStrip is a GL triangle strip: triangle i is corners i, i+1, i+2.
type MDLStrip []MDLVert

// MDLPart is one bodypart (a single submodel, always shown). It may hold at most MDLMaxVerts distinct vertices.
type MDLPart []MDLStrip

// StudioModel is a minimal studio model for animated particle fields: bones that only translate (no rotation,
// no parents), one looping sequence, one 8-bit texture, and triangle strips. A sequence of n frames plays
// frames 0 .. n-1 and wraps, so frame n-1 should be the same pose as frame 0 (or an equivalent one) for a
// seamless loop. The game picks the frame from its clock, so every entity showing the model runs in step.
type StudioModel struct {
	Name   string
	FPS    float64
	Frames int
	Bones  [][]V3 // Bones[b][f]: bone b's offset at frame f
	Tex    MDLTexture
	Parts  []MDLPart
}

// MDLTexture is the model's only texture: w*h palette indices.
type MDLTexture struct {
	Name  string
	W, H  int
	Pix   []byte
	Pal   [256][3]uint8
	Flags int
}

var (
	errMDLBones  = errors.New("mdl: bad bone count")
	errMDLFrames = errors.New("mdl: bad frame count")
	errMDLParts  = errors.New("mdl: bad bodypart count")
	errMDLVerts  = errors.New("mdl: too many vertices in a bodypart")
	errMDLRef    = errors.New("mdl: strip refers to a missing bone")
	errMDLStrip  = errors.New("mdl: strip too short or too long")
	errMDLTex    = errors.New("mdl: texture size")
	errMDLAnim   = errors.New("mdl: animation data too large")
)

type mdlBuf struct {
	b   []byte
	hdr int // where the header's 26 count/index fields start
}

// set fills in header field i (numbones = 0, boneindex = 1, ...).
func (w *mdlBuf) set(i, v int) { w.setI32(w.hdr+4*i, v) }

func (w *mdlBuf) i32(v int) { w.b = binary.LittleEndian.AppendUint32(w.b, uint32(int32(v))) } //nolint:gosec // format fields are int32
func (w *mdlBuf) f32(v float64) {
	w.b = binary.LittleEndian.AppendUint32(w.b, math.Float32bits(float32(v)))
}
func (w *mdlBuf) i16(v int) { w.b = binary.LittleEndian.AppendUint16(w.b, uint16(int16(v))) } //nolint:gosec // format fields are int16
func (w *mdlBuf) v3(v V3)   { w.f32(v[0]); w.f32(v[1]); w.f32(v[2]) }
func (w *mdlBuf) align() {
	for len(w.b)%4 != 0 {
		w.b = append(w.b, 0)
	}
}
func (w *mdlBuf) setI32(at, v int) { binary.LittleEndian.PutUint32(w.b[at:], uint32(int32(v))) } //nolint:gosec // as i32
func (w *mdlBuf) name(s string, n int) {
	b := make([]byte, n)
	copy(b[:n-1], s)
	w.b = append(w.b, b...)
}

// Bounds is the box every vertex covers over the whole animation.
func (m *StudioModel) Bounds() (lo, hi V3) {
	lo, hi = V3{math.Inf(1), math.Inf(1), math.Inf(1)}, V3{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, part := range m.Parts {
		for _, st := range part {
			for _, v := range st {
				for _, off := range m.Bones[v.Bone] {
					for k := range 3 {
						lo[k] = math.Min(lo[k], v.Pos[k]+off[k])
						hi[k] = math.Max(hi[k], v.Pos[k]+off[k])
					}
				}
			}
		}
	}
	return lo, hi
}

func (m *StudioModel) check() error {
	if len(m.Bones) == 0 || len(m.Bones) > MDLMaxBones {
		return fmt.Errorf("%w: %d", errMDLBones, len(m.Bones))
	}
	if m.Frames < 2 || m.Frames > mdlMaxFrames {
		return fmt.Errorf("%w: %d", errMDLFrames, m.Frames)
	}
	for _, b := range m.Bones {
		if len(b) != m.Frames {
			return fmt.Errorf("%w: a bone has %d frames, not %d", errMDLFrames, len(b), m.Frames)
		}
	}
	if len(m.Parts) == 0 || len(m.Parts) > MDLMaxBodyparts {
		return fmt.Errorf("%w: %d", errMDLParts, len(m.Parts))
	}
	if m.Tex.W <= 0 || m.Tex.H <= 0 || len(m.Tex.Pix) != m.Tex.W*m.Tex.H {
		return errMDLTex
	}
	for _, part := range m.Parts {
		for _, st := range part {
			if len(st) < 3 || len(st) > 32767 {
				return errMDLStrip
			}
			for _, v := range st {
				if v.Bone < 0 || v.Bone >= len(m.Bones) {
					return errMDLRef
				}
			}
		}
	}
	return nil
}

// Header fields, in order, after the bounding boxes and flags.
const (
	fNumBones = iota
	fBoneIndex
	fNumBoneCtl
	fBoneCtlIndex
	fNumHitbox
	fHitboxIndex
	fNumSeq
	fSeqIndex
	fNumSeqGroups
	fSeqGroupIndex
	fNumTex
	fTexIndex
	fTexDataIndex
	fNumSkinRef
	fNumSkinFam
	fSkinIndex
	fNumBodyparts
	fBodypartIndex
)

// chan3 is one bone's translation channels: value = base + scale * stored short.
type chan3 struct{ base, scale [3]float64 }

type vkey struct {
	bone int
	pos  [3]float32
}

// Encode returns the model as .mdl bytes.
func (m *StudioModel) Encode() ([]byte, error) {
	if err := m.check(); err != nil {
		return nil, err
	}
	lo, hi := m.Bounds()
	w := &mdlBuf{}
	// header (244 bytes); the index fields are patched once their blocks are placed
	w.b = append(w.b, "IDST"...)
	w.i32(10)
	w.name(m.Name, 64)
	w.i32(0) // length, patched
	w.v3(V3{})
	w.v3(lo)
	w.v3(hi)
	w.v3(lo)
	w.v3(hi)
	w.i32(0) // flags
	w.hdr = len(w.b)
	for range 26 {
		w.i32(0)
	}

	ch := w.bones(m)

	animAt := w.sequence(m, lo, hi)

	// animation: one mstudioanim_t (6 offsets) per bone, then the value runs; offsets are relative to each
	// bone's own entry and must fit in 16 bits
	w.align()
	w.setI32(animAt, len(w.b))
	if err := w.anim(m, ch); err != nil {
		return nil, err
	}

	// texture and skin table
	w.align()
	w.set(fNumTex, 1)
	w.set(fTexIndex, len(w.b))
	texAt := len(w.b)
	w.name(m.Tex.Name, 64)
	w.i32(m.Tex.Flags)
	w.i32(m.Tex.W)
	w.i32(m.Tex.H)
	w.i32(0) // index, patched
	w.set(fNumSkinRef, 1)
	w.set(fNumSkinFam, 1)
	w.set(fSkinIndex, len(w.b))
	w.i16(0)
	w.align()

	// bodyparts, each with one submodel and one mesh
	np := len(m.Parts)
	w.set(fNumBodyparts, np)
	w.set(fBodypartIndex, len(w.b))
	bpAt := len(w.b)
	w.b = append(w.b, make([]byte, 76*np)...)
	modAt := len(w.b)
	w.b = append(w.b, make([]byte, 112*np)...)
	for pi, part := range m.Parts {
		if err := w.part(pi, part, bpAt, modAt); err != nil {
			return nil, err
		}
	}

	// texture pixels and palette
	w.align()
	w.set(fTexDataIndex, len(w.b))
	w.setI32(texAt+76, len(w.b))
	w.b = append(w.b, m.Tex.Pix...)
	for _, c := range m.Tex.Pal {
		w.b = append(w.b, c[0], c[1], c[2])
	}
	w.align()
	w.setI32(72, len(w.b))
	return w.b, nil
}

// bones writes the bones (unparented, translation animated, no rotation) and returns their channels.
func (w *mdlBuf) bones(m *StudioModel) []chan3 {
	nb := len(m.Bones)
	ch := make([]chan3, nb)
	// bones: unparented, translation channels animated, no rotation
	w.set(fNumBones, nb)
	w.set(fBoneIndex, len(w.b))
	for b, frames := range m.Bones {
		for k := range 3 {
			mn, mx := math.Inf(1), math.Inf(-1)
			for _, p := range frames {
				mn, mx = math.Min(mn, p[k]), math.Max(mx, p[k])
			}
			ch[b].base[k] = (mn + mx) / 2
			if mx > mn {
				ch[b].scale[k] = (mx - mn) / 2 / 32000
			}
		}
		w.name(fmt.Sprintf("flakes%03d", b), 32)
		w.i32(-1) // parent
		w.i32(0)  // flags
		for range 6 {
			w.i32(-1) // no bone controllers
		}
		w.v3(V3(ch[b].base))
		w.v3(V3{})
		w.v3(V3(ch[b].scale))
		w.v3(V3{})
	}
	return ch
}

// sequence writes the one looping sequence (group 0) and returns where its animindex field is.
func (w *mdlBuf) sequence(m *StudioModel, lo, hi V3) (animAt int) {
	// one looping sequence in sequence group 0
	w.set(fNumSeq, 1)
	w.set(fSeqIndex, len(w.b))
	seq := len(w.b)
	w.name("fall", 32)
	w.f32(m.FPS)
	w.i32(1) // STUDIO_LOOPING
	w.i32(0) // activity
	w.i32(0) // actweight
	w.i32(0) // numevents
	w.i32(0) // eventindex
	w.i32(m.Frames)
	w.i32(0) // numpivots
	w.i32(0) // pivotindex
	w.i32(0) // motiontype
	w.i32(0) // motionbone
	w.v3(V3{})
	w.i32(0) // automoveposindex
	w.i32(0) // automoveangleindex
	w.v3(lo)
	w.v3(hi)
	w.i32(1) // numblends
	animAt = len(w.b)
	w.i32(0) // animindex, patched
	for range 2 {
		w.i32(0) // blendtype
	}
	for range 4 {
		w.f32(0) // blendstart, blendend
	}
	for range 6 {
		w.i32(0) // blendparent, seqgroup, entrynode, exitnode, nodeflags, nextseq
	}
	if len(w.b)-seq != 176 {
		panic("mdl: sequence descriptor size")
	}
	w.set(fNumSeqGroups, 1)
	w.set(fSeqGroupIndex, len(w.b))
	w.name("default", 32)
	w.name("", 64)
	w.i32(0)
	w.i32(0)
	return animAt
}

// anim writes the bones' translation channels as single runs of m.Frames values.
func (w *mdlBuf) anim(m *StudioModel, ch []chan3) error {
	anim := len(w.b)
	w.b = append(w.b, make([]byte, 12*len(m.Bones))...)
	for b, frames := range m.Bones {
		for k := range 3 {
			if ch[b].scale[k] == 0 {
				continue
			}
			off := len(w.b) - (anim + 12*b)
			if off > 0xffff {
				return errMDLAnim
			}
			binary.LittleEndian.PutUint16(w.b[anim+12*b+2*k:], uint16(off)) //nolint:gosec // checked above
			w.b = append(w.b, byte(m.Frames), byte(m.Frames))               //nolint:gosec // valid, total: check() caps frames at 255
			for _, p := range frames {
				w.i16(int(math.Round((p[k] - ch[b].base[k]) / ch[b].scale[k])))
			}
		}
	}
	return nil
}

// part writes bodypart pi: its vertices, normals and strips, then fills in its submodel and bodypart entries.
func (w *mdlBuf) part(pi int, part MDLPart, bpAt, modAt int) error {
	idx := map[vkey]int{}
	var verts []vkey
	var norms []V3
	for _, st := range part {
		for _, v := range st {
			k := vkey{v.Bone, [3]float32{float32(v.Pos[0]), float32(v.Pos[1]), float32(v.Pos[2])}}
			if _, ok := idx[k]; !ok {
				idx[k] = len(verts)
				verts = append(verts, k)
				n := v.N
				if n == (V3{}) {
					n = V3{0, 0, 1}
				}
				norms = append(norms, n)
			}
		}
	}
	if len(verts) > MDLMaxVerts {
		return fmt.Errorf("%w: %d", errMDLVerts, len(verts))
	}
	// vertex bones, normal bones (one normal per vertex), positions, normals
	vinfo := len(w.b)
	for _, v := range verts {
		w.b = append(w.b, byte(v.bone)) //nolint:gosec // check() keeps bones under 128
	}
	w.align()
	ninfo := len(w.b)
	for _, v := range verts {
		w.b = append(w.b, byte(v.bone)) //nolint:gosec // check() keeps bones under 128
	}
	w.align()
	vpos := len(w.b)
	radius := 0.0
	for _, v := range verts {
		p := V3{float64(v.pos[0]), float64(v.pos[1]), float64(v.pos[2])}
		w.v3(p)
		radius = math.Max(radius, p.Norm())
	}
	npos := len(w.b)
	for _, n := range norms {
		w.v3(n)
	}
	tris := 0
	cmds := len(w.b)
	for _, st := range part {
		w.i16(len(st))
		for _, v := range st {
			k := vkey{v.Bone, [3]float32{float32(v.Pos[0]), float32(v.Pos[1]), float32(v.Pos[2])}}
			w.i16(idx[k])
			w.i16(idx[k])
			w.i16(v.S)
			w.i16(v.T)
		}
		tris += len(st) - 2
	}
	w.i16(0)
	w.align()
	mesh := len(w.b)
	w.i32(tris)
	w.i32(cmds)
	w.i32(0) // skinref
	w.i32(len(verts))
	w.i32(0) // normindex
	// submodel
	mo := modAt + 112*pi
	copy(w.b[mo:], fmt.Sprintf("flakes%02d", pi))
	vals := []int{0, 0, 1, mesh, len(verts), vinfo, vpos, len(verts), ninfo, npos, 0, 0}
	for i, v := range vals {
		if i == 1 {
			binary.LittleEndian.PutUint32(w.b[mo+64+4*i:], math.Float32bits(float32(radius)))
			continue
		}
		w.setI32(mo+64+4*i, v)
	}
	// bodypart
	bo := bpAt + 76*pi
	copy(w.b[bo:], fmt.Sprintf("part%02d", pi))
	w.setI32(bo+64, 1)
	w.setI32(bo+68, 1)
	w.setI32(bo+72, mo)
	return nil
}

// WriteMDL writes the model to path.
func (m *StudioModel) WriteMDL(path string) error {
	b, err := m.Encode()
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
