package main

import (
	"math"

	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

// Snowy hills all around the town, out to the sky: scenery only. The playable area is unchanged: fences on every
// side and a player-clip wall at its edge keep players in (a running jump off a roof could otherwise clear a fence).

const (
	hillRing = 1536.0 // how far the hills reach past the playable edge
	hillCell = 768.0  // terrain grid (coarse: every triangle adds BSP leafs)
	hillBase = -32.0  // terrain brushes reach down to here
	hillSky  = 1100.0 // the sky ceiling
)

// hillHeight is the terrain height at (x, y): 0 at the edge of the playable area, rising into rolling hills that
// reach 450 to 750 units at the outer edge. The bumps are smooth noise sampled from a fixed seed.
func hillHeight(x, y float64, bumps func(x, y float64) float64) float64 {
	dx := math.Max(0, math.Max(xw-x, x-xe))
	dy := math.Max(0, math.Max(ys-y, y-yn))
	d := math.Hypot(dx, dy) / hillRing // 0 at the playable edge, 1 at the sky
	if d <= 0 {
		return 0
	}
	rise := 520 * math.Pow(tx.Smooth(0, 1, d), 0.85)
	return math.Max(0, math.Round(rise+260*d*(bumps(x, y)-0.5)*2*math.Min(1, d*2)))
}

// hillBumps is smooth value noise over the whole hill ring (cells of about 700 units).
func hillBumps() func(x, y float64) float64 {
	r := tx.Seeded("hills")
	const c = 700.0
	lat := map[[2]int]float64{}
	at := func(i, j int) float64 {
		k := [2]int{i, j}
		if v, ok := lat[k]; ok {
			return v
		}
		v := r.Float64()
		lat[k] = v
		return v
	}
	ease := func(t float64) float64 { return t * t * (3 - 2*t) }
	return func(x, y float64) float64 {
		gx, gy := x/c, y/c
		i, j := int(math.Floor(gx)), int(math.Floor(gy))
		fx, fy := ease(gx-float64(i)), ease(gy-float64(j))
		a := at(i, j)*(1-fx) + at(i+1, j)*fx
		b := at(i, j+1)*(1-fx) + at(i+1, j+1)*fx
		return a*(1-fy) + b*fy
	}
}

// gridLines splits lo..hi into cells of about hillCell.
func gridLines(lo, hi float64) []float64 {
	n := max(1, int(math.Round((hi-lo)/hillCell)))
	out := make([]float64, n+1)
	for i := range out {
		out[i] = lo + (hi-lo)*float64(i)/float64(n)
	}
	return out
}

// hills builds the terrain (scenery: func_illusionary, see write()), pines on it, a fence across the west end,
// player clip around the playable area, and dim light over the hills.
func (g *gen) hills() {
	bumps := hillBumps()
	lines := func(lo, hi float64) []float64 {
		a := gridLines(lo-hillRing, lo)
		b := gridLines(lo, hi)
		c := gridLines(hi, hi+hillRing)
		return append(append(a, b[1:]...), c[1:]...)
	}
	xsl, ysl := lines(xw, xe), lines(ys, yn)
	h := func(x, y float64) float64 { return hillHeight(x, y, bumps) }
	for i := range len(xsl) - 1 {
		for j := range len(ysl) - 1 {
			x0, x1, y0, y1 := xsl[i], xsl[i+1], ysl[j], ysl[j+1]
			if x0 >= xw && x1 <= xe && y0 >= ys && y1 <= yn {
				continue // the playable area
			}
			p := func(x, y float64) mapkit.V3 { return mapkit.V3{x, y, h(x, y)} }
			a, b, c, d := p(x0, y0), p(x1, y0), p(x1, y1), p(x0, y1)
			for _, tri := range [][3]mapkit.V3{{a, b, c}, {a, c, d}} {
				var pts []mapkit.V3
				for _, v := range tri {
					pts = append(pts, v, mapkit.V3{v[0], v[1], hillBase})
				}
				if tri[0][2] == 0 && tri[1][2] == 0 && tri[2][2] == 0 {
					continue // flat at ground level: the earth already covers it
				}
				g.terrain = append(g.terrain, g.Hull(pts, texNull, texHillsnow))
			}
		}
	}
	// Individually lit, non-solid pines on the hills. Each costs a lot of leafs (a hill pine is about 20); the
	// count was cut from 40 tries to 37 to make room for the rink's thin ice (rinkhole.go), and to 35 (one more pine)
	// for the snowbank cover by the rink (rinkcover.go).
	r := tx.Seeded("hill pines")
	for range 35 {
		x := xw - hillRing + r.Float64()*(xe-xw+2*hillRing)
		y := ys - hillRing + r.Float64()*(yn-ys+2*hillRing)
		z := h(x, y)
		if z < 60 || z > 600 {
			continue
		}
		g.hillPine(x, y, z, 1+0.6*r.Float64())
	}
	// fence across the west end, and player clip all around the playable area up to the sky
	g.w = append(g.w, g.box(xw+32, ys+40, 0, xw+40, yn-40, 96, texWoodfence))
	for _, b := range [][4]float64{{xw - 16, ys - 16, xw, yn + 16}, {xe, ys - 16, xe + 16, yn + 16}, {xw, ys - 16, xe, ys}, {xw, yn, xe, yn + 16}} {
		g.w = append(g.w, g.box(b[0], b[1], 0, b[2], b[3], hillSky, texClip))
	}
	// dim storm light over the hills, so they read as snow against the sky
	for k := range 16 {
		a := 2 * math.Pi * float64(k) / 16
		cx, cy := (xw+xe)/2, (ys+yn)/2
		x := cx + math.Cos(a)*((xe-xw)/2+hillRing*0.6)
		y := cy + math.Sin(a)*((yn-ys)/2+hillRing*0.6)
		g.light(x, y, 1000, [3]int{140, 155, 185}, 700)
	}
}
