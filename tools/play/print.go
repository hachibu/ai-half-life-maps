package play

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// printer writes report lines and collects the "look at" list.
type printer struct {
	out   io.Writer
	err   error
	flags []string
}

func (p *printer) pr(f string, a ...any) {
	if p.err == nil {
		_, p.err = fmt.Fprintf(p.out, f+"\n", a...)
	}
}

func (p *printer) flag(f string, a ...any) { p.flags = append(p.flags, fmt.Sprintf(f, a...)) }

// Print writes the report: measurements first, then the things worth a designer's look ("look at"). The
// thresholds behind those are first guesses, to be tuned against maps people enjoy.
func (r *Report) Print(out io.Writer, w World) error {
	p := &printer{out: out}
	g := r.G
	p.pr("== gameplay report: %s ==", r.Map)
	p.pr("(walk grid every %d units from the spawns: walking, crouch-jumps, ladders, push triggers and teleports, in the map's "+
		"gravity; func_walls and breakables count as solid; doors, lifts and trains are left out)", Cell)
	if r.Capped {
		p.pr("WARNING: the walk grid hit its node limit; numbers cover part of the map")
	}
	area := float64(len(g.Nodes)) * Cell * Cell
	p.pr("walkable area: %d grid points (%.1f million sq units, %.0f per spawn)", len(g.Nodes), area/1e6,
		area/float64(max(1, len(r.Spawns))))
	r.printMoves(p)
	r.printWeapons(p)
	r.printPowers(p, w)
	r.printSpawnSight(p)
	r.printLayout(p)
	r.printSight(p, w)
	p.pr("\n-- look at (first-guess thresholds; a design choice can be right anyway) --")
	if len(p.flags) == 0 {
		p.pr("nothing")
	}
	for _, f := range p.flags {
		p.pr("- %s", f)
	}
	return p.err
}

func (r *Report) printWeapons(p *printer) {
	g := r.G
	p.pr("\n-- spawns and weapons --")
	p.pr("spawns: %d  pickups: %d (%d power, %d weapons, %d ammo/health/armour)", len(r.Spawns), len(r.Pickups),
		r.countTier(TierPower), r.countTier(TierWeapon)+r.countTier(TierStart), r.countTier(TierItem))
	var offGrid []string
	for _, t := range append(append([]Placed(nil), r.Spawns...), r.Pickups...) {
		if t.Node < 0 && !strings.HasPrefix(t.Class, "ammo_") {
			offGrid = append(offGrid, fmt.Sprintf("%s %s", t.Class, at(t.Pos)))
		}
	}
	if len(offGrid) > 0 {
		p.flag("%d spawns and pickups (ammo left out) are off the walk grid: on a moving floor (a train, lift or door), "+
			"or out of reach: %s", len(offGrid), strings.Join(offGrid, ", "))
	}
	weapons, powers := r.tierNodes(TierWeapon), r.tierNodes(TierPower)
	var toWeapon, toPower, toSpawn []float64
	var slow, grab []string
	for i, s := range r.Spawns {
		if s.Node < 0 {
			continue
		}
		dist, _ := g.Dijkstra([]int{s.Node}, false)
		dw, dp := minOf(dist, weapons), minOf(dist, powers)
		toWeapon, toPower = append(toWeapon, dw), append(toPower, dp)
		toSpawn = append(toSpawn, maxOf(pick(dist, nodesOf(r.Spawns))))
		if dw/RunSpeed > 6 {
			slow = append(slow, strconv.Itoa(i))
		}
		if dp/RunSpeed < 3 {
			grab = append(grab, strconv.Itoa(i))
		}
	}
	if len(slow) > 0 {
		p.flag("%d of %d spawns are over 6 s from any weapon (slow start): spawns %s", len(slow), len(r.Spawns), strings.Join(slow, ", "))
	}
	if len(grab) > 0 {
		p.flag("%d of %d spawns are under 3 s from a power weapon (spawn and grab): spawns %s", len(grab), len(r.Spawns), strings.Join(grab, ", "))
	}
	p.pr("time from a spawn to its nearest weapon: median %s, worst %s", secs(median(toWeapon)), secs(maxOf(toWeapon)))
	if len(powers) > 0 {
		p.pr("time from a spawn to its nearest power weapon: median %s, best %s", secs(median(toPower)), secs(minF(toPower)))
	}
	p.pr("map size in time: longest spawn-to-spawn walk %s (median of each spawn's farthest: %s)",
		secs(maxOf(toSpawn)), secs(median(toSpawn)))
}

