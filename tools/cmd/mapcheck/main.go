// mapcheck: the map checks `make test` runs, plus a light-budget report.
//
//	mapcheck structure   MAP.bsp            engine limits + file consistency
//	mapcheck placements  MAP.bsp            spawns stand clear, grounded and dry; pickups out of solid
//	mapcheck wiring      MAP.bsp            every target / multi_manager key names an existing targetname
//	mapcheck routes      MAP.bsp ROUTES.json   walk routes ([[name, floor_z, [[x, y], ...]], ...])
//	mapcheck views       MAP.bsp VIEWS.json    every preview camera stands in open space
//	mapcheck assets      MAP.bsp [VALVE]    entity values are sane (no Go format leaks, lights are numbers), the map's own models and
//	                                        sprites exist, and no texture sits unused
//	mapcheck lightbudget MAP.bsp [N]        light samples per texture, biggest first (top N, default 12)
//	mapcheck play        MAP.bsp [PLAN.png] gameplay report (spawns, weapons, sightlines, dead ends, traffic) and
//	                                        a top-down plan; reports only, never fails
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/walker"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: mapcheck structure|placements|wiring|lightbudget|play MAP.bsp | mapcheck routes|views MAP.bsp ROUTES.json|VIEWS.json")
		os.Exit(2)
	}
	m, err := bspfile.Load(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var bad bool
	switch os.Args[1] {
	case "structure":
		bad = structure(m)
	case "placements":
		bad = placements(m)
	case "wiring":
		bad = wiring(m)
	case "assets":
		bad = assets(m, os.Args[2], os.Args[3:])
	case "routes":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "routes needs ROUTES.json")
			os.Exit(2)
		}
		bad = routes(m, os.Args[3])
	case "views":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "views needs VIEWS.json")
			os.Exit(2)
		}
		bad = views(m, os.Args[3])
	case "play":
		playReport(m, os.Args[2], os.Args[3:])
	case "lightbudget":
		top := 12
		if len(os.Args) > 3 {
			n, err := strconv.Atoi(os.Args[3])
			if err != nil || n < 1 {
				fmt.Fprintln(os.Stderr, "N must be a positive number")
				os.Exit(2)
			}
			top = n
		}
		lightBudget(m, top)
	default:
		fmt.Fprintln(os.Stderr, "unknown check", os.Args[1])
		os.Exit(2)
	}
	if bad {
		os.Exit(1)
	}
}

// pyStr mirrors Python's repr() of a str (quotes chosen the way Python does).
func pyStr(s string) string {
	q := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		q = `"`
	}
	s = strings.ReplaceAll(s, `\`, `\\`)
	if q == "'" {
		s = strings.ReplaceAll(s, "'", `\'`)
	}
	return q + s + q
}

// pyFloat mirrors Python's repr() of a float.
func pyFloat(x float64) string {
	s := strconv.FormatFloat(x, 'g', -1, 64)
	if strings.ContainsAny(s, "e") {
		mant, exp, _ := strings.Cut(s, "e")
		e, _ := strconv.Atoi(exp)
		if e >= -4 && e < 16 {
			s = strconv.FormatFloat(x, 'f', -1, 64)
		} else {
			sign := "+"
			if e < 0 {
				sign, e = "-", -e
			}
			return fmt.Sprintf("%se%s%02d", mant, sign, e)
		}
	}
	if !strings.ContainsAny(s, ".eE") && s != "inf" && s != "-inf" && s != "NaN" {
		s += ".0"
	}
	return s
}

func structure(m *bspfile.BSP) bool {
	for _, l := range bspfile.Limits {
		v := m.Counts[l.Key]
		st := "OK"
		if v >= l.Max {
			st = "OVER"
		}
		fmt.Printf("  %-14s %8d / %-7d %s\n", l.Label, v, l.Max, st)
	}
	set := map[string]bool{}
	for _, e := range m.Errors {
		set[e] = true
	}
	var errs []string
	for e := range set {
		errs = append(errs, e)
	}
	sort.Strings(errs)
	shown := errs
	if len(shown) > 10 {
		shown = shown[:10]
	}
	parts := make([]string, len(shown))
	for i, e := range shown {
		parts[i] = pyStr(e)
	}
	fmt.Printf("structure errors: %d [%s]\n", len(errs), strings.Join(parts, ", "))
	return len(errs) > 0
}

