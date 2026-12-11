package play

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
)

// The plan's colours: Plan draws the walk grid from above, one panel per floor level.
var (
	planBG      = paint.Col{18, 20, 24}
	planLow     = paint.Col{40, 70, 140}
	planMid     = paint.Col{60, 150, 150}
	planHigh    = paint.Col{235, 220, 120}
	planTraffic = paint.Col{255, 70, 40}
	planPocket  = paint.Col{200, 60, 220}
	planTrap    = paint.Col{110, 0, 140}
	planSpawn   = paint.Col{90, 230, 90}
	planPower   = paint.Col{255, 40, 40}
	planWeapon  = paint.Col{255, 170, 40}
	planItem    = paint.Col{170, 170, 170}
	planLine    = paint.Col{255, 255, 255}
	planChoke   = paint.Col{60, 220, 255}
	planText    = paint.Col{230, 230, 230}
	planInk     = paint.Col{0, 0, 0}
	planMove    = paint.Col{255, 255, 255}
	planPush    = paint.Col{255, 90, 200}
)

func lerp(a, b paint.Col, t float64) paint.Col {
	return paint.Col{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

// heightCol maps t in 0..1 (low..high floor) to the plan's height ramp.
func heightCol(t float64) paint.Col {
	t = min(max(t, 0), 1)
	if t < 0.5 {
		return lerp(planLow, planMid, t*2)
	}
	return lerp(planMid, planHigh, (t-0.5)*2)
}

// panelBands splits the walkable floor into at most 4 height ranges to draw as separate panels, so a basement
// isn't hidden under the street: 96-unit bands holding 3%+ of the area start panels (neighbouring ones share a
// panel), and the rest join the nearest panel. It returns each node's panel and each panel's floor range.
func (r *Report) panelBands(main float64) ([]int, [][2]float64) {
	band := func(f float64) int { return int(math.Floor((f - main + 48) / 96)) }
	count := map[int]int{}
	for _, n := range r.G.Nodes {
		count[band(n.Floor())]++
	}
	var major []int
	for b, c := range count {
		if c*100 >= 3*len(r.G.Nodes) {
			major = append(major, b)
		}
	}
	sort.Ints(major)
	// Group consecutive major bands; merge the closest groups until there are at most 4.
	var groups [][2]int
	for _, b := range major {
		if len(groups) > 0 && groups[len(groups)-1][1] == b-1 {
			groups[len(groups)-1][1] = b
		} else {
			groups = append(groups, [2]int{b, b})
		}
	}
	for len(groups) > 4 {
		bi, gap := 0, math.MaxInt
		for i := 0; i+1 < len(groups); i++ {
			if d := groups[i+1][0] - groups[i][1]; d < gap {
				bi, gap = i, d
			}
		}
		groups[bi][1] = groups[bi+1][1]
		groups = append(groups[:bi+1], groups[bi+2:]...)
	}
	panel := make([]int, len(r.G.Nodes))
	rng := make([][2]float64, len(groups))
	for i := range rng {
		rng[i] = [2]float64{math.Inf(1), math.Inf(-1)}
	}
	for i, n := range r.G.Nodes {
		b, best, bd := band(n.Floor()), 0, math.MaxInt
		for k, gr := range groups {
			d := 0
			if b < gr[0] {
				d = gr[0] - b
			} else if b > gr[1] {
				d = b - gr[1]
			}
			if d < bd {
				best, bd = k, d
			}
		}
		panel[i] = best
		rng[best][0], rng[best][1] = min(rng[best][0], n.Floor()), max(rng[best][1], n.Floor())
	}
	return panel, rng
}

// Plan layout, in pixels.
const (
	planPad    = 16.0
	planTitle  = 30.0
	planLegend = 96.0
	planWidth  = 1600.0
)

// plan is a plan being drawn: the canvas, the world area it shows and where each panel sits.
type plan struct {
	r                  *Report
	c                  *paint.Canvas
	x0, y0, x1, y1, s  float64 // world bounds and pixels per unit
	pw, ph             float64 // one panel's size
	cols               int
	slot, panelOf      []int // per panel: its place (highest floors first); per node: its panel
	ranges             [][2]float64
	lo, hi             float64 // floor heights the colour ramp spans
	label, small, head *paint.Face
}

// Plan draws the top-down plan, one panel per floor level (highest first): walkable floor coloured by height
// (higher floors drawn over lower ones), where players run between spawns and pickups (red), dead ends with
// nothing in them (magenta), one-way areas (purple), the longest sightlines (white), choke points (cyan rings),
// spawns (green, numbered as in the report; green lines join spawns that see each other) and pickups (red squares
// power weapons, orange dots weapons, grey dots the rest). +x is right, +y up.
func (r *Report) Plan(path string) error {
	if len(r.G.Nodes) == 0 {
		return fmt.Errorf("plan %s: no walkable area", path) //nolint:err113 // shown as is
	}
	p := r.layout()
	p.floor()
	p.marks()
	p.legend()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, p.c.Image()); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// layout sizes the canvas and places the panels.
func (r *Report) layout() *plan {
	p := &plan{r: r, label: tx.Mono(13), small: tx.Mono(11), head: tx.Mono(15)}
	p.x0, p.y0, p.x1, p.y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	floors := make([]float64, len(r.G.Nodes))
	for i, n := range r.G.Nodes {
		p.x0, p.y0, p.x1, p.y1 = min(p.x0, n.X), min(p.y0, n.Y), max(p.x1, n.X), max(p.y1, n.Y)
		floors[i] = n.Floor()
	}
	p.x0, p.y0, p.x1, p.y1 = p.x0-160, p.y0-160, p.x1+160, p.y1+160
	sort.Float64s(floors)
	p.lo, p.hi = floors[len(floors)/50], floors[len(floors)-1-len(floors)/50]
	if p.hi-p.lo < 1 {
		p.hi = p.lo + 1
	}
	main, _, _ := r.levels()
	p.panelOf, p.ranges = r.panelBands(main)
	np := len(p.ranges)
	p.cols = min(np, 2)
	rows := (np + p.cols - 1) / p.cols
	p.s = planWidth / float64(p.cols) / max(p.x1-p.x0, p.y1-p.y0)
	p.pw, p.ph = (p.x1-p.x0)*p.s+2*planPad, (p.y1-p.y0)*p.s+2*planPad+planTitle
	p.c = paint.NewCanvas(int(p.pw*float64(p.cols)), int(p.ph*float64(rows)+planLegend+planTitle), planBG)
	byHeight := make([]int, np)
	for i := range byHeight {
		byHeight[i] = i
	}
	sort.Slice(byHeight, func(a, b int) bool { return p.ranges[byHeight[a]][0] > p.ranges[byHeight[b]][0] })
	p.slot = make([]int, np)
	for k, i := range byHeight {
		p.slot[i] = k
	}
	p.c.Text(planPad, planPad, r.Map+": plan from the walk grid (+y up), one panel per floor level", planText, tx.Mono(18), "la")
	for i, rg := range p.ranges {
		ox, oy := p.origin(i)
		p.c.Text(ox+planPad, oy+planTitle, fmt.Sprintf("floors %.0f to %.0f", rg[0], rg[1]), planText, p.head, "la")
	}
	return p
}

func (p *plan) origin(panel int) (float64, float64) {
	k := p.slot[panel]
	return float64(k%p.cols) * p.pw, planTitle + float64(k/p.cols)*p.ph
}

// px is where world point (x, y) lands in a panel, clamped to the panel's area.
func (p *plan) px(panel int, x, y float64) (float64, float64) {
	ox, oy := p.origin(panel)
	x, y = max(min(x, p.x1), p.x0), max(min(y, p.y1), p.y0)
	return ox + planPad + (x-p.x0)*p.s, oy + planTitle + planPad + (p.y1-y)*p.s
}

// panelAt is the panel of a point (spawn, pickup, sightline): its node's, or the one whose floors are nearest z.
func (p *plan) panelAt(node int, z float64) int {
	if node >= 0 {
		return p.panelOf[node]
	}
	best, bd := 0, math.Inf(1)
	for i, rg := range p.ranges {
		if d := max(rg[0]-z, z-rg[1], 0); d < bd {
			best, bd = i, d
		}
	}
	return best
}

// floor paints the walk grid, lowest floors first so higher ones cover them.
func (p *plan) floor() {
	r, g := p.r, p.r.G
	emptyPocket := make([]bool, len(g.Nodes))
	for _, pk := range r.Pockets {
		if pk.Items == 0 && pk.Spawns == 0 {
			for _, i := range pk.Nodes {
				emptyPocket[i] = true
			}
		}
	}
	tmax := 0.0
	for _, t := range r.Traffic {
		tmax = max(tmax, t)
	}
	order := make([]int, len(g.Nodes))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return g.Nodes[order[a]].Z < g.Nodes[order[b]].Z })
	half := Cell * p.s / 2
	for _, i := range order {
		n := g.Nodes[i]
		col := heightCol((n.Floor() - p.lo) / (p.hi - p.lo))
		switch {
		case r.Trap[i]:
			col = planTrap
		case emptyPocket[i]:
			col = lerp(col, planPocket, 0.55)
		}
		if tmax > 0 && r.Traffic[i] > 0 {
			col = lerp(col, planTraffic, 0.8*math.Sqrt(r.Traffic[i]/tmax))
		}
		if r.Needs[i] > MoveWalk {
			col = lerp(col, planMove, 0.35)
		}
		cx, cy := p.px(p.panelOf[i], n.X, n.Y)
		p.c.Rect(cx-half, cy-half, cx+half, cy+half, col)
	}
}