func pick(v []float64, at []int) []float64 {
	out := make([]float64, 0, len(at))
	for _, i := range at {
		out = append(out, v[i])
	}
	return out
}

// printPowers lists each power weapon: how far its nearest spawn is and how much of the floor around it can see it.
func (r *Report) printPowers(p *printer, w World) {
	if len(r.tierNodes(TierPower)) == 0 {
		return
	}
	g := r.G
	p.pr("\n-- power weapons (should cost something to take: away from spawns, out in the open) --")
	sample := r.sampleNodes(4000)
	var tucked []string
	for _, it := range r.Pickups {
		if TierOf(it.Class) != TierPower || it.Node < 0 {
			continue
		}
		dist, _ := g.Dijkstra([]int{it.Node}, true)
		exp := r.exposure(w, it.Pos, sample)
		p.pr("%-18s %s  nearest spawn %s  seen from %.0f%% of the floor within %d units", it.Class, at(it.Pos),
			secs(minOf(dist, nodesOf(r.Spawns))), exp, exposeRadius)
		if exp < 15 {
			tucked = append(tucked, fmt.Sprintf("%s %s", strings.TrimPrefix(it.Class, "weapon_"), at(it.Pos)))
		}
	}
	if len(tucked) > 0 {
		p.flag("%d power weapons are tucked away (seen from under 15%% of the floor around them), so taking them is safe: %s",
			len(tucked), strings.Join(tucked, ", "))
	}
}

// exposure is the share of sampled grid points within exposeRadius of pos that can see it.
func (r *Report) exposure(w World, pos [3]float64, sample []int) float64 {
	seen, around := 0, 0
	target := pos
	target[2] += 16
	for _, i := range sample {
		n := r.G.Nodes[i]
		if math.Hypot(n.X-pos[0], n.Y-pos[1]) > exposeRadius {
			continue
		}
		around++
		if Sees(w, n.Eye(), target) {
			seen++
		}
	}
	return pct(seen, around)
}

func (r *Report) printSpawnSight(p *printer) {
	p.pr("\n-- spawn safety --")
	p.pr("spawn pairs in sight of each other within %d units: %d", fightRange, len(r.SpawnLOS))
	sees := map[int][]string{}
	for _, l := range r.SpawnLOS {
		sees[l[0]] = append(sees[l[0]], strconv.Itoa(l[1]))
	}
	for i, sp := range r.Spawns {
		if len(sees[i]) > 0 {
			p.pr("  spawn %d %s sees spawns %s", i, at(sp.Pos), strings.Join(sees[i], ", "))
		}
	}
	if n := len(r.SpawnLOS); n*4 > len(r.Spawns) {
		p.flag("%d spawn pairs can see each other: players spawn into fire", n)
	}
}