func origin(e bspfile.Entity) ([3]float64, bool) {
	f := strings.Fields(e.Get("origin"))
	var p [3]float64
	if len(f) < 3 {
		return p, false
	}
	for i := range p {
		v, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return p, false
		}
		p[i] = v
	}
	return p, true
}

// lowGravity are the boxes of the map's trigger_gravity entities with gravity under 1: a spawn may float there
// (a sky drop: the player drifts down slowly).
func lowGravity(m *bspfile.BSP) [][2][3]float32 {
	var out [][2][3]float32
	for _, e := range m.Entities {
		if e.Get("classname") != "trigger_gravity" {
			continue
		}
		g, err := strconv.ParseFloat(e.Get("gravity"), 64)
		mi, err2 := strconv.Atoi(strings.TrimPrefix(e.Get("model"), "*"))
		if err != nil || err2 != nil || g >= 1 || mi <= 0 || mi >= len(m.Models) {
			continue
		}
		out = append(out, [2][3]float32{m.Models[mi].Mins, m.Models[mi].Maxs})
	}
	return out
}

func inBox(p [3]float64, b [2][3]float32) bool {
	for i := range 3 {
		if p[i] < float64(b[0][i]) || p[i] > float64(b[1][i]) {
			return false
		}
	}
	return true
}

func placements(m *bspfile.BSP) bool {
	head1 := m.WorldHeads()[1]
	bad, spawns, items := 0, 0, 0
	low := lowGravity(m)
	for _, e := range m.Entities {
		cls := e.Get("classname")
		if !e.Has("origin") {
			continue
		}
		p, ok := origin(e)
		if !ok {
			continue
		}
		switch {
		case strings.HasPrefix(cls, "info_player_"):
			spawns++
			free := m.PlayerFree(p)
			wet := m.WaterLevel(p) > 0 // a spawn in water would drop the player into a swim
			grounded := m.HullC(head1, [3]float64{p[0], p[1], p[2] - 20}) == bspfile.ContentsSolid
			for _, b := range low {
				grounded = grounded || inBox(p, b) // a sky drop: floats down in low gravity
			}
			if !free || !grounded || wet {
				bad++
				f, g := "free", "grounded"
				if !free {
					f = "IN SOLID"
				} else if wet {
					f = "IN WATER"
				}
				if !grounded {
					g = "FLOATING"
				}
				fmt.Println("BAD SPAWN", cls, pyFloat(p[0]), pyFloat(p[1]), pyFloat(p[2]), f, g)
			}
		case strings.HasPrefix(cls, "weapon_") || strings.HasPrefix(cls, "ammo_") || strings.HasPrefix(cls, "item_"):
			items++
			if m.Solid(p) {
				bad++
				fmt.Println("ITEM IN SOLID", cls, pyFloat(p[0]), pyFloat(p[1]), pyFloat(p[2]))
			}
		}
	}
	fmt.Printf("spawns: %d  items: %d  placement problems: %d\n", spawns, items, bad)
	return bad > 0
}

var mmSkip = map[string]bool{"classname": true, "targetname": true, "origin": true, "spawnflags": true, "wait": true, "angles": true}

func wiring(m *bspfile.BSP) bool {
	names := map[string]bool{}
	for _, e := range m.Entities {
		if e.Has("targetname") {
			names[e.Get("targetname")] = true
		}
	}
	bad := 0
	for _, e := range m.Entities {
		var refs []string
		if t := e.Get("target"); t != "" {
			refs = append(refs, t)
		}
		if e.Get("classname") == "multi_manager" {
			for _, k := range e.Keys {
				if !mmSkip[k] {
					refs = append(refs, strings.SplitN(k, "#", 2)[0])
				}
			}
		}
		for _, r := range refs {
			if !names[r] {
				bad++
				fmt.Printf("MISSING target %-16s <- %s\n", r, e.Get("classname"))
			}
		}
	}
	fmt.Printf("named entities: %d  wiring problems: %d\n", len(names), bad)
	return bad > 0
}

type route struct {
	Name  string
	Floor float64
	Pts   [][2]float64
}

var errRouteShape = errors.New("route must be [name, floor_z, points]")