// marks draws sightlines, choke points, spawns that see each other, pickups and spawns.
func (p *plan) marks() {
	r, c := p.r, p.c
	for _, l := range r.Lines {
		i := p.panelAt(-1, l.A[2]-feet-eye)
		ax, ay := p.px(i, l.A[0], l.A[1])
		bx, by := p.px(i, l.B[0], l.B[1])
		c.Line([]float64{ax, ay, bx, by}, planLine, 2)
	}
	p.movers()
	for _, k := range r.Chokes {
		cx, cy := p.px(p.panelAt(-1, k.Floor), k.At[0], k.At[1])
		c.EllipseOutline(cx-14, cy-14, cx+14, cy+14, planChoke, 3)
	}
	for _, l := range r.SpawnLOS {
		a, b := r.Spawns[l[0]], r.Spawns[l[1]]
		pa, pb := p.panelAt(a.Node, a.Pos[2]-feet), p.panelAt(b.Node, b.Pos[2]-feet)
		if pa != pb {
			continue // seen across floors: listed in the report, not drawn
		}
		ax, ay := p.px(pa, a.Pos[0], a.Pos[1])
		bx, by := p.px(pa, b.Pos[0], b.Pos[1])
		c.Line([]float64{ax, ay, bx, by}, planSpawn, 1)
	}
	for _, it := range r.Pickups {
		cx, cy := p.px(p.panelAt(it.Node, it.Pos[2]), it.Pos[0], it.Pos[1])
		switch TierOf(it.Class) {
		case TierPower:
			c.RectFillOutline(cx-7, cy-7, cx+7, cy+7, planPower, planLine, 2)
			c.Text(cx+10, cy, strings.TrimPrefix(strings.TrimPrefix(it.Class, "weapon_"), "item_"), planText, p.label, "lm")
		case TierWeapon, TierStart:
			c.Ellipse(cx-5, cy-5, cx+5, cy+5, planWeapon)
		case TierItem:
			c.Ellipse(cx-3, cy-3, cx+3, cy+3, planItem)
		}
	}
	for i, sp := range r.Spawns {
		cx, cy := p.px(p.panelAt(sp.Node, sp.Pos[2]-feet), sp.Pos[0], sp.Pos[1])
		c.Ellipse(cx-9, cy-9, cx+9, cy+9, planInk)
		c.Ellipse(cx-7, cy-7, cx+7, cy+7, planSpawn)
		c.Text(cx, cy, strconv.Itoa(i), planInk, p.small, "mm")
	}
}

