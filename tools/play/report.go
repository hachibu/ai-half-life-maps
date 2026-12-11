package play

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

// Thing is a spawn or pickup the report measures: Analyze builds the walk grid and measures it, Print writes it out.
type Thing struct {
	Class string
	Pos   [3]float64
}

// Tier sorts pickups by how much they change a fight.
type Tier int

// Pickup tiers.
const (
	TierItem   Tier = iota // ammo, health, armour
	TierStart              // what every player spawns with (crowbar, pistol)
	TierWeapon             // ordinary weapons
	TierPower              // weapons and items worth fighting over
)

// TierOf is a pickup's tier by class name.
func TierOf(class string) Tier {
	switch class {
	case "weapon_rpg", "weapon_gauss", "weapon_egon", "weapon_crossbow", "item_longjump":
		return TierPower
	case "weapon_crowbar", "weapon_9mmhandgun", "weapon_glock":
		return TierStart
	}
	if strings.HasPrefix(class, "weapon_") {
		return TierWeapon
	}
	return TierItem
}

// Placed is a Thing with the walk-grid node it stands on (-1 when it's off the grid: unreachable or floating).
type Placed struct {
	Thing
	Node int
}

// Pocket is a dead end: a part of the map with one way in and out.
type Pocket struct {
	Nodes  []int
	Entry  [2]float64 // centre of the cell just outside, where the way in starts
	Spawns int
	Items  int // pickups inside (a dead end with a reward is a choice; an empty one is a trap)
}

// Choke is the only connection between two big parts of the map.
type Choke struct {
	At         [2]float64
	Floor      float64
	Side, Rest float64 // share of the walkable area on each side
}

// Line is one long horizontal sightline.
type Line struct {
	A, B [3]float64
	Len  float64
}

// Report is everything the gameplay report measures; Print writes it out and Plan draws it.
type Report struct {
	Map      string
	G        *Graph
	Spawns   []Placed
	Pickups  []Placed
	Traffic  []float64 // per node: how many spawn->pickup/spawn shortest paths pass through it
	Trap     []bool    // per node: no walk leads back to a spawn from here
	Pockets  []Pocket
	Chokes   []Choke
	Lines    []Line
	SpawnLOS [][2]int // spawn index pairs that see each other at fighting range
	Capped   bool     // the grid hit its node limit; the report is partial
	Specials *Specials
	Needs    []Move // per node: the last move in MoveNames' order needed to get there from a spawn
}

// Analyze builds the walk grid from the spawns and measures the map.
func Analyze(name string, w World, spawns, pickups []Thing, sp *Specials, maxNodes int) *Report {
	r := &Report{Map: name}
	seeds := make([][3]float64, len(spawns))
	for i, s := range spawns {
		seeds[i] = s.Pos
	}
	r.G = Build(w, seeds, sp, maxNodes)
	r.Specials = sp
	r.Capped = len(r.G.Nodes) >= maxNodes
	for _, s := range spawns {
		node := r.G.Nearest(s.Pos[0], s.Pos[1], s.Pos[2]-feet)
		if node < 0 { // a spawn in the air (a sky drop) belongs where the player lands
			if z, ok := settle(w, s.Pos[0], s.Pos[1], s.Pos[2]); ok {
				node = r.G.Nearest(s.Pos[0], s.Pos[1], z-feet)
			}
		}
		r.Spawns = append(r.Spawns, Placed{s, node})
	}
	for _, p := range pickups {
		r.Pickups = append(r.Pickups, Placed{p, r.G.Nearest(p.Pos[0], p.Pos[1], p.Pos[2])})
	}
	r.needs()
	r.traffic()
	r.traps()
	r.deadEnds()
	r.sightlines(w)
	r.spawnSight(w)
	return r
}

func nodesOf(ps []Placed) []int {
	var out []int
	for _, p := range ps {
		if p.Node >= 0 {
			out = append(out, p.Node)
		}
	}
	return out
}