func (r *route) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if len(raw) != 3 {
		return errRouteShape
	}
	if err := json.Unmarshal(raw[0], &r.Name); err != nil {
		return err
	}
	if err := json.Unmarshal(raw[1], &r.Floor); err != nil {
		return err
	}
	return json.Unmarshal(raw[2], &r.Pts)
}

func routes(m *bspfile.BSP, path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var rs []route
	if err := json.Unmarshal(data, &rs); err != nil {
		fmt.Fprintln(os.Stderr, "bad routes file:", err)
		os.Exit(2)
	}
	w := walker.Walker{M: m}
	bad := 0
	for _, r := range rs {
		ok, why, end := w.Walk(r.Floor, r.Pts)
		res := "FAIL " + why
		if ok {
			res = fmt.Sprintf("OK   floor %5.0f -> %5.0f", r.Floor, end)
		} else {
			bad++
		}
		fmt.Printf("%-48s %s\n", r.Name, res)
	}
	fmt.Printf("routes: %d  failed: %d\n", len(rs), bad)
	return bad > 0
}

// lightBudget prints light samples per texture, biggest first (the top n), and the map's total against the limit.
func lightBudget(m *bspfile.BSP, top int) {
	count := map[string]int{}
	for i, f := range m.Faces {
		ex := m.FExt[i]
		if ex == nil {
			continue
		}
		name := m.Textures[m.TexInfo[f.TexInfo].Miptex].Name
		count[name] += (ex.Size[0]/16 + 1) * (ex.Size[1]/16 + 1)
	}
	names := make([]string, 0, len(count))
	for n := range count {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if count[names[i]] != count[names[j]] {
			return count[names[i]] > count[names[j]]
		}
		return names[i] < names[j]
	})
	for i, n := range names {
		if i == top {
			break
		}
		fmt.Printf("%-16s %8d\n", n, count[n])
	}
	fmt.Printf("%-16s %8d / %d\n", "total", m.Lux, bspfile.Limits[0].Max)
}

var lightRe = regexp.MustCompile(`^-?\d+(\.\d+)?( -?\d+(\.\d+)?){2,3}$`)

// assets catches mistakes the compiler and the engine hide: a Go formatting verb that leaked into an entity value
// ("%!d(float64=255)": the light is silently wrong), a light that isn't "r g b [intensity]", a model or sprite of the
// map's own (models/<map>/..., sprites/<map>/...) that was never written, and textures no face uses (reported, not
// an error: animated frames and toggles are used by name).
func assets(m *bspfile.BSP, bspPath string, rest []string) bool {
	name := strings.TrimSuffix(filepath.Base(bspPath), ".bsp")
	valve := filepath.Join(filepath.Dir(bspPath), "valve")
	if len(rest) > 0 {
		valve = rest[0]
	}
	bad := 0
	fail := func(f string, a ...any) { bad++; fmt.Printf("ASSET "+f+"\n", a...) }
	for _, e := range m.Entities {
		cls := e.Get("classname")
		for _, k := range e.Keys {
			v := e.Get(k)
			switch {
			case strings.Contains(v, "%!"):
				fail("%s %q has a Go format leak: %q (use int(...) or %%g for a float)", cls, k, v)
			case k == "_light" && !lightRe.MatchString(v):
				fail("light has _light %q: it must be \"r g b\" or \"r g b intensity\" (numbers)", v)
			case k == "model" && (strings.HasPrefix(v, "models/"+name+"/") || strings.HasPrefix(v, "sprites/"+name+"/")):
				if _, err := os.Stat(filepath.Join(valve, v)); err != nil {
					fail("%s uses %s, which was not written to %s (write it where the map writes its other models)", cls, v, valve)
				}
			}
		}
	}
	used := map[int32]bool{}
	for _, f := range m.Faces {
		if int(f.TexInfo) < len(m.TexInfo) {
			used[m.TexInfo[f.TexInfo].Miptex] = true
		}
	}
	var unused []string
	for i, t := range m.Textures {
		if !used[int32(i)] && !strings.HasPrefix(t.Name, "+") {
			unused = append(unused, t.Name)
		}
	}
	fmt.Printf("assets problems: %d  textures unused by any face: %d (animated sets, the names starting with +, are skipped)\n", bad, len(unused))
	if len(unused) > 0 && len(unused) <= 40 {
		fmt.Println("  unused:", strings.Join(unused, " "))
	}
	return bad > 0
}
