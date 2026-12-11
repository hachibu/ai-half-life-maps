// Package play measures how a compiled deathmatch map plays: where players can stand and which moves get them
// there (walking, jumping, ladders, push triggers, teleports), how far spawns are from weapons, what spawns can
// see, long sightlines, dead ends, height and which areas nobody passes through. It answers questions the
// structure and route checks don't ask, so it reports instead of failing a build.
package play

import (
	"math"

	"halflifemaps/tools/walker"
)

// World is what the walk grid (Build) and the sight checks need from a compiled map (bspfile.BSP is one).
type World interface {
	walker.World
	// Opaque reports whether point p blocks sight (solid or sky in the render hull).
	Opaque(p [3]float64) bool
}

const (
	// Cell is the walk grid's spacing in units: one player width.
	Cell = 32
	// RunSpeed is a deathmatch player's running speed (sv_maxspeed 320), used to turn distances into seconds.
	RunSpeed = 320.0
	// eye is the view height above a standing player's centre.
	eye = 28
	// feet is how far a standing player's feet are below the centre.
	feet = 36
	// floorMatch is how close two heights at one grid point must be to count as the same floor (half a player).
	floorMatch = 36
	// lowest is where a falling walk gives up: below this the player fell out of the world.
	lowest = -3900
)

// Node is one place a player can stand: X, Y on the grid and Z the player's centre.
type Node struct{ X, Y, Z float64 }

// Floor is the height of the node's floor.
func (n Node) Floor() float64 { return n.Z - feet }

// Eye is the node's view point.
func (n Node) Eye() [3]float64 { return [3]float64{n.X, n.Y, n.Z + eye} }

// Edge is a one-way move to another node. Cost is in units of running distance (seconds times RunSpeed).
type Edge struct {
	To   int
	Cost float64
	Kind Move
}

// Move is how a player gets along an edge.
type Move int

// Moves, in the order the report adds them up.
const (
	MoveWalk     Move = iota // walking, stepping up to 18 units, dropping, swimming
	MoveJump                 // a running crouch-jump (or a straight one)
	MoveLadder               // climbing a func_ladder
	MovePush                 // carried by a trigger_push (launch pads, zip lines)
	MoveTeleport             // a trigger_teleport
	numMoves
)

// MoveNames name the moves in the report.
var MoveNames = [numMoves]string{"walking", "jumping", "ladders", "push triggers", "teleports"}

// Graph is every place a player can reach from the seeds, with the moves between them. Moves are one-way where
// the player drops off a ledge.
type Graph struct {
	Nodes []Node
	Out   [][]Edge
	In    [][]Edge
	at    map[[2]int][]int
}

// nudges are the offsets tried within a grid cell, grid point first (15, not 16, keeps the point in its cell).
var nudges = [...][2]float64{{0, 0}, {15, 0}, {-15, 0}, {0, 15}, {0, -15}, {15, 15}, {-15, 15}, {15, -15}, {-15, -15}}

