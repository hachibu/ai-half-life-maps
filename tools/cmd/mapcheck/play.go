package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/play"
)

// maxPlayNodes caps the walk grid of `mapcheck play`, the gameplay report (a node is 32 x 32 units; the biggest maps
// use about 25,000).
const maxPlayNodes = 400_000

// playReport prints the gameplay report and, given a path, draws the plan. Its "look at" list is for a designer
// to weigh; its hard rules exit 1 when broken (after the report and plan are written).
func playReport(m *bspfile.BSP, bspPath string, args []string) {
	var spawns, pickups []play.Thing
	for _, e := range m.Entities {
		cls := e.Get("classname")
		p, ok := origin(e)
		if !ok {
			continue
		}
		switch {
		case cls == "info_player_deathmatch":
			spawns = append(spawns, play.Thing{Class: cls, Pos: p})
		case strings.HasPrefix(cls, "weapon_") || strings.HasPrefix(cls, "ammo_") || strings.HasPrefix(cls, "item_"):
			pickups = append(pickups, play.Thing{Class: cls, Pos: p})
		}
	}
	name := strings.TrimSuffix(filepath.Base(bspPath), ".bsp")
	w := withSolids(m)
	r := play.Analyze(name, w, spawns, pickups, specials(m), maxPlayNodes)
	if err := r.Print(os.Stdout, w); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(args) > 0 {
		if err := r.Plan(args[0]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println("\nplan:", args[0])
	}
	failed, err := r.PrintRules(os.Stdout, rules(name))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if failed {
		os.Exit(1)
	}
}

// rules reads the map's hard-rule allowances from maps/<name>/map.toml (run from the repo root, as make does).
// A missing file or key means no allowance.
func rules(name string) play.Rules {
	var r play.Rules
	b, err := os.ReadFile(filepath.Join("maps", name, "map.toml"))
	if err != nil {
		return r
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(k) == "play_spawn_pairs_in_sight" {
			r.SpawnPairsInSight, _ = strconv.Atoi(strings.Trim(strings.TrimSpace(v), `"`))
		}
	}
	return r
}

// specials reads the ladders, push triggers, teleports and gravity triggers from the map's entities.
func specials(m *bspfile.BSP) *play.Specials {
	sp := &play.Specials{}
	named := map[string][3]float64{}
	for _, e := range m.Entities {
		if p, ok := origin(e); ok && e.Has("targetname") {
			named[e.Get("targetname")] = p
		}
	}
	for _, e := range m.Entities {
		b, ok := bounds(m, e)
		if !ok {
			continue
		}
		switch e.Get("classname") {
		case "func_door", "func_door_rotating", "func_plat", "func_platrot", "func_train", "func_tracktrain", "func_trackchange":
			sp.Movers = append(sp.Movers, b)
		case "func_ladder":
			sp.Ladders = append(sp.Ladders, b)
		case "trigger_push":
			speed := num(e.Get("speed"))
			if speed == 0 {
				speed = 100 // the game's default
			}
			d := moveDir(e.Get("angles"))
			sp.Pushes = append(sp.Pushes, play.Push{Box: b, Vel: [3]float64{d[0] * speed, d[1] * speed, d[2] * speed}})
		case "trigger_teleport":
			if dest, ok := named[e.Get("target")]; ok {
				sp.Teleports = append(sp.Teleports, play.Teleport{Box: b, Dest: dest})
			}
		case "trigger_gravity":
			sp.Gravity = append(sp.Gravity, play.Gravity{Box: b, G: num(e.Get("gravity"))})
		}
	}
	return sp
}

// bounds is a brush entity's box: its model's bounds moved by its origin.
func bounds(m *bspfile.BSP, e bspfile.Entity) (play.Box, bool) {
	md := e.Get("model")
	if !strings.HasPrefix(md, "*") {
		return play.Box{}, false
	}
	k, err := strconv.Atoi(md[1:])
	if err != nil || k <= 0 || k >= len(m.Models) {
		return play.Box{}, false
	}
	o, _ := origin(e)
	mo := m.Models[k]
	var b play.Box
	for i := range 3 {
		b.Min[i], b.Max[i] = float64(mo.Mins[i])+o[i], float64(mo.Maxs[i])+o[i]
	}
	return b, true
}

func num(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

// moveDir is the direction an entity's "angles" point it (the game's SetMovedir): "0 -1 0" is up, "0 -2 0" down,
// otherwise pitch and yaw in degrees, positive pitch pointing down.
func moveDir(angles string) [3]float64 {
	f := strings.Fields(angles)
	var a [3]float64
	for i := 0; i < len(f) && i < 3; i++ {
		a[i] = num(f[i])
	}
	switch a {
	case [3]float64{0, -1, 0}:
		return [3]float64{0, 0, 1}
	case [3]float64{0, -2, 0}:
		return [3]float64{0, 0, -1}
	}
	p, y := a[0]*math.Pi/180, a[1]*math.Pi/180
	return [3]float64{math.Cos(p) * math.Cos(y), math.Cos(p) * math.Sin(y), -math.Sin(p)}
}

// solidClasses are the brush entities that stand still and block players like the world does (a breakable until
// it's broken). Doors, lifts and trains move, so the report leaves them out, as the route walker does.
var solidClasses = map[string]bool{"func_wall": true, "func_wall_toggle": true, "func_breakable": true, "func_pushable": true}

// solidModel is one such entity's brush model: its hull heads, origin and bounds (grown by a player's size).
type solidModel struct {
	heads    [2]int
	org      [3]float64
	min, max [3]float64
}

// entityWorld is the compiled world plus its solid brush entities: invisible func_wall boxes under a studio model
// are often the floor players stand on (JustinCon's water tower balcony).
type entityWorld struct {
	*bspfile.BSP
	solids []solidModel
	cells  map[[2]int][]int // solids by 256-unit square, for speed
}

func cellOf(x, y float64) [2]int { return [2]int{int(math.Floor(x / 256)), int(math.Floor(y / 256))} }

func withSolids(m *bspfile.BSP) *entityWorld {
	w := &entityWorld{BSP: m, cells: map[[2]int][]int{}}
	for _, e := range m.Entities {
		if !solidClasses[e.Get("classname")] {
			continue
		}
		md := e.Get("model")
		k, err := strconv.Atoi(strings.TrimPrefix(md, "*"))
		if !strings.HasPrefix(md, "*") || err != nil || k <= 0 || k >= len(m.Models) {
			continue
		}
		mo := m.Models[k]
		o, _ := origin(e)
		s := solidModel{heads: [2]int{int(mo.Heads[0]), int(mo.Heads[1])}, org: o}
		for i := range 3 {
			s.min[i], s.max[i] = float64(mo.Mins[i])+o[i]-40, float64(mo.Maxs[i])+o[i]+40
		}
		lo, hi := cellOf(s.min[0], s.min[1]), cellOf(s.max[0], s.max[1])
		for cx := lo[0]; cx <= hi[0]; cx++ {
			for cy := lo[1]; cy <= hi[1]; cy++ {
				w.cells[[2]int{cx, cy}] = append(w.cells[[2]int{cx, cy}], len(w.solids))
			}
		}
		w.solids = append(w.solids, s)
	}
	return w
}

func (s solidModel) near(p [3]float64) bool {
	return p[0] >= s.min[0] && p[0] <= s.max[0] && p[1] >= s.min[1] && p[1] <= s.max[1] && p[2] >= s.min[2] && p[2] <= s.max[2]
}

func (s solidModel) local(p [3]float64) [3]float64 {
	return [3]float64{p[0] - s.org[0], p[1] - s.org[1], p[2] - s.org[2]}
}

// PlayerFree is the world's PlayerFree, with the solid brush entities in it.
func (w *entityWorld) PlayerFree(p [3]float64) bool {
	if !w.BSP.PlayerFree(p) {
		return false
	}
	for _, k := range w.cells[cellOf(p[0], p[1])] {
		if s := w.solids[k]; s.near(p) && w.HullC(s.heads[1], s.local(p)) == bspfile.ContentsSolid {
			return false
		}
	}
	return true
}

// Opaque is the world's Opaque, with the solid brush entities in it (most stand in for a prop's model).
func (w *entityWorld) Opaque(p [3]float64) bool {
	if w.BSP.Opaque(p) {
		return true
	}
	for _, k := range w.cells[cellOf(p[0], p[1])] {
		if s := w.solids[k]; s.near(p) && w.Hull0(s.heads[0], s.local(p)) == bspfile.ContentsSolid {
			return true
		}
	}
	return false
}
