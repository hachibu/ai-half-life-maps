package play

import (
	"fmt"
	"io"
	"strings"
)

// Rules are a map's allowances for the hard rules. SpawnPairsInSight is how many pairs of spawns may see each
// other (map.toml's play_spawn_pairs_in_sight, default 0): set to what a map had when the rule came in, it may
// only go down.
type Rules struct {
	SpawnPairsInSight int
}

// HardRules are the checks a map must pass (CI fails on them), unlike the "look at" list:
//   - every spawn, and every pickup but ammo, is somewhere players can get to (spawns in the air count where they
//     land; a pickup on a door, lift or train is excused);
//   - no area of the map has no walk back to a spawn (a pit you can fall into but never leave);
//   - no more pairs of spawns see each other within fighting range than the map's allowance.
//
// It returns the broken rules, one line each, and notes on allowances that can come down.
func (r *Report) HardRules(allow Rules) (broken, notes []string) {
	for i, s := range r.Spawns {
		if s.Node < 0 {
			broken = append(broken, fmt.Sprintf("spawn %d %s is nowhere a player can stand or reach", i, at(s.Pos)))
		}
	}
	for _, p := range r.Pickups {
		if p.Node < 0 && !strings.HasPrefix(p.Class, "ammo_") && !r.onMover(p.Pos) {
			broken = append(broken, fmt.Sprintf("%s %s can't be reached by any move (walk, jump, ladder, push, teleport)", p.Class, at(p.Pos)))
		}
	}
	trapped, first := 0, -1
	for i, t := range r.Trap {
		if t {
			trapped++
			if first < 0 {
				first = i
			}
		}
	}
	if trapped > 0 {
		n := r.G.Nodes[first]
		broken = append(broken, fmt.Sprintf("%.1f%% of the map has no walk back to a spawn (e.g. at (%.0f %.0f %.0f)): give the pit a way out",
			pct(trapped, len(r.G.Nodes)), n.X, n.Y, n.Floor()))
	}
	switch n := len(r.SpawnLOS); {
	case n > allow.SpawnPairsInSight:
		broken = append(broken, fmt.Sprintf("%d spawn pairs see each other, more than the %d map.toml allows "+
			"(play_spawn_pairs_in_sight): move or screen the new ones", n, allow.SpawnPairsInSight))
	case n < allow.SpawnPairsInSight:
		notes = append(notes, fmt.Sprintf("only %d spawn pairs see each other: lower play_spawn_pairs_in_sight in map.toml from %d to %d",
			n, allow.SpawnPairsInSight, n))
	}
	return broken, notes
}

// onMover reports whether p rests on (or in) a door, lift or train.
func (r *Report) onMover(p [3]float64) bool {
	if r.Specials == nil {
		return false
	}
	for _, b := range r.Specials.Movers {
		if p[0] >= b.Min[0] && p[0] <= b.Max[0] && p[1] >= b.Min[1] && p[1] <= b.Max[1] && p[2] >= b.Min[2]-8 && p[2] <= b.Max[2]+64 {
			return true
		}
	}
	return false
}

// PrintRules writes the hard rules' results and reports whether any is broken.
func (r *Report) PrintRules(out io.Writer, allow Rules) (bool, error) {
	broken, notes := r.HardRules(allow)
	p := &printer{out: out}
	p.pr("\n-- hard rules (these fail the build) --")
	if len(broken) == 0 {
		p.pr("all pass: every spawn and pickup reachable, no pit without a way out, %d of %d allowed spawn pairs in sight",
			len(r.SpawnLOS), allow.SpawnPairsInSight)
	}
	for _, b := range broken {
		p.pr("FAIL %s", b)
	}
	for _, n := range notes {
		p.pr("note %s", n)
	}
	return len(broken) > 0, p.err
}