// traffic counts, for every node, the spawn-to-pickup and spawn-to-spawn trips it lies on a sensible route of:
// a detour through it costs at most 10% + 192 units more than the shortest walk. A rough picture of where players
// run (a shortest path alone is one grid cell wide).
func (r *Report) traffic() {
	g := r.G
	r.Traffic = make([]float64, len(g.Nodes))
	targets := append(nodesOf(r.Pickups), nodesOf(r.Spawns)...)
	seen := map[int]bool{}
	var to [][]float64 // per distinct target: walk distance from every node to it
	for _, t := range targets {
		if seen[t] {
			continue
		}
		seen[t] = true
		d, _ := g.Dijkstra([]int{t}, true)
		to = append(to, d)
	}
	for _, s := range r.Spawns {
		if s.Node < 0 {
			continue
		}
		from, _ := g.Dijkstra([]int{s.Node}, false)
		for _, dt := range to {
			best := dt[s.Node]
			if best == 0 || math.IsInf(best, 1) {
				continue
			}
			slack := best*1.1 + 192
			for i := range r.Traffic {
				if from[i]+dt[i] <= slack {
					r.Traffic[i]++
				}
			}
		}
	}
}

// needs works out, for every node, which moves it takes to get there from a spawn: walking alone, then walking and
// jumping, then adding ladders, push triggers and teleports in turn (MoveNames' order).
func (r *Report) needs() {
	g := r.G
	r.Needs = make([]Move, len(g.Nodes))
	seen := make([]bool, len(g.Nodes))
	var q []int
	for _, s := range nodesOf(r.Spawns) {
		if !seen[s] {
			seen[s] = true
			q = append(q, s)
		}
	}
	for m := range numMoves {
		// Everything reached so far can use the new move too: start from all of it.
		q = q[:0]
		for i, ok := range seen {
			if ok {
				q = append(q, i)
			}
		}
		for len(q) > 0 {
			i := q[0]
			q = q[1:]
			for _, e := range g.Out[i] {
				if e.Kind <= m && !seen[e.To] {
					seen[e.To], r.Needs[e.To] = true, m
					q = append(q, e.To)
				}
			}
		}
	}
	for i, ok := range seen {
		if !ok {
			r.Needs[i] = numMoves // only from somewhere no spawn leads (cannot happen: the grid grows from spawns)
		}
	}
}

// traps marks the nodes from which no walk leads back to any spawn (pits, one-way drops into closed rooms).
func (r *Report) traps() {
	dist, _ := r.G.Dijkstra(nodesOf(r.Spawns), true)
	r.Trap = make([]bool, len(dist))
	for i, d := range dist {
		r.Trap[i] = math.IsInf(d, 1)
	}
}

// pocketMax is the largest share of the map a dead end can be; anything bigger is a region with one entrance.
const pocketMax = 0.15

// regions splits the walk grid into rooms and passages: a node whose every neighbour is walkable, and whose
// neighbours' neighbours are too, is a room's core; connected cores are one room, and every other node joins the
// room it is nearest to (a doorway or narrow corridor ends up split between the rooms it joins). Grid points
// left without a core nearby (ledges, narrow catwalks) form regions of their own.
func (r *Report) regions() (cid []int, n int, adj []map[int][2]float64, multi map[[2]int]bool) {
	g := r.G
	nb := r.neighbours()
	clr := clearance(nb)
	cid = make([]int, len(g.Nodes))
	for i := range cid {
		cid[i] = -1
	}
	fill := func(seed int, ok func(int) bool) {
		cid[seed] = n
		st := []int{seed}
		for len(st) > 0 {
			i := st[len(st)-1]
			st = st[:len(st)-1]
			for _, j := range nb[i] {
				if cid[j] < 0 && ok(j) {
					cid[j] = n
					st = append(st, j)
				}
			}
		}
		n++
	}
	core := func(i int) bool { return clr[i] < 0 || clr[i] >= 2 }
	for i := range cid {
		if cid[i] < 0 && core(i) {
			fill(i, core)
		}
	}
	grow(cid, nb)
	for i := range cid {
		if cid[i] < 0 {
			fill(i, func(int) bool { return true })
		}
	}
	adj, multi = r.links(cid, n, nb)
	return cid, n, adj, multi
}