func (r *Report) printLayout(p *printer) {
	g := r.G
	p.pr("\n-- layout --")
	trap := 0
	for _, t := range r.Trap {
		if t {
			trap++
		}
	}
	p.pr("one-way areas (no walk back to any spawn): %.1f%% of the map", pct(trap, len(g.Nodes)))
	if trap > 0 {
		p.flag("%.1f%% of the map has no walk back (pits or one-way drops); fine only if a teleport or lift leads out", pct(trap, len(g.Nodes)))
	}
	empty := 0
	for _, pk := range r.Pockets {
		if pk.Items == 0 && pk.Spawns == 0 {
			empty++
		}
	}
	p.pr("dead ends (one way in and out, under %.0f%% of the map): %d, %d with nothing in them", pocketMax*100, len(r.Pockets), empty)
	for i, pk := range r.Pockets {
		if i == 8 {
			p.pr("  ... %d more", len(r.Pockets)-8)
			break
		}
		p.pr("  %4.1f%% of the map, entered at (%.0f %.0f): %d spawns, %d pickups", pct(len(pk.Nodes), len(g.Nodes)),
			pk.Entry[0], pk.Entry[1], pk.Spawns, pk.Items)
	}
	for _, pk := range r.Pockets {
		if pk.Spawns > 0 && pk.Items == 0 {
			p.flag("dead end entered at (%.0f %.0f) has %d spawns and nothing to pick up: easy to camp", pk.Entry[0], pk.Entry[1], pk.Spawns)
		}
	}
	p.pr("choke points (the only link between two big parts): %d", len(r.Chokes))
	for _, c := range r.Chokes {
		p.pr("  at (%.0f %.0f) floor %.0f: splits the map %.0f%% / %.0f%%", c.At[0], c.At[1], c.Floor, c.Side*100, c.Rest*100)
		p.flag("choke point at (%.0f %.0f): one path joins %.0f%% of the map to the rest; a second route makes flanks",
			c.At[0], c.At[1], 100*min(c.Side, c.Rest))
	}
	main, off, levels := r.levels()
	p.pr("main floor height %.0f; %.0f%% of the walkable area is more than 64 units above or below it; %d floor levels with 5%%+ of the area",
		main, off, levels)
	if off < 10 {
		p.flag("the map is nearly flat (%.0f%% off the main floor): height gives fights variety", off)
	}
}

func (r *Report) printSight(p *printer, w World) {
	g := r.G
	p.pr("\n-- sightlines and traffic --")
	long, open := r.longShare(w)
	p.pr("share of the map with a sightline over %d units: %.0f%%; on average %.1f of 16 directions run that far", fightRange, long, open)
	for _, l := range r.Lines {
		p.pr("  %5.0f units from %s to %s", l.Len, at(l.A), at(l.B))
	}
	if open > 4 {
		p.flag("on average %.1f of 16 directions see past %d units: open ground where crossbow and gauss rule; break lines with cover", open, fightRange)
	}
	idle := 0
	for i, t := range r.Traffic {
		if t == 0 && !r.Trap[i] {
			idle++
		}
	}
	p.pr("area off every sensible route between spawns and pickups: %.0f%%", pct(idle, len(g.Nodes)))
	if pct(idle, len(g.Nodes)) > 40 {
		p.flag("%.0f%% of the map is off every sensible route between spawns and pickups: give players a reason to go there, or cut it", pct(idle, len(g.Nodes)))
	}
}

// printMoves says how much of the map each kind of move opens up, and which pickups need more than walking.
func (r *Report) printMoves(p *printer) {
	g := r.G
	p.pr("\n-- movement (what each kind of move adds, in this order) --")
	var count [numMoves + 1]int
	for _, m := range r.Needs {
		count[m]++
	}
	links := map[Move]int{}
	for _, es := range g.Out {
		for _, e := range es {
			links[e.Kind]++
		}
	}
	total := 0
	for m := range numMoves {
		total += count[m]
		extra := ""
		if m > MoveWalk {
			extra = fmt.Sprintf(" (+%.1f%%; %d links)", pct(count[m], len(g.Nodes)), links[m])
		}
		p.pr("  %-14s reaches %5.1f%% of the map%s", MoveNames[m], pct(total, len(g.Nodes)), extra)
	}
	if sp := r.Specials; sp != nil {
		p.pr("  map has %d ladders, %d push triggers, %d teleports, %d gravity triggers", len(sp.Ladders), len(sp.Pushes),
			len(sp.Teleports), len(sp.Gravity))
	}
	var need []string
	for _, it := range r.Pickups {
		if it.Node >= 0 && r.Needs[it.Node] > MoveWalk && TierOf(it.Class) != TierItem {
			need = append(need, fmt.Sprintf("%s %s (%s)", it.Class, at(it.Pos), MoveNames[r.Needs[it.Node]]))
		}
	}
	if len(need) > 0 {
		p.pr("  weapons that need more than walking: %s", strings.Join(need, ", "))
	}
}