var dirs = [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

func gridKey(x, y float64) [2]int {
	return [2]int{int(math.Round(x / Cell)), int(math.Round(y / Cell))}
}

// Find returns the node at grid point (x, y) whose centre is within floorMatch of z, or -1.
func (g *Graph) Find(x, y, z float64) int {
	for _, i := range g.at[gridKey(x, y)] {
		if math.Abs(g.Nodes[i].Z-z) < floorMatch {
			return i
		}
	}
	return -1
}

func (g *Graph) add(n Node) int {
	i := len(g.Nodes)
	g.Nodes = append(g.Nodes, n)
	g.Out = append(g.Out, nil)
	g.In = append(g.In, nil)
	k := gridKey(n.X, n.Y)
	g.at[k] = append(g.at[k], i)
	return i
}

// settle drops a standing player at (x, y, z) to the floor below; ok is false when there's no room or no floor.
func settle(w World, x, y, z float64) (float64, bool) {
	if !w.PlayerFree([3]float64{x, y, z}) {
		return z, false
	}
	for z > lowest && w.PlayerFree([3]float64{x, y, z - 1}) {
		z--
	}
	return z, z > lowest
}

// Build floods the walk grid from the seed points (player centres, e.g. spawn origins). Walking follows the route
// walker's rules: step up at most 18 units, drop any distance, swim in water. On top of that it jumps (a running
// crouch-jump in each of 8 directions, or straight up), climbs the ladders, rides the push triggers and takes the
// teleports in sp (nil for none), in the gravity of the trigger_gravity volumes there. Doors, lifts and moving
// platforms are not modelled, so places reached only that way are missing.
func Build(w World, seeds [][3]float64, sp *Specials, maxNodes int) *Graph {
	if sp == nil {
		sp = &Specials{}
	}
	b := &builder{
		w: w, wk: walker.Walker{M: w}, sp: sp, g: &Graph{at: map[[2]int][]int{}}, max: maxNodes,
		exits: map[int][]int{}, dests: map[int]int{},
	}
	for _, s := range seeds {
		b.seed(s)
	}
	for len(b.queue) > 0 && len(b.g.Nodes) < maxNodes {
		i := b.queue[0]
		b.queue = b.queue[1:]
		b.walk(i)
		b.jumps(i)
		b.specials(i)
	}
	return b.g
}

// builder is the state of one Build.
type builder struct {
	w     World
	wk    walker.Walker
	sp    *Specials
	g     *Graph
	queue []int
	max   int
	exits map[int][]int // per ladder: the nodes where a climber gets on and off
	dests map[int]int   // per teleport: the node it lands on (-1: nowhere to stand)
}

func (b *builder) seed(s [3]float64) {
	g, w := b.g, b.w
	x, y := math.Round(s[0]/Cell)*Cell, math.Round(s[1]/Cell)*Cell
	z, ok := settle(w, x, y, s[2])
	if !ok {
		// The seed's grid point is blocked (spawn against a wall): walk there from the seed itself.
		sz, sok := settle(w, s[0], s[1], s[2])
		if !sok {
			return
		}
		okw, _, f := b.wk.Walk(sz-feet, [][2]float64{{s[0], s[1]}, {x, y}})
		if !okw {
			return
		}
		z = f + feet
	}
	if g.Find(x, y, z) < 0 {
		b.queue = append(b.queue, g.add(Node{x, y, z}))
	}
}

// node returns the node at (x, y, z), adding and queueing it when it's new.
func (b *builder) node(x, y, z float64) int {
	if j := b.g.Find(x, y, z); j >= 0 {
		return j
	}
	j := b.g.add(Node{x, y, z})
	b.queue = append(b.queue, j)
	return j
}

// link adds a one-way move from i to j unless one of the same kind is there.
func (b *builder) link(i, j int, cost float64, kind Move) {
	if i == j {
		return
	}
	for _, e := range b.g.Out[i] {
		if e.To == j && e.Kind == kind {
			return
		}
	}
	b.g.Out[i] = append(b.g.Out[i], Edge{j, cost, kind})
	b.g.In[j] = append(b.g.In[j], Edge{i, cost, kind})
}

// walk links node i to its walkable neighbours: the grid point itself first, then points nudged within its cell
// (a 56-unit stair or a gap beside a railing has room for a player only off the grid).
func (b *builder) walk(i int) {
	n := b.g.Nodes[i]
	for _, d := range dirs {
		gx, gy := math.Round(n.X/Cell)*Cell+float64(d[0]*Cell), math.Round(n.Y/Cell)*Cell+float64(d[1]*Cell)
		for _, o := range nudges {
			nx, ny := gx+o[0], gy+o[1]
			ok, _, f := b.wk.Walk(n.Floor(), [][2]float64{{n.X, n.Y}, {nx, ny}})
			if !ok || f+feet <= lowest {
				continue
			}
			j := b.node(nx, ny, f+feet)
			b.link(i, j, math.Hypot(b.g.Nodes[j].X-n.X, b.g.Nodes[j].Y-n.Y), MoveWalk)
			break
		}
	}
}

// Nearest is the node closest to (x, y) whose floor is at most 64 units below floor or 16 above it (pickups
// rest a little above the floor), preferring nodes at about that height; -1 when none is within 96 units.
func (g *Graph) Nearest(x, y, floor float64) int {
	best, bd := -1, 96.0*96.0
	k := gridKey(x, y)
	for dx := -3; dx <= 3; dx++ {
		for dy := -3; dy <= 3; dy++ {
			for _, i := range g.at[[2]int{k[0] + dx, k[1] + dy}] {
				n := g.Nodes[i]
				ddz := n.Floor() - floor
				if ddz < -64 || ddz > 16 {
					continue
				}
				d := (n.X-x)*(n.X-x) + (n.Y-y)*(n.Y-y) + ddz*ddz
				if d < bd {
					best, bd = i, d
				}
			}
		}
	}
	return best
}

// Dijkstra returns walk distances from the nearest of srcs to every node (math.Inf for unreachable) and each
// node's previous node on its shortest path (-1 at a source). With reverse it follows edges backwards: distances
// *to* the nearest source.
func (g *Graph) Dijkstra(srcs []int, reverse bool) ([]float64, []int32) {
	dist := make([]float64, len(g.Nodes))
	prev := make([]int32, len(g.Nodes))
	for i := range dist {
		dist[i], prev[i] = math.Inf(1), -1
	}
	adj := g.Out
	if reverse {
		adj = g.In
	}
	h := &heap{}
	for _, s := range srcs {
		if s >= 0 {
			dist[s] = 0
			h.push(s, 0)
		}
	}
	for h.len() > 0 {
		i, d := h.pop()
		if d > dist[i] {
			continue
		}
		for _, e := range adj[i] {
			if nd := d + e.Cost; nd < dist[e.To] {
				dist[e.To], prev[e.To] = nd, int32(i) //nolint:gosec // node counts are capped far below 2^31
				h.push(e.To, nd)
			}
		}
	}
	return dist, prev
}

// heap is a binary min-heap of (node, distance).
type heap struct {
	n []int
	d []float64
}

func (h *heap) len() int { return len(h.n) }

func (h *heap) push(n int, d float64) {
	h.n, h.d = append(h.n, n), append(h.d, d)
	for i := len(h.n) - 1; i > 0; {
		p := (i - 1) / 2
		if h.d[p] <= h.d[i] {
			break
		}
		h.n[p], h.n[i], h.d[p], h.d[i] = h.n[i], h.n[p], h.d[i], h.d[p]
		i = p
	}
}

func (h *heap) pop() (int, float64) {
	n, d := h.n[0], h.d[0]
	last := len(h.n) - 1
	h.n[0], h.d[0] = h.n[last], h.d[last]
	h.n, h.d = h.n[:last], h.d[:last]
	for i := 0; ; {
		l, r, m := 2*i+1, 2*i+2, i
		if l < last && h.d[l] < h.d[m] {
			m = l
		}
		if r < last && h.d[r] < h.d[m] {
			m = r
		}
		if m == i {
			break
		}
		h.n[m], h.n[i], h.d[m], h.d[i] = h.n[i], h.n[m], h.d[i], h.d[m]
		i = m
	}
	return n, d
}

// Sees reports whether nothing solid lies between a and b (render hull, sampled every 8 units). Brush entities
// (doors, func_walls, glass) don't block: the check is about the world's shape.
func Sees(w World, a, b [3]float64) bool {
	d := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
	l := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	n := int(l / 8)
	for i := 1; i < n; i++ {
		t := float64(i) / float64(n)
		if w.Opaque([3]float64{a[0] + d[0]*t, a[1] + d[1]*t, a[2] + d[2]*t}) {
			return false
		}
	}
	return true
}

// Ray is how far a horizontal line of sight runs from p in direction (dx, dy) (unit), up to limit, in 16-unit steps.
func Ray(w World, p [3]float64, dx, dy, limit float64) float64 {
	for t := 16.0; t <= limit; t += 16 {
		if w.Opaque([3]float64{p[0] + dx*t, p[1] + dy*t, p[2]}) {
			return t - 16
		}
	}
	return limit
}
