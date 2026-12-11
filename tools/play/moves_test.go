package play

import "testing"

// blocks is a flat 1024 x 1024 floor, 512 tall, with solid boxes standing on it.
type blocks []Box

var (
	ledge = Box{[3]float64{700, 700, 0}, [3]float64{900, 900, 40}}  // a crouch-jump up
	tower = Box{[3]float64{100, 700, 0}, [3]float64{300, 900, 200}} // a ladder up its south face
	perch = Box{[3]float64{700, 100, 0}, [3]float64{900, 300, 400}} // only a teleport reaches its top
	arena = blocks{ledge, tower, perch}
	moves = &Specials{
		Ladders:   []Box{{[3]float64{180, 690, 0}, [3]float64{220, 700, 200}}},
		Teleports: []Teleport{{Box{[3]float64{480, 480, 0}, [3]float64{544, 544, 72}}, [3]float64{800, 200, 400}}},
	}
)

func (bs blocks) overlaps(lo, hi [3]float64) bool {
	for _, b := range bs {
		if lo[0] < b.Max[0] && hi[0] > b.Min[0] && lo[1] < b.Max[1] && hi[1] > b.Min[1] && lo[2] < b.Max[2] && hi[2] > b.Min[2] {
			return true
		}
	}
	return false
}

func (bs blocks) PlayerFree(p [3]float64) bool {
	lo := [3]float64{p[0] - 16, p[1] - 16, p[2] - feet}
	hi := [3]float64{p[0] + 16, p[1] + 16, p[2] + feet}
	if lo[0] < 0 || lo[1] < 0 || lo[2] < 0 || hi[0] > 1024 || hi[1] > 1024 || hi[2] > 512 {
		return false
	}
	return !bs.overlaps(lo, hi)
}

func (bs blocks) Opaque(p [3]float64) bool {
	if p[0] < 0 || p[1] < 0 || p[2] < 0 || p[0] > 1024 || p[1] > 1024 || p[2] > 512 {
		return true
	}
	return bs.overlaps(p, p)
}

func (blocks) WaterLevel([3]float64) int                { return 0 }
func (blocks) WaterSurface(p [3]float64, _ int) float64 { return p[2] }

func arenaReport(t *testing.T, sp *Specials) *Report {
	t.Helper()
	return Analyze("arena", arena, []Thing{{spawnClass, [3]float64{512, 300, 37}}}, nil, sp, 100000)
}

// needsAt is the move it takes to stand at (x, y) on the given floor, or -1 when the grid never gets there.
func needsAt(r *Report, x, y, floor float64) Move {
	i := r.G.Find(x, y, floor+feet)
	if i < 0 {
		return -1
	}
	return r.Needs[i]
}

func TestJumpReachesTheLedge(t *testing.T) {
	r := arenaReport(t, nil)
	if got := needsAt(r, 800, 800, 40); got != MoveJump {
		t.Errorf("ledge top (40 up) needs %d, want a jump (%d)", got, MoveJump)
	}
	if got := needsAt(r, 200, 800, 200); got != -1 {
		t.Errorf("tower top (200 up) reached without a ladder: needs %d", got)
	}
}

func TestLadderAndTeleport(t *testing.T) {
	r := arenaReport(t, moves)
	if got := needsAt(r, 200, 800, 200); got != MoveLadder {
		t.Errorf("tower top needs %d, want the ladder (%d)", got, MoveLadder)
	}
	if got := needsAt(r, 800, 200, 400); got != MoveTeleport {
		t.Errorf("perch top needs %d, want the teleport (%d)", got, MoveTeleport)
	}
	if got := needsAt(r, 512, 300, 0); got != MoveWalk {
		t.Errorf("the floor needs %d, want walking", got)
	}
}

func TestLaunchPadThrowsPlayersUp(t *testing.T) {
	// A pad that pushes up hard enough to clear the tower; holding a run towards it lands on top.
	sp := &Specials{Pushes: []Push{{Box{[3]float64{176, 400, 0}, [3]float64{224, 448, 64}}, [3]float64{0, 0, 600}}}}
	r := arenaReport(t, sp)
	if got := needsAt(r, 200, 800, 200); got != MovePush {
		t.Errorf("tower top needs %d, want the push trigger (%d)", got, MovePush)
	}
}
