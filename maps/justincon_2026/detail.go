package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// Detailed ground and close-up textures: about one texel per map unit where players walk, drawn so they tile
// without seams. Each one first runs the drawing it replaced and throws it away: those drawings take numbers from
// random generators the later textures share, so skipping them would change every texture after them.

const detailN = 256 // ground tiles: 256 px at scale 1 = 256 units

// snowDetail is ground snow: soft drifts, wind ripples, fine grain and a few glints. The range stops short of
// white so lighting still shows.
func snowDetail(seed uint64, old tx.Draw) tx.Draw {
	return func() *paint.Canvas {
		old()
		r := seeded(seed + 100)
		const n = detailN
		drift := tx.TileNoise(r, n, n, 2, 2, 3)
		ripple := tx.TileNoise(r, n, n, 16, 16, 2)
		a := paint.NewArr(n, n)
		lo, hi := col{150, 160, 184}, col{220, 227, 240}
		for y := range n {
			for x := range n {
				v := 0.35*drift.At(x, y) + 0.3*ripple.At(x, y) + 0.35*r.Float64()
				c := tx.Mix(lo, hi, tx.Smooth(0.1, 0.9, v))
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
	wobble := tx.TileNoise(r, n, n, 4, 4, 2) // tracks drift a little sideways along the road
	wear := tx.TileNoise(r, n, n, 8, 8, 3)   // where the tracks are worn through
	blot := tx.TileNoise(r, n, n, 6, 6, 3)   // slush between the tracks
	grain := tx.TileNoise(r, n, n, 64, 64, 1)
	width := tx.TileNoise(r, n, n, 6, 6, 2)    // tracks narrow and widen
	ragged := tx.TileNoise(r, n, n, 32, 32, 2) // frayed edges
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
			track := 1 - tx.Smooth(w0, w0+5, d)
			w := wear.At(x, y)
			c := tx.Mix(snowLo, snowHi, 0.6*grain.At(x, y)+0.4*r.Float64())
			if b := tx.Smooth(0.6, 0.66, blot.At(x, y)+0.12*(ragged.At(x, y)-0.5)); b > 0 { // slush blotches off the tracks
				c = tx.Mix(c, slush.Scale(1.15), 0.7*b)
			}
			c = tx.Mix(c, tx.Mix(slush, slush.Scale(0.8), wear.At(x, y)), track)
			if bare := track * tx.Smooth(0.5, 0.56, w+0.1*(ragged.At(x, y)-0.5)); bare > 0 { // worn through to asphalt
				ag := 0.85 + 0.3*r.Float64() // aggregate speckle
				c = tx.Mix(c, asphalt.Scale(ag), bare)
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

// tunnelWall is painted concrete block: 32 x 16 px blocks in running bond, paint over the mortar, scuffs.
func tunnelWall() *paint.Canvas {
	r := tx.Seeded("tunnelwall")
	scuff := tx.TileNoise(r, 128, 128, 3, 6, 3)
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		c := tx.Mix(col{64, 64, 70}, col{102, 102, 110}, 0.6+0.25*scuff.At(x, y)+0.15*r.Float64())
		row := y / 16
		bx := (x + 16*(row%2)) % 32
		switch {
		case y%16 == 0 || bx == 0:
			c = c.Scale(0.72)
		case y%16 == 1 || bx == 1:
			c = c.Scale(1.06)
		}
		if r.Float64() < 0.02 { // pores in the block
			c = c.Scale(0.85)
		}
		return c
	})
}

// hallWall is the LAN hall's purple acoustic fabric panels with glowing-trim seams every 64 px.
func hallWall() *paint.Canvas {
	r := tx.Seeded("hallwall")
	tone := tx.TileNoise(r, 128, 128, 2, 2, 3)
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		w := 0.0
		if (x+y)%2 == 0 {
			w = 0.1
		}
		c := tx.Mix(col{26, 14, 44}, col{50, 28, 78}, 0.4+w+0.3*tone.At(x, y)+0.1*r.Float64())
		switch gx, gy := x%64, y%64; {
		case gx == 0 || gy == 0:
			c = col{90, 50, 140}
		case gx == 1 || gy == 1 || gx == 63 || gy == 63:
			c = c.Scale(0.7)
		}
		return c
	})
}

// hallCeil is the hall's dark acoustic ceiling tile: pinholes and a purple grid every 64 px.
func hallCeil() *paint.Canvas {
	r := tx.Seeded("hallceil")
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		c := tx.Mix(col{10, 8, 20}, col{25, 20, 40}, 0.5+0.3*r.Float64())
		if r.Float64() < 0.04 {
			c = c.Scale(0.6)
		}
		if x%64 == 0 || y%64 == 0 {
			c = col{60, 40, 90}
		}
		return c
	})
}

