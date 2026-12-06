// Package textures is the shared texture library (originally the Justin Con set): noise and colour helpers,
// the fonts, and base textures maps reuse by name. Every texture is drawn by code; nothing is copied.
package textures

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sync"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
)

// RNG feeds the base textures (and the maps that share it), seeded so builds are repeatable.
var RNG = rand.New(rand.NewPCG(42, 0)) //nolint:gosec // texture noise, not security

// Draw draws one texture.
type Draw = func() *paint.Canvas

// Noise is blurred noise stretched to 0..1 from RNG.
func Noise(w, h int, blur float64) *paint.Field { return paint.Noise(RNG, w, h, blur, 1) }

// Rand is uniform noise in [0, 1) from RNG.
func Rand(w, h int) *paint.Field { return paint.Random(RNG, w, h) }

// IntN is a random integer in [0, n) from RNG.
func IntN(n int) int { return RNG.IntN(n) }

var fonts = sync.OnceValues(func() (map[string]*paint.Font, error) {
	out := map[string]*paint.Font{}
	for key, file := range map[string]string{"bold": "Poppins-Bold.ttf", "mono": "DejaVuSansMono.ttf"} {
		p, err := mapkit.FontPath(file)
		if err != nil {
			return nil, err
		}
		if out[key], err = paint.LoadFont(p); err != nil {
			return nil, fmt.Errorf("font %s: %w", file, err)
		}
	}
	return out, nil
})

func face(key string, size float64) *paint.Face {
	f, err := fonts()
	if err != nil {
		panic(err) // the fonts ship with the repo; without them no texture with text can be drawn
	}
	return f[key].Face(size)
}

// Bold is Poppins Bold at size pixels.
func Bold(size float64) *paint.Face { return face("bold", size) }

// Mono is DejaVu Sans Mono at size pixels.
func Mono(size float64) *paint.Face { return face("mono", size) }

// Slabs is concrete slabs with joints every step pixels.
func Slabs(c0, c1 paint.Col, step int) Draw {
	return Concrete(fmt.Sprint(c0, c1, step), c0, c1, 128, step)
}

// Siding is horizontal lap siding.
func Siding(c0, c1 paint.Col) Draw { return LapSiding(fmt.Sprint(c0, c1), c0, c1) }

// brick is running-bond brick: thin mortar, each brick its own shade, a little grain.
func brick() *paint.Canvas {
	r := Seeded("brick")
	body := TileNoise(r, 128, 128, 16, 16, 2)
	shade := make([]float64, 64)
	for i := range shade {
		shade[i] = 0.82 + 0.3*r.Float64()
	}
	mortar := paint.Col{176, 168, 150}
	return Paint(128, 128, func(x, y int) paint.Col {
		row := y / 16
		bx := wrap(x+16*(row%2), 128)
		if y%16 < 2 || bx%32 < 2 {
			return mortar.Scale(0.92 + 0.12*r.Float64())
		}
		return Mix(paint.Col{120, 50, 38}, paint.Col{168, 80, 60}, body.At(x, y)).Scale(shade[row*4+bx/32])
	})
}

// Bricks is running-bond brick in the given colours (key keeps its grain apart from other bricks): thin mortar,
// each brick its own shade between c0 and c1, a little grain.
func Bricks(key string, c0, c1, mortar paint.Col) Draw {
	return func() *paint.Canvas {
		r := Seeded("bricks " + key)
		body := TileNoise(r, 128, 128, 16, 16, 2)
		shade := make([]float64, 64)
		for i := range shade {
			shade[i] = 0.84 + 0.26*r.Float64()
		}
		return Paint(128, 128, func(x, y int) paint.Col {
			row := y / 16
			bx := wrap(x+16*(row%2), 128)
			if y%16 < 2 || bx%32 < 2 {
				return mortar.Scale(0.92 + 0.12*r.Float64())
			}
			return Mix(c0, c1, body.At(x, y)).Scale(shade[row*4+bx/32])
		})
	}
}

