package play

import "math"

// Box is an axis-aligned volume: a trigger or ladder's bounds.
type Box struct{ Min, Max [3]float64 }

// touches reports whether a standing player whose centre is at p overlaps the box (what makes a trigger fire).
func (b Box) touches(p [3]float64) bool {
	half := [3]float64{16, 16, feet}
	for k := range 3 {
		if p[k]+half[k] < b.Min[k] || p[k]-half[k] > b.Max[k] {
			return false
		}
	}
	return true
}

func (b Box) contains(p [3]float64) bool {
	for k := range 3 {
		if p[k] < b.Min[k] || p[k] > b.Max[k] {
			return false
		}
	}
	return true
}

func (b Box) volume() float64 {
	return (b.Max[0] - b.Min[0]) * (b.Max[1] - b.Min[1]) * (b.Max[2] - b.Min[2])
}

// Push is a trigger_push: while a player touches it, Vel is added to their movement, and it stays with them when
// they leave (the engine's base velocity).
type Push struct {
	Box
	Vel [3]float64
}

// Teleport is a trigger_teleport and where it sends players (the destination entity's origin: the feet land there).
// A teleport switched by a master counts as open.
type Teleport struct {
	Box
	Dest [3]float64
}

// Gravity is a trigger_gravity: G times normal gravity inside it.
type Gravity struct {
	Box
	G float64
}

// Specials are the map's ways of moving besides walking and jumping.
type Specials struct {
	Movers    []Box // doors, lifts, trains: what stands on them is off the walk grid, and that's fine
	Ladders   []Box
	Pushes    []Push
	Teleports []Teleport
	Gravity   []Gravity
}

// Movement constants (Half-Life's defaults).
const (
	gravity  = 800.0 // sv_gravity, units/s²
	jumpUp   = 63.0  // a crouch-jump lifts the feet about 63 units (45 standing, plus tucked legs)
	flightDT = 1.0 / 60
	flightT  = 8.0 // longest flight simulated, in seconds (low gravity floats for a long time)
	climb    = 200.0
)

// gravityAt is the gravity factor at p: the smallest trigger_gravity volume containing it, else 1. (The engine
// keeps a player's gravity after they leave the volume; the smallest volume is a fair guess where they overlap.)
func (s *Specials) gravityAt(p [3]float64) float64 {
	g, best := 1.0, math.Inf(1)
	for _, v := range s.Gravity {
		if v.contains(p) && v.volume() < best {
			g, best = v.G, v.volume()
		}
	}
	return g
}

// pushAt is the sum of the push triggers' velocities that a player at p touches.
func (s *Specials) pushAt(p [3]float64) ([3]float64, bool) {
	var v [3]float64
	in := false
	for _, ps := range s.Pushes {
		if ps.touches(p) {
			v = [3]float64{v[0] + ps.Vel[0], v[1] + ps.Vel[1], v[2] + ps.Vel[2]}
			in = true
		}
	}
	return v, in
}

// fly simulates a player leaving p with velocity v (vertical and carried) while holding run in a direction
// (input, horizontal): gravity, push triggers and collisions with the world, until they stand on something. It
// returns the landing point (player centre), the time taken and whether a push trigger carried them.
func (b *builder) fly(p, v, input [3]float64) (land [3]float64, t float64, pushed, ok bool) {
	w, sp := b.w, b.sp
	free := func(q [3]float64) bool { return w.PlayerFree(q) }
	var lastBase [3]float64
	for t = 0; t < flightT; t += flightDT {
		base, in := sp.pushAt(p)
		if in {
			pushed = true
		} else if lastBase != ([3]float64{}) {
			v = [3]float64{v[0] + lastBase[0], v[1] + lastBase[1], v[2] + lastBase[2]} // leaving keeps the push
		}
		lastBase = base
		d := [3]float64{
			(v[0] + input[0] + base[0]) * flightDT,
			(v[1] + input[1] + base[1]) * flightDT,
			(v[2] + base[2]) * flightDT,
		}
		if h := [3]float64{p[0] + d[0], p[1] + d[1], p[2]}; free(h) {
			p = h
		} else {
			v[0], v[1] = 0, 0 // a wall stops what carried them; held input pushes on, so a jumper climbs a ledge it clears
		}
		up := [3]float64{p[0], p[1], p[2] + d[2]}
		switch {
		case free(up):
			p = up
		case d[2] > 0:
			v[2] = 0 // hit a ceiling
		default:
			for free([3]float64{p[0], p[1], p[2] - 1}) { // fell onto something: settle on it
				p[2]--
			}
			return p, t, pushed, true
		}
		v[2] -= gravity * sp.gravityAt(p) * flightDT
		if w.WaterLevel(p) >= 2 {
			z, ok := settle(w, p[0], p[1], p[2])
			return [3]float64{p[0], p[1], z}, t, pushed, ok
		}
		if p[2] < lowest {
			return p, t, pushed, false
		}
	}
	return p, t, pushed, false
}

// runDirs are the 8 directions a player can run in, plus standing still.
var runDirs = func() [9][3]float64 {
	var out [9][3]float64
	for k := range 8 {
		a := float64(k) * math.Pi / 4
		out[k] = [3]float64{math.Cos(a) * RunSpeed, math.Sin(a) * RunSpeed, 0}
	}
	return out
}()