// legend explains the colours and marks along the bottom.
func (p *plan) legend() {
	c, label := p.c, p.label
	ly := float64(c.H) - planLegend + 18
	t := fmt.Sprintf("floor height %.0f ", p.lo)
	c.Text(planPad, ly, t, planText, label, "lm")
	rx := planPad + label.Length(t)
	for k := range 120 {
		c.Rect(rx+float64(k), ly-7, rx+float64(k)+1, ly+7, heightCol(float64(k)/119))
	}
	c.Text(rx+126, ly, fmt.Sprintf("%.0f", p.hi), planText, label, "lm")
	kx := rx + 190
	for _, k := range []struct {
		col  paint.Col
		text string
	}{
		{planTraffic, "where players run"},
		{lerp(planLow, planPocket, 0.55), "empty dead end"},
		{planTrap, "no way back"},
		{planChoke, "choke point"},
		{planLine, "longest sightlines"},
		{lerp(planMid, planMove, 0.35), "needs more than walking"},
	} {
		c.Rect(kx, ly-7, kx+14, ly+7, k.col)
		c.Text(kx+20, ly, k.text, planText, label, "lm")
		kx += 30 + label.Length(k.text)
	}
	ly += 30
	kx = planPad
	for _, k := range []struct {
		draw func(x float64)
		text string
	}{
		{func(x float64) { c.Ellipse(x, ly-7, x+14, ly+7, planSpawn) }, "spawn (numbered as in the report; green line: sees another spawn)"},
		{func(x float64) { c.RectFillOutline(x, ly-7, x+14, ly+7, planPower, planLine, 2) }, "power weapon"},
		{func(x float64) { c.Ellipse(x+2, ly-5, x+12, ly+5, planWeapon) }, "weapon"},
		{func(x float64) { c.Ellipse(x+4, ly-3, x+10, ly+3, planItem) }, "ammo / health / armour"},
		{func(x float64) { c.RectOutline(x, ly-7, x+14, ly+7, planMove, 2) }, "L ladder, T teleport (and its numbered exit)"},
		{func(x float64) { c.RectOutline(x, ly-7, x+14, ly+7, planPush, 2) }, "push trigger, dots where it lands"},
	} {
		k.draw(kx)
		c.Text(kx+20, ly, k.text, planText, label, "lm")
		kx += 30 + label.Length(k.text)
	}
}