// neighbours is each node's neighbours either way along the grid's moves, jumps left out: a jump mostly crosses
// the same doorway a walk does, and would join rooms past it.
func (r *Report) neighbours() [][]int {
	nb := make([][]int, len(r.G.Nodes))
	link := func(a, b int) {
		if !slices.Contains(nb[a], b) {
			nb[a] = append(nb[a], b)
		}
	}
	for i, es := range r.G.Out {
		for _, e := range es {
			if e.Kind != MoveJump {
				link(i, e.To)
				link(e.To, i)
			}
		}
	}
	return nb
}

// clearance is each node's number of steps from the nearest node that lacks a neighbour (a wall or a ledge next
// to it); -1 where no such node is connected.
func clearance(nb [][]int) []int {
	clr := make([]int, len(nb))
	var q []int
	for i := range clr {
		clr[i] = -1
		if len(nb[i]) < len(dirs) {
			clr[i] = 0
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		i := q[0]
		q = q[1:]
		for _, j := range nb[i] {
			if clr[j] < 0 {
				clr[j] = clr[i] + 1
				q = append(q, j)
			}
		}
	}
	return clr
}

// grow spreads the regions already in cid outwards into unassigned (-1) nodes, all at once, one step at a time.
func grow(cid []int, nb [][]int) {
	var front []int
	for i, c := range cid {
		if c >= 0 {
			front = append(front, i)
		}
	}
	for len(front) > 0 {
		var next []int
		for _, i := range front {
			for _, j := range nb[i] {
				if cid[j] < 0 {
					cid[j] = cid[i]
					next = append(next, j)
				}
			}
		}
		front = next
	}
}

// doorGap is how far apart two crossings between the same pair of regions must be to count as two ways through
// (two doors) rather than one wide doorway.
const doorGap = 192

// links are the links between regions, each with where it is (the first crossing found), and the pairs of regions
// joined by two or more separate doorways (crossings doorGap or more apart): those are never one way in.
func (r *Report) links(cid []int, n int, nb [][]int) ([]map[int][2]float64, map[[2]int]bool) {
	g := r.G
	adj := make([]map[int][2]float64, n)
	for i := range adj {
		adj[i] = map[int][2]float64{}
	}
	multi := map[[2]int]bool{}
	for i, js := range nb {
		for _, j := range js {
			a, b := cid[i], cid[j]
			if a == b {
				continue
			}
			m := [2]float64{(g.Nodes[i].X + g.Nodes[j].X) / 2, (g.Nodes[i].Y + g.Nodes[j].Y) / 2}
			first, ok := adj[a][b]
			switch {
			case !ok:
				adj[a][b], adj[b][a] = m, m
			case math.Hypot(m[0]-first[0], m[1]-first[1]) >= doorGap:
				multi[[2]int{a, b}], multi[[2]int{b, a}] = true, true
			}
		}
	}
	return adj, multi
}

func (r *Report) deadEnds() {
	g := r.G
	if len(g.Nodes) == 0 {
		return
	}
	cid, nr, adj, multi := r.regions()
	weight := make([]int, nr)
	members := make([][]int, nr)
	for i, c := range cid {
		weight[c]++
		members[c] = append(members[c], i)
	}
	// Tarjan's bridges over the part of the map the first placed spawn is in, with DFS-order ranges for subtrees.
	root := -1
	for _, s := range r.Spawns {
		if s.Node >= 0 {
			root = cid[s.Node]
			break
		}
	}
	if root < 0 {
		return
	}
	n := len(weight)
	tin, low, tout, sub := make([]int, n), make([]int, n), make([]int, n), make([]int, n)
	order := []int{}
	for i := range tin {
		tin[i] = -1
	}
	type bridge struct{ parent, child int }
	var bridges []bridge
	var dfs func(v, p int)
	dfs = func(v, p int) {
		tin[v], low[v] = len(order), len(order)
		order = append(order, v)
		sub[v] = weight[v]
		nb := make([]int, 0, len(adj[v]))
		for u := range adj[v] {
			nb = append(nb, u)
		}
		sort.Ints(nb) // deterministic output
		for _, u := range nb {
			if u == p {
				continue
			}
			if tin[u] >= 0 {
				low[v] = min(low[v], tin[u])
				continue
			}
			dfs(u, v)
			sub[v] += sub[u]
			low[v] = min(low[v], low[u])
			if low[u] > tin[v] && !multi[[2]int{v, u}] { // separate doors between the same two rooms are two ways in
				bridges = append(bridges, bridge{v, u})
			}
		}
		tout[v] = len(order)
	}
	dfs(root, -1)
	total := float64(sub[root])
	type side struct {
		clusters []int
		entry    [2]float64
		w        int
	}
	var sides []side
	for _, b := range bridges {
		in := float64(sub[b.child]) / total
		switch {
		case in <= pocketMax:
			sides = append(sides, side{order[tin[b.child]:tout[b.child]], adj[b.parent][b.child], sub[b.child]})
		case 1-in <= pocketMax:
			var rest []int
			for _, c := range order {
				if tin[c] < tin[b.child] || tin[c] >= tout[b.child] {
					rest = append(rest, c)
				}
			}
			sides = append(sides, side{rest, adj[b.parent][b.child], int(total) - sub[b.child]})
		default:
			nn := g.Nodes[members[b.child][0]]
			r.Chokes = append(r.Chokes, Choke{adj[b.parent][b.child], nn.Floor(), in, 1 - in})
		}
	}
	// Keep only the biggest of nested dead ends.
	sort.SliceStable(sides, func(i, j int) bool { return sides[i].w > sides[j].w })
	taken := map[int]bool{}
	for _, s := range sides {
		if taken[s.clusters[0]] {
			continue
		}
		p := Pocket{Entry: s.entry}
		in := map[int]bool{}
		for _, c := range s.clusters {
			taken[c], in[c] = true, true
			p.Nodes = append(p.Nodes, members[c]...)
		}
		for _, sp := range r.Spawns {
			if sp.Node >= 0 && in[cid[sp.Node]] {
				p.Spawns++
			}
		}
		for _, it := range r.Pickups {
			if it.Node >= 0 && in[cid[it.Node]] {
				p.Items++
			}
		}
		r.Pockets = append(r.Pockets, p)
	}
}

// sightlines samples every other grid point (64-unit spacing) in 16 directions at eye height and keeps the
// longest lines.
func (r *Report) sightlines(w World) {
	const limit = 8192
	var lines []Line
	for _, n := range r.G.Nodes {
		if int(math.Round(n.X/Cell))%2 != 0 || int(math.Round(n.Y/Cell))%2 != 0 {
			continue
		}
		e := n.Eye()
		for k := range 16 {
			a := float64(k) * math.Pi / 8
			dx, dy := math.Cos(a), math.Sin(a)
			l := Ray(w, e, dx, dy, limit)
			if l >= 1024 {
				lines = append(lines, Line{e, [3]float64{e[0] + dx*l, e[1] + dy*l, e[2]}, l})
			}
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].Len > lines[j].Len })
	// The longest few that aren't the same line seen from a neighbouring point.
	for _, l := range lines {
		dup := false
		for _, k := range r.Lines {
			if near(l.A, k.A) && near(l.B, k.B) || near(l.A, k.B) && near(l.B, k.A) {
				dup = true
				break
			}
		}
		if !dup {
			r.Lines = append(r.Lines, l)
			if len(r.Lines) == 5 {
				break
			}
		}
	}
}

