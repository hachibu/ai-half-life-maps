package renderer

import (
	"math"

	"halflifemaps/tools/bspfile"
)

// Texture and lightmap filtering the way the game's OpenGL renderer draws them, so previews look like the game
// rather than like raw pixels:
//
//   - textures: mipmaps the game builds from each texture (box-filtered halvings), sampled bilinearly in the
//     two nearest levels and blended between them (trilinear), the level picked from how many texels a pixel
//     covers, allowing up to 16:1 anisotropy on surfaces seen at a slant (HL25's default texture filtering);
//   - lightmaps: bilinear between the light samples (one every 16 texels), not a flat square per sample.
//
// See-through ({name) textures keep nearest sampling, so their holes stay where the game's alpha test puts them.

const maxAniso = 16

type mipLevel struct {
	w, h int
	rgb  []float32 // w*h*3
}

// mipChain builds tex's mip levels down to 1 x 1 (each level averages 2 x 2 texels of the one above).
func mipChain(tex *bspfile.Texture) []mipLevel {
	w, h := tex.W, tex.H
	l0 := mipLevel{w, h, make([]float32, 3*w*h)}
	for i, p := range tex.Pixels {
		c := tex.Palette[p]
		l0.rgb[3*i], l0.rgb[3*i+1], l0.rgb[3*i+2] = float32(c[0]), float32(c[1]), float32(c[2])
	}
	out := []mipLevel{l0}
	for w > 1 || h > 1 {
		prev := out[len(out)-1]
		nw, nh := max(w/2, 1), max(h/2, 1)
		l := mipLevel{nw, nh, make([]float32, 3*nw*nh)}
		for y := range nh {
			for x := range nw {
				for c := range 3 {
					var s float32
					for _, d := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
						sx, sy := min(2*x+d[0], prev.w-1), min(2*y+d[1], prev.h-1)
						s += prev.rgb[3*(sy*prev.w+sx)+c]
					}
					l.rgb[3*(y*nw+x)+c] = s / 4
				}
			}
		}
		out = append(out, l)
		w, h = nw, nh
	}
	return out
}

// bilinear samples level l at texture coordinates (s, t) given in level-0 texels, wrapping at the edges.
func (l mipLevel) bilinear(s, t float64, w0, h0 int) [3]float64 {
	u := s*float64(l.w)/float64(w0) - 0.5
	v := t*float64(l.h)/float64(h0) - 0.5
	x0, y0 := math.Floor(u), math.Floor(v)
	fx, fy := u-x0, v-y0
	xa, ya := pyMod(int(x0), l.w), pyMod(int(y0), l.h)
	xb, yb := (xa+1)%l.w, (ya+1)%l.h
	var out [3]float64
	for c := range 3 {
		a := float64(l.rgb[3*(ya*l.w+xa)+c])*(1-fx) + float64(l.rgb[3*(ya*l.w+xb)+c])*fx
		b := float64(l.rgb[3*(yb*l.w+xa)+c])*(1-fx) + float64(l.rgb[3*(yb*l.w+xb)+c])*fx
		out[c] = a*(1-fy) + b*fy
	}
	return out
}

// lod is the mip level (fractional) for a pixel: minor and major are how many texels one pixel spans across and
// along the slant of the surface.
func lod(minor, major float64) float64 {
	return math.Max(0, math.Log2(math.Max(minor, major/maxAniso)))
}

// texel is the filtered texture colour at (s, t) for mip level lv.
func texel(mips []mipLevel, s, t, lv float64) [3]float64 {
	w0, h0 := mips[0].w, mips[0].h
	l0 := min(int(lv), len(mips)-1)
	a := mips[l0].bilinear(s, t, w0, h0)
	fr := lv - float64(int(lv))
	if fr == 0 || l0+1 >= len(mips) {
		return a
	}
	b := mips[l0+1].bilinear(s, t, w0, h0)
	return [3]float64{a[0]*(1-fr) + b[0]*fr, a[1]*(1-fr) + b[1]*fr, a[2]*(1-fr) + b[2]*fr}
}