// movers marks the ladders, push triggers (with where they land players) and teleports (numbered at both ends).
func (p *plan) movers() {
	r, c := p.r, p.c
	sp := r.Specials
	if sp == nil {
		return
	}
	box := func(b Box, col paint.Col, text string) {
		i := p.panelAt(-1, b.Min[2])
		ax, ay := p.px(i, b.Min[0], b.Max[1])
		bx, by := p.px(i, b.Max[0], b.Min[1])
		ax, ay, bx, by = min(ax, bx-6), min(ay, by-6), max(bx, ax+6), max(by, ay+6)
		c.RectOutline(ax, ay, bx, by, col, 2)
		if text != "" {
			c.Text(bx+4, (ay+by)/2, text, col, p.label, "lm")
		}
	}
	for _, l := range sp.Ladders {
		box(l, planMove, "L")
	}
	for _, ps := range sp.Pushes {
		box(ps.Box, planPush, "")
	}
	landed := map[[2]int]bool{}
	for i, es := range r.G.Out {
		from := r.G.Nodes[i]
		onPad := false
		for _, ps := range sp.Pushes {
			onPad = onPad || ps.touches([3]float64{from.X, from.Y, from.Z})
		}
		for _, e := range es {
			if e.Kind != MovePush || !onPad { // rides that start standing on the trigger, not jumps up into it
				continue
			}
			n := r.G.Nodes[e.To]
			k := [2]int{int(math.Floor(n.X / 256)), int(math.Floor(n.Y / 256))}
			if landed[k] {
				continue
			}
			landed[k] = true
			cx, cy := p.px(p.panelOf[e.To], n.X, n.Y)
			c.Ellipse(cx-4, cy-4, cx+4, cy+4, planPush)
		}
	}
	for k, tp := range sp.Teleports {
		box(tp.Box, planMove, "T"+strconv.Itoa(k+1))
		i := p.panelAt(-1, tp.Dest[2])
		cx, cy := p.px(i, tp.Dest[0], tp.Dest[1])
		c.EllipseOutline(cx-6, cy-6, cx+6, cy+6, planMove, 2)
		c.Text(cx+9, cy, strconv.Itoa(k+1), planMove, p.label, "lm")
	}
}
