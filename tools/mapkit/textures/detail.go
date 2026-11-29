package textures

import (
	"hash/fnv"
	"math"
	"math/rand/v2"

	"halflifemaps/tools/mapkit/paint"
)

// Helpers for detailed textures: noise that tiles, per-texture random generators, colour mixing. A texture drawn
// with its own generator (Seeded) looks the same whatever is drawn before it; one drawn from the shared RNG
// changes whenever an earlier texture changes how many numbers it takes.

// Seeded is a random generator for one texture, from its name (or any key).
func Seeded(key string) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	return rand.New(rand.NewPCG(h.Sum64(), 0x7e47)) //nolint:gosec // repeatable art, not security
}

// TileNoise is smooth noise in 0..1 that wraps at the edges of a w x h tile: octaves of value noise on lattices of
// cx x cy cells, then twice as many each octave, each half as strong. Unequal cx and cy stretch it (grain, streaks).
func TileNoise(r *rand.Rand, w, h, cx, cy, octaves int) *paint.Field {
	f := paint.NewField(w, h)
	amp, total := 1.0, 0.0
	for o := range octaves {
		nx, ny := cx<<o, cy<<o
		lat := make([]float64, nx*ny)
		for i := range lat {
			lat[i] = r.Float64()
		}
		at := func(i, j int) float64 { return lat[(j%ny)*nx+i%nx] }
		for y := range h {
			gy := float64(y) * float64(ny) / float64(h)
			j := int(gy)
			ty := ease(gy - float64(j))
			for x := range w {
				gx := float64(x) * float64(nx) / float64(w)
				i := int(gx)
				tx := ease(gx - float64(i))
				top := at(i, j)*(1-tx) + at(i+1, j)*tx
				bot := at(i, j+1)*(1-tx) + at(i+1, j+1)*tx
				f.V[y*w+x] += amp * (top*(1-ty) + bot*ty)
			}
		}
		total += amp
		amp *= 0.5
	}
	return f.Mul(1 / total)
}

func ease(t float64) float64 { return t * t * (3 - 2*t) }

// Smooth is 0 below e0, 1 above e1 and eases between.
func Smooth(e0, e1, v float64) float64 { return ease(min(max((v-e0)/(e1-e0), 0), 1)) }