// near is whether a and b are within 512 units of each other across the floor.
func near(a, b [3]float64) bool { return math.Hypot(a[0]-b[0], a[1]-b[1]) < 512 }

// fightRange is how far apart two players can be and still shoot each other effectively with ordinary weapons.
const fightRange = 2048

// exposeRadius is how far around a power weapon the report looks for places that can see it.
const exposeRadius = 1024

func (r *Report) spawnSight(w World) {
	for i := range r.Spawns {
		for j := i + 1; j < len(r.Spawns); j++ {
			a, b := r.Spawns[i].Pos, r.Spawns[j].Pos
			a[2] += eye
			b[2] += eye
			if math.Hypot(a[0]-b[0], a[1]-b[1]) <= fightRange && Sees(w, a, b) {
				r.SpawnLOS = append(r.SpawnLOS, [2]int{i, j})
			}
		}
	}
}

// ---------------------------------------------------------------- printing

func secs(d float64) string {
	if math.IsInf(d, 1) {
		return "never"
	}
	return fmt.Sprintf("%.1f s", d/RunSpeed)
}

func at(p [3]float64) string { return fmt.Sprintf("(%.0f %.0f %.0f)", p[0], p[1], p[2]) }

func pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return 100 * float64(a) / float64(b)
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[len(s)/2]
}