// desk is the LAN desks' laminate: dark plum with fine speckle, a soft sheen and wear.
func desk() *paint.Canvas {
	r := tx.Seeded("desk")
	sheen := tx.TileNoise(r, 128, 128, 2, 3, 3)
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		c := tx.Mix(col{60, 55, 70}, col{90, 85, 100}, 0.5*sheen.At(x, y)+0.3*r.Float64()+0.1)
		if r.Float64() < 0.03 {
			c = c.Scale(1.2)
		}
		return c
	})
}

// chair is black office-chair mesh: a diagonal weave over a dark frame tone.
func chair() *paint.Canvas {
	r := tx.Seeded("chair")
	return tx.Paint(64, 64, func(x, y int) paint.Col {
		c := tx.Mix(col{20, 20, 30}, col{40, 38, 60}, 0.3*r.Float64())
		if (x+y)%4 == 0 || (x-y+64)%4 == 0 {
			c = tx.Mix(col{45, 42, 66}, col{60, 56, 86}, r.Float64())
		}
		return c
	})
}

// bark is pine bark: vertical ridges (they wander a little) broken into plates by short horizontal cracks.
func bark() *paint.Canvas {
	r := tx.Seeded("bark")
	wander := tx.TileNoise(r, 64, 128, 4, 2, 2)
	crack := tx.TileNoise(r, 64, 128, 8, 16, 1)
	return tx.Paint(64, 128, func(x, y int) paint.Col {
		g := float64(x)/64*6 + 1.5*wander.At(x, y)
		v := 0.5 + 0.5*math.Sin(2*math.Pi*g)
		c := tx.Mix(col{38, 26, 18}, col{104, 76, 52}, 0.25+0.6*tx.Smooth(0.2, 0.9, v)+0.15*r.Float64())
		if v > 0.4 && crack.At(x, y) > 0.72 {
			c = c.Scale(0.6)
		}
		return c
	})
}

// tunnelFloor is the tunnels' sealed concrete floor: stains, aggregate and a joint every 128 px.
func tunnelFloor() *paint.Canvas {
	r := tx.Seeded("tunnelfloor")
	stain := tx.TileNoise(r, 128, 128, 3, 3, 4)
	return tx.Paint(128, 128, func(x, y int) paint.Col {
		c := tx.Mix(col{45, 45, 50}, col{84, 84, 92}, 0.55*stain.At(x, y)+0.3*r.Float64()+0.1)
		if r.Float64() < 0.03 {
			c = c.Scale(0.8)
		}
		if x%128 < 2 || y%128 < 2 {
			c = c.Scale(0.6)
		}
		return c
	})
}

// shutter is a painted louvred shutter: horizontal slats with a shadow under each, a frame around them.
func shutter() *paint.Canvas {
	r := tx.Seeded("shutter")
	return tx.Paint(32, 64, func(x, y int) paint.Col {
		c := tx.Mix(col{28, 52, 44}, col{40, 70, 60}, 0.6+0.3*r.Float64())
		switch {
		case x < 3 || x > 28 || y < 3 || y > 60:
			c = c.Scale(1.1)
		case y%6 == 5:
			c = c.Scale(0.55)
		case y%6 == 0:
			c = c.Scale(1.15)
		}
		return c
	})
}

// lens is a car lamp lens: a soft hot spot in the middle of col.
func lens(c col) tx.Draw {
	return func() *paint.Canvas {
		return tx.Paint(16, 16, func(x, y int) paint.Col {
			d := math.Hypot(float64(x)-7.5, float64(y)-7.5) / 8
			return c.Scale(1.25 - 0.5*d)
		})
	}
}

// numberPlate is a number plate: white with a dark border and a row of characters (blocks: unreadable at this size).
func numberPlate() *paint.Canvas {
	return tx.Paint(32, 16, func(x, y int) paint.Col {
		switch {
		case x < 1 || x > 30 || y < 1 || y > 14:
			return col{40, 50, 90}
		case y >= 5 && y <= 10 && x >= 4 && x <= 27 && x%4 != 3:
			return col{30, 34, 50}
		}
		return col{230, 232, 236}
	})
}