// Mix is a + (b - a) * t.
func Mix(a, b paint.Col, t float64) paint.Col {
	return paint.Col{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

// Paint draws a w x h texture from a colour per pixel.
func Paint(w, h int, px func(x, y int) paint.Col) *paint.Canvas {
	a := paint.NewArr(w, h)
	for y := range h {
		for x := range w {
			a.SetPx(x, y, px(x, y))
		}
	}
	return a.Canvas()
}

// wrap is x mod n in [0, n).
func wrap(x, n int) int { return (x%n + n) % n }

// Wood is boards of wood with grain: size x size px, boards gap px wide running along x (along y if vertical),
// each board its own shade, a dark seam between boards and butt joints at random places.
func Wood(key string, c0, c1 paint.Col, vertical bool, size, gap int) Draw {
	return func() *paint.Canvas {
		r := Seeded("wood " + key)
		grain := TileNoise(r, size, size, 2, 16, 3) // long along the board, fine across
		knots := TileNoise(r, size, size, 4, 4, 2)
		fine := TileNoise(r, size, size, 8, 64, 1)
		boards := size / gap
		shade := make([]float64, boards)
		joint := make([]int, boards)
		for i := range boards {
			shade[i] = 0.8 + 0.35*r.Float64()
			joint[i] = r.IntN(size)
		}
		img := Paint(size, size, func(x, y int) paint.Col {
			b := y / gap
			yy := y % gap
			// grain lines: rings from the stretched noise, pulled around knots
			g := grain.At(x, y)*14 + 3*knots.At(x, y) + float64(b)*0.37
			line := Smooth(0.7, 0.95, 0.5+0.5*math.Sin(2*math.Pi*g)) // thin dark grain lines
			t := 0.55*fine.At(x, y) + 0.35*grain.At(x, y) + 0.1*r.Float64()
			c := Mix(c0, c1, t).Scale(shade[b] * (1 - 0.28*line))
			switch {
			case yy < 2: // seam
				c = c.Scale(0.45)
			case yy == 2:
				c = c.Scale(1.08)
			case yy == gap-1:
				c = c.Scale(0.8)
			}
			if d := wrap(x-joint[b], size); d < 2 { // butt joint
				c = c.Scale(0.5)
			} else if (d == 6 || d == size-5) && (yy == 5 || yy == gap-5) { // nail heads
				c = c.Scale(0.55)
			}
			return c
		})
		if vertical {
			return img.Rotate90()
		}
		return img
	}
}

// Concrete is cast concrete: aggregate speckle, water stains, a few hairline cracks and joints every step px.
func Concrete(key string, c0, c1 paint.Col, size, step int) Draw {
	return func() *paint.Canvas {
		r := Seeded("concrete " + key)
		stain := TileNoise(r, size, size, 3, 3, 4)
		mid := TileNoise(r, size, size, 12, 12, 2)
		crack := TileNoise(r, size, size, 5, 5, 3)
		return Paint(size, size, func(x, y int) paint.Col {
			t := 0.45*stain.At(x, y) + 0.3*mid.At(x, y) + 0.25*r.Float64()
			c := Mix(c0, c1, t)
			if r.Float64() < 0.03 { // aggregate
				c = c.Scale(0.75 + 0.5*r.Float64())
			}
			if math.Abs(crack.At(x, y)-0.5) < 0.006 { // hairline crack along a contour of the noise
				c = c.Scale(0.6)
			}
			if x%step < 2 || y%step < 2 {
				c = c.Scale(0.6)
			}
			return c
		})
	}
}

// LapSiding is horizontal lap siding: boards 16 px tall with a shadow under each lap, faint grain and weathering.
func LapSiding(key string, c0, c1 paint.Col) Draw {
	return func() *paint.Canvas {
		r := Seeded("siding " + key)
		grain := TileNoise(r, 128, 128, 2, 32, 2)
		weather := TileNoise(r, 128, 128, 4, 2, 3)
		return Paint(128, 128, func(x, y int) paint.Col {
			yy := y % 16
			t := 0.55 + 0.2*grain.At(x, y) + 0.25*weather.At(x, y)
			c := Mix(c0, c1, t)
			switch {
			case yy < 2: // shadow under the lap above
				c = c.Scale(0.5)
			case yy < 4:
				c = c.Scale(0.8)
			case yy > 12: // lower edge catches the light
				c = c.Scale(1.06)
			}
			return c
		})
	}
}

// Fabric is upholstery: a fine weave, worn patches and cushion seams every seam px.
func Fabric(key string, c0, c1 paint.Col, size, seam int) Draw {
	return func() *paint.Canvas {
		r := Seeded("fabric " + key)
		wear := TileNoise(r, size, size, 3, 3, 3)
		return Paint(size, size, func(x, y int) paint.Col {
			weave := 0.0
			if (x+y)%2 == 0 {
				weave = 0.12
			}
			c := Mix(c0, c1, 0.45+weave+0.3*wear.At(x, y)+0.1*r.Float64())
			if dx, dy := x%seam, y%seam; dx < 2 || dy < 2 {
				c = c.Scale(0.6)
			} else if dx < 5 || dy < 5 {
				c = c.Scale(0.88) // cushion edge rolls away from the light
			}
			return c
		})
	}
}

// Brushed is brushed metal sheet: streaks along x, panel seams every panel px with rivets beside them.
func Brushed(key string, c0, c1 paint.Col, size, panel int) Draw {
	return func() *paint.Canvas {
		r := Seeded("metal " + key)
		streak := TileNoise(r, size, size, 1, 32, 2)
		dents := TileNoise(r, size, size, 4, 4, 3)
		return Paint(size, size, func(x, y int) paint.Col {
			c := Mix(c0, c1, 0.5*streak.At(x, y)+0.35*dents.At(x, y)+0.15*r.Float64())
			px, py := x%panel, y%panel
			switch {
			case px == 0 || py == 0:
				c = c.Scale(0.45)
			case px == 1 || py == 1:
				c = c.Scale(1.2)
			case (px == 5 || px == panel-5) && py%16 == 8: // rivets
				c = c.Scale(1.35)
			case (px == 6 || px == panel-4) && py%16 == 9:
				c = c.Scale(0.6)
			}
			return c
		})
	}
}

// Plaster is a painted plaster ceiling or wall: a soft stipple and faint trowel marks.
func Plaster(key string, c0, c1 paint.Col, size int) Draw {
	return func() *paint.Canvas {
		r := Seeded("plaster " + key)
		trowel := TileNoise(r, size, size, 3, 2, 3)
		stip := TileNoise(r, size, size, 32, 32, 1)
		return Paint(size, size, func(x, y int) paint.Col {
			return Mix(c0, c1, 0.55+0.2*trowel.At(x, y)+0.15*stip.At(x, y)+0.1*r.Float64())
		})
	}
}
