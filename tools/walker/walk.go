// Package walker moves a player-sized box along routes in the compiled world, exactly like the old Python walker:
// the player steps up at most 18 units, drops any distance, and doors/breakables (entities) are ignored. Water
// doesn't block: a player whose waist is wet swims, so it can rise over anything while it stays wet, and climb out
// onto a ledge at most WaterExit above the surface.
package walker

import (
	"fmt"
	"math"
)

const (
	// Step is the engine's step height.
	Step = 18
	// WaterExit is how far above the water's surface a swimmer can climb out onto a ledge. The engine's water jump
	// (PM_CheckWaterJump) lifts a swimmer whose waist is wet by about 32 units, which brings the feet up to about
	// the surface; a few units of margin on top of that would be a guess, so a ledge higher than this needs steps.
	WaterExit = 4
	// swimRise is how far a swimmer looks up for a way over an obstacle (or out of the water).
	swimRise = 160
	// feet is how far a standing player's feet are below the centre the walker tracks.
	feet = 36
)

// World is what the walker asks of a compiled map (bspfile.BSP is one).
type World interface {
	// PlayerFree reports whether a standing player's centre fits at p.
	PlayerFree(p [3]float64) bool
	// WaterLevel is the player's waterlevel at centre p: 0 dry, 1 feet wet, 2 waist wet (swimming), 3 eyes under.
	WaterLevel(p [3]float64) int
	// WaterSurface is the z of the water surface above p, looking up at most limit units.
	WaterSurface(p [3]float64, limit int) float64
}

// Walker walks routes through a loaded map.
type Walker struct{ M World }

// Free reports whether a standing player's centre fits at (x, y, z).
func (w Walker) Free(x, y, z float64) bool { return w.M.PlayerFree([3]float64{x, y, z}) }

// norm2 mirrors numpy.linalg.norm on a 2-vector: sqrt(fma(v1, v1, v0*v0)).
func norm2(v0, v1 float64) float64 { return math.Sqrt(math.FMA(v1, v1, float64(v0*v0))) }

// swimUp is how far a swimmer standing at (x, y, z) has to rise to be at (px, py), 0 meaning it can't. A swimmer
// (waist wet) rises over anything while it stays wet at the new spot, or climbs out onto a ledge no higher than
// WaterExit above the surface it came from.
func (w Walker) swimUp(x, y, z, px, py float64) (int, bool) {
	if w.M.WaterLevel([3]float64{x, y, z}) < 2 {
		return 0, false
	}
	surface := w.M.WaterSurface([3]float64{x, y, z}, swimRise)
	for up := Step + 1; up <= swimRise; up++ {
		p := [3]float64{px, py, z + float64(up)}
		if !w.M.PlayerFree(p) {
			continue
		}
		if w.M.WaterLevel(p) >= 2 || p[2]-feet <= surface+WaterExit {
			return up, true
		}
		return 0, false // free, but out of the water and too high to climb onto
	}
	return 0, false
}

// Walk follows pts (x, y) starting on floorZ with 4-unit steps. It returns whether the route is passable,
// a reason when it isn't, and the final floor height. A player in water sinks to the bed like a wader.
func (w Walker) Walk(floorZ float64, pts [][2]float64) (bool, string, float64) {
	z := floorZ + feet
	x, y := pts[0][0], pts[0][1]
	if !w.Free(x, y, z) {
		return false, fmt.Sprintf("start blocked at (%.0f, %.0f)", pts[0][0], pts[0][1]), floorZ
	}
	for s := 0; s+1 < len(pts); s++ {
		ax, ay, bx, by := pts[s][0], pts[s][1], pts[s+1][0], pts[s+1][1]
		dx, dy := bx-ax, by-ay
		n := max(1, int(norm2(dx, dy)/4))
		for i := 1; i <= n; i++ {
			px := ax + float64(dx*float64(i))/float64(n)
			py := ay + float64(dy*float64(i))/float64(n)
			up := 0
			for ; up <= Step; up++ {
				if w.Free(px, py, z+float64(up)) {
					break
				}
			}
			if up > Step {
				var swum bool
				if up, swum = w.swimUp(x, y, z, px, py); !swum {
					return false, fmt.Sprintf("blocked at (%.0f, %.0f), floor %.0f", px, py, z-feet), z - feet
				}
			}
			z += float64(up)
			for w.Free(px, py, z-1) && z > -4000 {
				z--
			}
			x, y = px, py
		}
	}
	return true, "", z - feet
}
