package main

import (
	"math"
	"math/rand/v2"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Detailed ground and close-up textures: about one texel per map unit where players walk, drawn so they tile
// without seams. Each one first runs the drawing it replaced and throws it away: those drawings take numbers from
// random generators the later textures share, so skipping them would change every texture after them.

const detailN = 256 // ground tiles: 256 px at scale 1 = 256 units

// tileNoise is smooth noise in 0..1 that wraps at the edges: octaves of value noise on lattices of cells, 2*cells,
// ... cells across the n x n tile.
func tileNoise(r *rand.Rand, n, cells, octaves int) *paint.Field {
	f := paint.NewField(n, n)
	amp, total := 1.0, 0.0
	for o := range octaves {
		c := cells << o
		lat := make([]float64, c*c)
		for i := range lat {
			lat[i] = r.Float64()
		}
		at := func(i, j int) float64 { return lat[((j%c+c)%c)*c+(i%c+c)%c] }
		for y := range n {
			gy := float64(y) * float64(c) / float64(n)
			j := int(gy)
			ty := gy - float64(j)
			ty = ty * ty * (3 - 2*ty)
			for x := range n {
				gx := float64(x) * float64(c) / float64(n)
				i := int(gx)
				t := gx - float64(i)
				t = t * t * (3 - 2*t)
				top := at(i, j)*(1-t) + at(i+1, j)*t
				bot := at(i, j+1)*(1-t) + at(i+1, j+1)*t
				f.V[y*n+x] += amp * (top*(1-ty) + bot*ty)
			}
		}
		total += amp
		amp *= 0.5
	}
	return f.Mul(1 / total)
}

func smooth(e0, e1, v float64) float64 {
	t := min(max((v-e0)/(e1-e0), 0), 1)
	return t * t * (3 - 2*t)
}

func mix(a, b col, t float64) col {
	return col{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

// snowDetail is ground snow: soft drifts, wind ripples, fine grain and a few glints. The range stops short of
// white so lighting still shows.
func snowDetail(seed uint64, old tx.Draw) tx.Draw {
	return func() *paint.Canvas {
		old()
		r := seeded(seed + 100)
		const n = detailN
		drift := tileNoise(r, n, 2, 3)
		ripple := tileNoise(r, n, 16, 2)
		a := paint.NewArr(n, n)
		lo, hi := col{150, 160, 184}, col{220, 227, 240}
		for y := range n {
			for x := range n {
				v := 0.35*drift.At(x, y) + 0.3*ripple.At(x, y) + 0.35*r.Float64()
				c := mix(lo, hi, smooth(0.1, 0.9, v))
				if r.Float64() < 0.004 { // ice glints
					c = col{236, 240, 250}
				}
				a.SetPx(x, y, c)
			}
		}
		return a.Canvas()
	}
}

var roadDetailTex *paint.Canvas

// roadDetail is the snowy road with its tyre tracks running along the image's y axis. The tracks repeat every
// 64 px across (two lanes, two wheels each), so they sit in the lanes on every stretch of road: each one starts
// at a multiple of 64 units in texture space. Along a track the packed snow is churned into wet slush, worn
// through to asphalt in irregular patches; slush blotches and grain break up the rest.
func roadDetail() *paint.Canvas {
	if roadDetailTex != nil {
		return roadDetailTex
	}
	snowroad() // consumes the shared generators as before
	r := seeded(77)
	const n = detailN
	wobble := tileNoise(r, n, 4, 2) // tracks drift a little sideways along the road
	wear := tileNoise(r, n, 8, 3)   // where the tracks are worn through
	blot := tileNoise(r, n, 6, 3)   // slush between the tracks
	grain := tileNoise(r, n, 64, 1)
	width := tileNoise(r, n, 6, 2)   // tracks narrow and widen
	ragged := tileNoise(r, n, 32, 2) // frayed edges
	snowLo, snowHi := col{150, 156, 174}, col{206, 212, 226}
	slush := col{112, 114, 120}
	asphalt := col{44, 46, 52}
	a := paint.NewArr(n, n)
	for y := range n {
		for x := range n {
			// distance to the nearest track centre (32 mod 64), moved by the wobble
			u := float64(x) + 10*(wobble.At(x, y)-0.5)
			d := math.Abs(math.Mod(u-32+640, 64)-32) + 6*(ragged.At(x, y)-0.5)
			w0 := 3 + 8*width.At(x, y)
			track := 1 - smooth(w0, w0+5, d)
			w := wear.At(x, y)
			c := mix(snowLo, snowHi, 0.6*grain.At(x, y)+0.4*r.Float64())
			if b := smooth(0.6, 0.66, blot.At(x, y)+0.12*(ragged.At(x, y)-0.5)); b > 0 { // slush blotches off the tracks
				c = mix(c, slush.Scale(1.15), 0.7*b)
			}
			c = mix(c, mix(slush, slush.Scale(0.8), wear.At(x, y)), track)
			if bare := track * smooth(0.5, 0.56, w+0.1*(ragged.At(x, y)-0.5)); bare > 0 { // worn through to asphalt
				ag := 0.85 + 0.3*r.Float64() // aggregate speckle
				c = mix(c, asphalt.Scale(ag), bare)
			}
			a.SetPx(x, y, c)
		}
	}
	roadDetailTex = a.Canvas()
	return roadDetailTex
}

// roadDetailX is roadDetail with the tracks running along x.
func roadDetailX() *paint.Canvas {
	src := roadDetail()
	out := paint.NewCanvas(src.H, src.W, col{})
	for y := range src.H {
		for x := range src.W {
			copy(out.Pix[4*(x*out.W+y):4*(x*out.W+y)+4], src.Pix[4*(y*src.W+x):4*(y*src.W+x)+4])
		}
	}
	return out
}

// Keyboard texture: 128 x 48 px laid over the whole 28 x 10 unit keyboard top (see keyboardTex).
const kbW, kbH = 128, 48

// keyboard is a beige keyboard seen from above, spacebar at the bottom (the side facing the player): five rows of
// keys, a number pad, and three indicator lights.
func keyboard(old tx.Draw) tx.Draw {
	return func() *paint.Canvas {
		old()
		c := paint.NewCanvas(kbW, kbH, col{176, 172, 156})
		c.RectOutline(0, 0, kbW-1, kbH-1, col{120, 116, 104}, 1)
		key := func(x0, y0, w, h float64) {
			c.Rect(x0, y0, x0+w-1, y0+h-1, col{224, 220, 206})
			c.Rect(x0, y0+h-2, x0+w-1, y0+h-1, col{150, 146, 132}) // front edge shadow
		}
		// main block: rows of 6-px keys with 1-px gaps
		rows := []struct {
			x0 float64
			n  int
		}{{4, 13}, {6, 13}, {7, 12}, {9, 11}}
		for i, rw := range rows {
			y := 9 + float64(i)*7
			for k := range rw.n {
				key(rw.x0+float64(k)*7, y, 6, 6)
			}
		}
		for k := range 13 { // function row, slimmer
			key(4+float64(k)*7, 3, 6, 4)
		}
		y := 9 + 4*7.0 // bottom row: modifiers and the spacebar
		key(4, y, 9, 6)
		key(14, y, 9, 6)
		key(24, y, 46, 6)
		key(71, y, 9, 6)
		key(81, y, 9, 6)
		for row := range 5 { // number pad
			for k := range 4 {
				key(100+float64(k)*7, 9+float64(row)*7, 6, 6)
			}
		}
		for k, on := range []bool{true, false, true} { // lock lights
			lc := col{70, 90, 70}
			if on {
				lc = col{110, 230, 90}
			}
			c.Rect(104+float64(k)*7, 3, 105+float64(k)*7, 4, lc)
		}
		return c
	}
}

// keyboardTex fits the keyboard texture over the top of a keyboard centred at (kx, ky) that faces outward along
// (dx, dy) (towards the chair): keys read left to right for the seated player, spacebar nearest them.
func keyboardTex(kx, ky, dx, dy float64) mapkit.Tex {
	const length, depth = 28.0, 10.0
	u := mapkit.V3{-dy, dx, 0} // the player's right
	v := mapkit.V3{dx, dy, 0}  // towards the player: down the image
	su, sv := length/kbW, depth/kbH
	cu, cv := kx*u[0]+ky*u[1], kx*v[0]+ky*v[1]
	return mapkit.T("KEYBOARD").WithAxes(u, v).WithScale(su, sv).
		WithOU(-(cu - length/2) / su).WithOV(-(cv - depth/2) / sv)
}

// brickDetail is the chimney brick: thin mortar, each brick its own shade, a little grain.
func brickDetail(old tx.Draw) tx.Draw {
	return func() *paint.Canvas {
		old()
		r := seeded(31)
		a := paint.Colorize(tileNoise(r, 128, 16, 2), col{120, 50, 38}, col{168, 80, 60})
		mortar := col{176, 168, 150}
		for row, y := 0, 0; y < 128; row, y = row+1, y+16 {
			off := 16 * (row % 2)
			for x := off - 32; x < 128; x += 32 {
				f := 0.82 + 0.3*r.Float64()
				for yy := y; yy < y+16; yy++ {
					for xx := max(x, 0); xx < min(x+32, 128); xx++ {
						a.SetPx(xx, yy, a.Px(xx, yy).Scale(f))
					}
				}
				if x >= 0 {
					a.SetRect(x, y, x+2, y+16, mortar)
				}
			}
			a.SetRect(0, y, 128, y+2, mortar)
		}
		return a.Canvas()
	}
}