// wallpaper is striped wallpaper with a small repeating motif between the stripes and a little age.
func wallpaper() *paint.Canvas {
	r := Seeded("wallpaper")
	age := TileNoise(r, 128, 128, 2, 3, 3)
	lo, hi := paint.Col{170, 150, 115}, paint.Col{215, 195, 160}
	return Paint(128, 128, func(x, y int) paint.Col {
		c := Mix(lo, hi, 0.75+0.2*age.At(x, y)+0.05*r.Float64())
		sx := x % 32
		switch {
		case sx < 3:
			c = c.Scale(0.85)
		case sx == 14 || sx == 15:
			c = c.Scale(1.05)
		}
		// motif: a small diamond centred between stripes, every 32 px down, offset on alternate columns
		cx, cy := 24, wrap(y+16*((x/32)%2), 32)
		if d := abs(sx-cx) + abs(cy-16); d == 4 || d == 1 {
			c = c.Scale(0.88)
		}
		return c
	})
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Planks is wooden boards gap pixels wide, size x size, turned upright if vertical.
func Planks(c0, c1 paint.Col, vertical bool, size, gap int) Draw {
	return Wood(fmt.Sprint(c0, c1, vertical, size, gap), c0, c1, vertical, size, gap)
}

// Flat is a texture of plain noise between two colours: noise(w, w, blur) * k + base.
func Flat(w int, blur, k, base float64, c0, c1 paint.Col) Draw {
	return func() *paint.Canvas {
		return paint.Colorize(Noise(w, w, blur).Mul(k).Plus(base), c0, c1).Canvas()
	}
}

// Solid is a texture of one colour.
func Solid(w, h int, c paint.Col) Draw {
	return func() *paint.Canvas { return paint.Full(w, h, c).Canvas() }
}

// ceiltile is acoustic ceiling tile: pinholes and fissures, a bevelled grid every 64 px.
func ceiltile() *paint.Canvas {
	r := Seeded("ceiltile")
	fis := TileNoise(r, 128, 128, 16, 16, 2)
	lo, hi := paint.Col{175, 172, 165}, paint.Col{215, 212, 205}
	return Paint(128, 128, func(x, y int) paint.Col {
		c := Mix(lo, hi, 0.7+0.2*r.Float64())
		if math.Abs(fis.At(x, y)-0.5) < 0.012 || r.Float64() < 0.02 {
			c = c.Scale(0.75)
		}
		gx, gy := x%64, y%64
		switch {
		case gx == 0 || gy == 0:
			c = paint.Col{120, 120, 120}
		case gx == 1 || gy == 1:
			c = c.Scale(0.85)
		case gx == 63 || gy == 63:
			c = c.Scale(1.06)
		}
		return c
	})
}

// fridge is an enamel fridge door: soft sheen, the freezer door gap and a handle.
func fridge() *paint.Canvas {
	r := Seeded("fridge")
	sheen := TileNoise(r, 64, 64, 1, 2, 2)
	return Paint(64, 64, func(x, y int) paint.Col {
		c := Mix(paint.Col{200, 205, 205}, paint.Col{238, 241, 241}, 0.6+0.4*sheen.At(x, y))
		switch {
		case y == 20 || y == 21:
			c = c.Scale(0.6)
		case y == 22:
			c = c.Scale(1.05)
		case x >= 54 && x < 57 && y >= 28 && y < 52:
			c = paint.Col{120, 120, 125}
			if x == 54 {
				c = paint.Col{175, 175, 180}
			}
		case x >= 54 && x < 57 && y >= 6 && y < 16:
			c = paint.Col{120, 120, 125}
		}
		return c
	})
}

// carpaint is glossy car paint: the sky reflected light at the top, darker below a crease line, metallic flake.
func carpaint(c paint.Col) Draw {
	return func() *paint.Canvas {
		r := Seeded(fmt.Sprint("car", c))
		ripple := TileNoise(r, 64, 64, 2, 4, 2)
		return Paint(64, 64, func(x, y int) paint.Col {
			t := 1 - float64(y)/64
			k := 0.6 + 0.35*t + 0.08*ripple.At(x, y)
			if y < 6 {
				k += 0.15 * float64(6-y) / 6 // highlight along the top edge
			}
			col := c.Scale(k)
			switch y {
			case 30:
				col = col.Scale(0.55)
			case 31:
				col = col.Scale(1.15)
			}
			if r.Float64() < 0.03 {
				col = col.Scale(1.15)
			}
			return col
		})
	}
}

// crt is the monitor casing: beige plastic with a fine texture and vent slots near the bottom.
func crt() *paint.Canvas {
	r := Seeded("crt")
	n := TileNoise(r, 64, 64, 16, 16, 1)
	return Paint(64, 64, func(x, y int) paint.Col {
		c := Mix(paint.Col{170, 160, 135}, paint.Col{215, 205, 180}, 0.75+0.15*n.At(x, y)+0.1*r.Float64())
		if y >= 46 && y < 52 && x%6 < 3 && x > 6 && x < 58 {
			c = c.Scale(0.55)
		}
		if y >= 56 {
			c = c.Scale(0.75)
		}
		return c
	})
}

func serverrack() *paint.Canvas {
	im := paint.NewCanvas(64, 128, paint.Col{15, 15, 18})
	leds := []paint.Col{{0, 255, 80}, {0, 160, 255}, {255, 170, 0}}
	for y := 4; y < 128; y += 12 {
		im.Rect(4, float64(y), 59, float64(y+9), paint.Col{35, 35, 40})
		for x := 8; x < 30; x += 5 {
			c := leds[IntN(3)]
			im.Set(x, y+4, c)
			im.Set(x+1, y+4, c)
		}
	}
	return im
}

// trim is painted wood trim: white paint over faint grain, brush strokes along x.
func trim() *paint.Canvas {
	r := Seeded("trim")
	grain := TileNoise(r, 64, 64, 1, 12, 3)
	return Paint(64, 64, func(x, y int) paint.Col {
		return Mix(paint.Col{200, 200, 195}, paint.Col{240, 240, 235}, 0.6+0.3*grain.At(x, y)+0.1*r.Float64())
	})
}

// carpet is commercial loop carpet: alternating loop rows, flecks, and a faint small diamond pattern.
func carpet() *paint.Canvas {
	r := Seeded("carpet")
	tone := TileNoise(r, 128, 128, 4, 4, 2)
	return Paint(128, 128, func(x, y int) paint.Col {
		t := 0.35 + 0.25*tone.At(x, y) + 0.25*r.Float64()
		if (x/2+y/2)%2 == 0 {
			t += 0.1
		}
		if d := abs(x%16-8) + abs(y%16-8); d == 6 {
			t += 0.18
		}
		c := Mix(paint.Col{30, 35, 55}, paint.Col{75, 80, 105}, t)
		if r.Float64() < 0.015 { // flecks
			c = paint.Col{120, 110, 90}
		}
		return c
	})
}

// table is a laminate table top: fine speckle and a darker edge band every 64 px.
func table() *paint.Canvas {
	r := Seeded("table")
	n := TileNoise(r, 128, 128, 6, 6, 3)
	return Paint(128, 128, func(x, y int) paint.Col {
		c := Mix(paint.Col{170, 170, 165}, paint.Col{205, 205, 200}, 0.5+0.3*n.At(x, y)+0.2*r.Float64())
		if r.Float64() < 0.04 {
			c = c.Scale(0.85)
		}
		return c
	})
}

// counter is a speckled stone-look counter top: mid grey with dark and light flecks, not salt and pepper.
func counter() *paint.Canvas {
	r := Seeded("counter")
	cloud := TileNoise(r, 128, 128, 4, 4, 3)
	return Paint(128, 128, func(x, y int) paint.Col {
		c := Mix(paint.Col{95, 93, 92}, paint.Col{140, 136, 132}, cloud.At(x, y))
		switch v := r.Float64(); {
		case v < 0.06:
			c = paint.Col{45, 44, 48}
		case v < 0.09:
			c = paint.Col{200, 195, 188}
		case v < 0.1:
			c = paint.Col{150, 110, 85}
		}
		return c
	})
}

// tire is rubber with tread blocks: grooves around and across.
func tire() *paint.Canvas {
	r := Seeded("tire")
	return Paint(32, 32, func(x, y int) paint.Col {
		c := Mix(paint.Col{22, 22, 22}, paint.Col{38, 38, 38}, r.Float64())
		if y%8 < 2 || (x+4*((y/8)%2))%8 < 1 {
			c = paint.Col{10, 10, 10}
		}
		return c
	})
}

// glossy is a dark or clear glossy surface: smooth, with two soft diagonal reflection bands.
func glossy(key string, n int, c0, c1 paint.Col) Draw {
	return func() *paint.Canvas {
		r := Seeded("glossy " + key)
		smudge := TileNoise(r, n, n, 2, 2, 3)
		return Paint(n, n, func(x, y int) paint.Col {
			d := float64(wrap(x+y, n)) / float64(n)
			band := math.Max(0, 1-math.Abs(d-0.3)*9) + 0.6*math.Max(0, 1-math.Abs(d-0.45)*16)
			return Mix(c0, c1, min(1, 0.25+0.35*smudge.At(x, y)+0.4*band))
		})
	}
}

var lib = map[string]Draw{
	"CONCRETE":   Concrete("CONCRETE", paint.Col{95, 95, 92}, paint.Col{150, 148, 142}, 128, 128),
	"BRICK":      brick,
	"TRIM":       trim,
	"WALLPAPER":  wallpaper,
	"WOODFLOOR":  Wood("WOODFLOOR", paint.Col{95, 60, 30}, paint.Col{165, 115, 65}, false, 128, 16),
	"BASEWALL":   Wood("BASEWALL", paint.Col{70, 45, 25}, paint.Col{135, 90, 50}, true, 128, 32),
	"WOODFENCE":  Wood("WOODFENCE", paint.Col{90, 70, 50}, paint.Col{150, 120, 85}, true, 128, 16),
	"STEP":       Wood("STEP", paint.Col{80, 55, 30}, paint.Col{140, 100, 60}, false, 128, 16),
	"CEILING":    Plaster("CEILING", paint.Col{195, 192, 185}, paint.Col{230, 228, 222}, 128),
	"CEILTILE":   ceiltile,
	"CARPET":     carpet,
	"TABLE":      table,
	"METAL":      Brushed("METAL", paint.Col{45, 47, 52}, paint.Col{110, 112, 120}, 128, 64),
	"TIRE":       tire,
	"COUCH":      Fabric("COUCH", paint.Col{70, 45, 35}, paint.Col{120, 80, 60}, 128, 64),
	"COUNTER":    counter,
	"TVBLACK":    glossy("TVBLACK", 32, paint.Col{8, 8, 10}, paint.Col{40, 40, 45}),
	"GLASS":      glossy("GLASS", 64, paint.Col{120, 150, 170}, paint.Col{190, 215, 230}),
	"CARGLASS":   glossy("CARGLASS", 64, paint.Col{15, 20, 30}, paint.Col{60, 75, 95}),
	"FRIDGE":     fridge,
	"CARRED":     carpaint(paint.Col{170, 25, 25}),
	"CARBLUE":    carpaint(paint.Col{30, 70, 170}),
	"CARSILVER":  carpaint(paint.Col{170, 175, 180}),
	"LAMP":       Flat(32, 2, 0.2, 0.8, paint.Col{230, 200, 140}, paint.Col{255, 240, 200}),
	"CRT":        crt,
	"sky":        Solid(64, 64, paint.Col{10, 12, 30}),
	"AAATRIGGER": Solid(16, 16, paint.Col{255, 140, 0}),
	"SERVERRACK": serverrack,
}

// Base is the shared texture called name (it panics on an unknown name: a typo in a map is a bug).
func Base(name string) Draw {
	d, ok := lib[name]
	if !ok {
		panic("textures: no base texture " + name)
	}
	return d
}

// Emissive lists the base textures that glow (lit through mapkit.Texlights).
var Emissive = []mapkit.Glow{{Name: "LAMP", Glow: 255}, {Name: "SERVERRACK", Glow: 170}}
