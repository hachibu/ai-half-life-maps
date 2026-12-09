package main

// Shared helpers for this map's zones (every zone_*.go file is a zone; other files are helpers). Keep them small
// and stable.

import (
	"sort"

	"halflifemaps/tools/mapkit"
)

// Layout shared by the zones: the canal runs along x, quays at z = 0 on both sides, buildings behind them.
const (
	halfX      = 1500.0 // the map spans x in [-halfX, halfX]
	halfY      = 900.0  // and y in [-halfY, halfY]
	wallT      = 16.0   // outer wall thickness
	canalHalf  = 160.0  // the water spans y in [-canalHalf, canalHalf]
	quayEdge   = 300.0  // quays span canalHalf..quayEdge; buildings start here
	waterTop   = -24.0  // the water surface: 24 under the quays, so players leave it by the landing steps
	bedTop     = -120.0 // the canal bed: 96 units of swimmable water over it (a standing player is 72 tall)
	deckTop    = 64.0   // bridge decks
	wallTop    = 256.0  // the plaster of the boundary walls rises to here; above it they are sky with a skyline in front
	lidZ       = 640.0
	bridgeHalf = 56.0 // half the width of a bridge (and of the alley it leads into)
)

var bridgeXs = []float64{-1000, -500, 0, 500, 1000} // x = -500 and 500 are covered

// landingXs are where steps lead down to the water (and the quay railing has a gap).
var landingXs = []float64{-1250, -750, -250, 250, 750, 1250}

var mk = &mapkit.Maker{}

// box is an axis-aligned brush.
func box(x0, y0, z0, x1, y1, z1 float64, tex string, sides ...mapkit.Sides) string {
	return mk.Box(x0, y0, z0, x1, y1, z1, tex, sides...)
}

// steps is a staircase of n steps of the given run, climbing from floor z0 (top of the first step is z0+rise)
// along axis ("+x", "-x", "+y" or "-y") from (x0, y0); the steps fill the other axis from lo to hi, and stand on
// base.
func steps(axis string, start, run, lo, hi, base, z0, rise float64, n int, tex string) []string {
	out := make([]string, 0, n)
	sign := 1.0
	if axis[0] == '-' {
		sign = -1
	}
	for i := range n {
		a := start + sign*run*float64(i)
		b := a + sign*run
		top := z0 + rise*float64(i+1)
		if axis[1] == 'x' {
			out = append(out, box(min(a, b), lo, base, max(a, b), hi, top, tex))
		} else {
			out = append(out, box(lo, min(a, b), base, hi, max(a, b), top, tex))
		}
	}
	return out
}

// span is a stretch [lo, hi] of a line.
type span struct{ lo, hi float64 }

// without is [lo, hi] minus the gaps (each gap is centre +- half), as the pieces left over.
func without(lo, hi float64, centres []float64, half float64) []span {
	cs := append([]float64(nil), centres...)
	sort.Float64s(cs)
	var out []span
	at := lo
	for _, c := range cs {
		if c+half <= lo || c-half >= hi {
			continue
		}
		if c-half > at {
			out = append(out, span{at, c - half})
		}
		at = max(at, c+half)
	}
	if at < hi {
		out = append(out, span{at, hi})
	}
	return out
}

// opening is a hole in a wall: from lo to hi along the wall, from z0 to z1 up it.
type opening struct{ lo, hi, z0, z1 float64 }

// wallPieces fills a wall running from lo to hi along its axis, floor to top, leaving the openings (sorted, not
// overlapping). add gets each piece as (lo, hi, z0, z1).
func wallPieces(lo, hi, z0, top float64, holes []opening, add func(lo, hi, z0, z1 float64)) {
	at := lo
	for _, h := range holes {
		if h.lo > at {
			add(at, h.lo, z0, top)
		}
		if h.z0 > z0 {
			add(h.lo, h.hi, z0, h.z0)
		}
		if h.z1 < top {
			add(h.lo, h.hi, h.z1, top)
		}
		at = h.hi
	}
	if at < hi {
		add(at, hi, z0, top)
	}
}

// finish moves a zone's small brushes (railings, steps, posts, props) into func_detail entities, so full VIS only
// sees the walls, floors and roofs. Call it last in every zone's Build.
func finish(ctx *mapkit.Ctx) {
	structural, detail := mapkit.SplitDetail(ctx.World, 128)
	ctx.World = structural
	for _, group := range mapkit.Chunks(detail, 256) {
		ctx.Entities = append(ctx.Entities, mapkit.DetailEntity(group))
	}
}