func (r *Report) countTier(t Tier) int {
	n := 0
	for _, p := range r.Pickups {
		if TierOf(p.Class) == t {
			n++
		}
	}
	return n
}

func (r *Report) tierNodes(t Tier) []int {
	var out []int
	for _, p := range r.Pickups {
		if p.Node >= 0 && (TierOf(p.Class) == t || t == TierWeapon && TierOf(p.Class) == TierPower) {
			out = append(out, p.Node)
		}
	}
	return out
}

func minOf(dist []float64, at []int) float64 {
	m := math.Inf(1)
	for _, i := range at {
		m = min(m, dist[i])
	}
	return m
}

func maxOf(v []float64) float64 {
	m := 0.0
	for _, x := range v {
		if !math.IsInf(x, 1) {
			m = max(m, x)
		}
	}
	return m
}

func minF(v []float64) float64 {
	m := math.Inf(1)
	for _, x := range v {
		m = min(m, x)
	}
	return m
}

// sampleNodes is about n nodes spread evenly through the grid (in build order, which is breadth-first).
func (r *Report) sampleNodes(n int) []int {
	step := max(1, len(r.G.Nodes)/n)
	var out []int
	for i := 0; i < len(r.G.Nodes); i += step {
		if !r.Trap[i] {
			out = append(out, i)
		}
	}
	return out
}

// levels is the main floor height, the share of the area more than 64 units off it, and how many 96-unit height
// bands hold at least 5% of the area.
func (r *Report) levels() (float64, float64, int) {
	hist := map[int]int{}
	for _, n := range r.G.Nodes {
		hist[int(math.Round(n.Floor()/16))]++
	}
	best, bc := 0, -1
	for k, c := range hist {
		if c > bc || c == bc && k < best {
			best, bc = k, c
		}
	}
	main := float64(best * 16)
	off := 0
	bands := map[int]int{}
	for _, n := range r.G.Nodes {
		if math.Abs(n.Floor()-main) > 64 {
			off++
		}
		bands[int(math.Floor((n.Floor()-main+48)/96))]++
	}
	levels := 0
	for _, c := range bands {
		if c*20 >= len(r.G.Nodes) {
			levels++
		}
	}
	return main, pct(off, len(r.G.Nodes)), levels
}

// longShare is the share of sampled nodes with a horizontal sightline longer than fightRange, and how many of 16
// directions run that far on average.
func (r *Report) longShare(w World) (float64, float64) {
	sample := r.sampleNodes(2000)
	long, dirs := 0, 0
	for _, i := range sample {
		e := r.G.Nodes[i].Eye()
		seen := false
		for k := range 16 {
			a := float64(k) * math.Pi / 8
			if Ray(w, e, math.Cos(a), math.Sin(a), fightRange+16) > fightRange {
				dirs++
				seen = true
			}
		}
		if seen {
			long++
		}
	}
	return pct(long, len(sample)), float64(dirs) / float64(max(1, len(sample)))
}