// jumps links node i to where a running crouch-jump in each direction (or a standing one) lands, when that's
// somewhere walking from i doesn't already lead to directly.
func (b *builder) jumps(i int) {
	n := b.g.Nodes[i]
	g := b.sp.gravityAt([3]float64{n.X, n.Y, n.Z})
	vz := math.Sqrt(2 * gravity * g * jumpUp)
	for _, in := range runDirs {
		b.flight(i, [3]float64{0, 0, vz}, in, MoveJump)
	}
}

// flight links node i to where a flight from it lands; kind is the move unless a push trigger carried the player.
func (b *builder) flight(i int, v, input [3]float64, kind Move) {
	n := b.g.Nodes[i]
	land, t, pushed, ok := b.fly([3]float64{n.X, n.Y, n.Z}, v, input)
	if !ok || math.Hypot(land[0]-n.X, land[1]-n.Y) < Cell/2 && math.Abs(land[2]-n.Z) < 8 {
		return
	}
	if pushed {
		kind = MovePush
	}
	// Land on the cell's grid point when the same floor is there, so the grid stays regular.
	gx, gy := math.Round(land[0]/Cell)*Cell, math.Round(land[1]/Cell)*Cell
	if z, ok := settle(b.w, gx, gy, land[2]+2); ok && math.Abs(z-land[2]) <= 8 {
		land = [3]float64{gx, gy, z}
	}
	j := b.node(land[0], land[1], land[2])
	if kind == MoveJump {
		for _, e := range b.g.Out[i] {
			if e.To == j && e.Kind == MoveWalk {
				return // a step does the same
			}
		}
	}
	b.link(i, j, max(t, flightDT)*RunSpeed, kind)
}

// specials links node i through the ladders, push triggers and teleports a player standing there touches.
func (b *builder) specials(i int) {
	n := b.g.Nodes[i]
	p := [3]float64{n.X, n.Y, n.Z}
	for k, l := range b.sp.Ladders {
		grow := Box{[3]float64{l.Min[0] - 4, l.Min[1] - 4, l.Min[2]}, [3]float64{l.Max[0] + 4, l.Max[1] + 4, l.Max[2]}}
		if !grow.touches(p) {
			continue
		}
		for _, j := range b.ladderExits(k) {
			c := math.Abs(b.g.Nodes[j].Z-n.Z)/climb*RunSpeed + Cell
			b.link(i, j, c, MoveLadder)
			b.link(j, i, c, MoveLadder)
		}
	}
	for _, ps := range b.sp.Pushes {
		if ps.touches(p) {
			for _, in := range runDirs {
				b.flight(i, [3]float64{}, in, MovePush)
			}
		}
	}
	for k, tp := range b.sp.Teleports {
		if !tp.touches(p) {
			continue
		}
		if j := b.teleportDest(k); j >= 0 {
			b.link(i, j, Cell, MoveTeleport)
		}
	}
}

// ladderExits are the places a climber can step off ladder k: ledges beside it every 16 units up its length and
// on top of it (made into nodes the first time it's asked).
func (b *builder) ladderExits(k int) []int {
	if ex, ok := b.exits[k]; ok {
		return ex
	}
	l := b.sp.Ladders[k]
	cx, cy := (l.Min[0]+l.Max[0])/2, (l.Min[1]+l.Max[1])/2
	hx, hy := (l.Max[0]-l.Min[0])/2, (l.Max[1]-l.Min[1])/2
	var ex []int
	seen := map[int]bool{}
	heights := []float64{l.Max[2]} // the top, then every 16 units up from the bottom
	for fz := l.Min[2]; fz < l.Max[2]; fz += 16 {
		heights = append(heights, fz)
	}
	for _, fz := range heights {
		for _, d := range [][2]float64{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			for _, o := range []float64{18, 34, 50} {
				if d == [2]float64{} && o > 18 {
					break
				}
				x, y := cx+d[0]*(hx+o), cy+d[1]*(hy+o)
				z, ok := b.standAbove(x, y, fz)
				if !ok || z-feet < fz-20 { // nothing to stand on here: they'd fall, which walking covers
					continue
				}
				j := b.node(x, y, z)
				if !seen[j] {
					seen[j] = true
					ex = append(ex, j)
				}
				break
			}
		}
	}
	b.exits[k] = ex
	for _, a := range ex {
		for _, c := range ex {
			cost := math.Abs(b.g.Nodes[a].Z-b.g.Nodes[c].Z)/climb*RunSpeed + Cell
			b.link(a, c, cost, MoveLadder)
		}
	}
	return ex
}

// teleportDest is the node teleport k lands on, -1 when there's no room to stand there or no world floor within
// 128 units below (then it lands on a brush entity, like a moving platform, which the grid doesn't model).
func (b *builder) teleportDest(k int) int {
	if j, ok := b.dests[k]; ok {
		return j
	}
	d := b.sp.Teleports[k].Dest
	j := -1
	// The engine puts the player's feet one unit above the destination's origin.
	if z, ok := settle(b.w, d[0], d[1], d[2]+feet+1); ok && z-feet >= d[2]-128 {
		j = b.node(d[0], d[1], z)
	}
	b.dests[k] = j
	return j
}

// standAbove settles a player stepping off a ladder at (x, y) with their feet at about fz: from the first height up
// to 24 units above that has room (the ledge's top may sit a little above the ladder's).
func (b *builder) standAbove(x, y, fz float64) (float64, bool) {
	for up := 2.0; up <= 24; up += 6 {
		if z, ok := settle(b.w, x, y, fz+feet+up); ok {
			return z, true
		}
	}
	return 0, false
}