// faceLightmap composites the baked RGB planes in their stored order. Each listed style occupies a
// full plane, including a light that starts off. Style 255 terminates the list.
func faceLightmap(face bspfile.Face, ex *bspfile.Extent, data []byte, scales *[256]float64) *lightmap {
	if ex == nil || face.LightOfs < 0 {
		return nil
	}
	w, h := ex.Size[0]/16+1, ex.Size[1]/16+1
	lm := &lightmap{smin: ex.Min[0], tmin: ex.Min[1], w: w, h: h, rgb: make([][3]float64, w*h)}
	offset, stride := int(face.LightOfs), len(lm.rgb)*3
	for _, style := range face.Styles {
		if style == 255 || offset > len(data)-stride {
			break
		}
		plane := data[offset : offset+stride]
		offset += stride
		scale := scales[style]
		if scale == 0 {
			continue
		}
		for i := range lm.rgb {
			for c := range 3 {
				lm.rgb[i][c] = min(255, lm.rgb[i][c]+float64(plane[i*3+c])*scale)
			}
		}
	}
	return lm
}

// light is the lightmap colour at (s, t), bilinear between samples (sample i sits at s = smin + 16 i).
func (lm *lightmap) light(s, t float64) [3]float64 {
	u := math.Min(math.Max((s-float64(lm.smin))/16, 0), float64(lm.w-1))
	v := math.Min(math.Max((t-float64(lm.tmin))/16, 0), float64(lm.h-1))
	xa, ya := int(u), int(v)
	xb, yb := min(xa+1, lm.w-1), min(ya+1, lm.h-1)
	fx, fy := u-float64(xa), v-float64(ya)
	var out [3]float64
	for c := range 3 {
		a := lm.rgb[ya*lm.w+xa][c]*(1-fx) + lm.rgb[ya*lm.w+xb][c]*fx
		b := lm.rgb[yb*lm.w+xa][c]*(1-fx) + lm.rgb[yb*lm.w+xb][c]*fx
		out[c] = a*(1-fy) + b*fy
	}
	return out
}

// shadeFiltered is a pixel's colour: the filtered texture times the filtered light (128 = full brightness, as
// in shade).
// soff scrolls the texture (not the light) for scroll* textures.
func shadeFiltered(mips []mipLevel, lm *lightmap, s, t, soff, lv float64) [3]float64 {
	c := texel(mips, s+soff, t, lv)
	if lm == nil {
		return [3]float64{}
	}
	l := lm.light(s, t)
	return [3]float64{c[0] * l[0] / 128, c[1] * l[1] / 128, c[2] * l[2] / 128}
}

// buildMips makes every texture's mip chain.
func buildMips(m *bspfile.BSP) map[*bspfile.Texture][]mipLevel {
	out := make(map[*bspfile.Texture][]mipLevel, len(m.Textures))
	for i := range m.Textures {
		if tx := &m.Textures[i]; tx.W > 0 && len(tx.Pixels) == tx.W*tx.H {
			out[tx] = mipChain(tx)
		}
	}
	return out
}

// pixelLOD is the mip level for the pixel whose view ray meets a face (normal n) at parameter tt, on a texture
// of rho texels per unit: one pixel spans about tt units across the ray, 1/cos(slant) times that along it.
func pixelLOD(rho, tt float64, ray, n [3]float64) float64 {
	minor := rho * tt
	cosv := math.Abs(dotM(ray, n)) / norm3(ray)
	return lod(minor, minor/math.Max(cosv, 1e-3))
}

// faceMips is the mip chain to filter tex with, or nil to draw it unfiltered (Raw, or a see-through texture).
func (r *Renderer) faceMips(tex *bspfile.Texture, cutout bool) []mipLevel {
	if r.Raw || cutout {
		return nil
	}
	return r.mips[tex]
}

// shadePixel is a face pixel's colour, filtered when mips is set; hole is a see-through texel.
func shadePixel(mips []mipLevel, tex *bspfile.Texture, lm *lightmap, s, t, soff float64, cutout bool, lv float64) ([3]float64, bool) {
	if mips != nil {
		return shadeFiltered(mips, lm, s, t, soff, lv), false
	}
	return shade(tex, lm, s, t, soff, cutout)
}
