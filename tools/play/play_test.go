package play

import (
	"bytes"
	"strings"
	"testing"
)

const spawnClass = "info_player_deathmatch"

// twoRooms is a 1024 x 512 room, 256 tall, split by a wall at x 496..528 with a 64-unit doorway at y 224..288,
// and a raised platform (one 16-unit step up) in the east room.
type twoRooms struct{}

func (twoRooms) floor(x, y float64) float64 {
	if x >= 800 && y >= 0 && y <= 160 {
		return 16
	}
	return 0
}

func (r twoRooms) Opaque(p [3]float64) bool {
	x, y, z := p[0], p[1], p[2]
	if x < 0 || x > 1024 || y < 0 || y > 512 || z > 256 || z < r.floor(x, y) {
		return true
	}
	return x > 496 && x < 528 && (y < 224 || y > 288)
}

func (r twoRooms) PlayerFree(p [3]float64) bool {
	x, y, z := p[0], p[1], p[2]
	for _, c := range [][2]float64{{x - 16, y - 16}, {x + 16, y - 16}, {x - 16, y + 16}, {x + 16, y + 16}, {x, y}} {
		if c[0] < 0 || c[0] > 1024 || c[1] < 0 || c[1] > 512 || z-36 < r.floor(c[0], c[1]) {
			return false
		}
	}
	if z+36 > 256 {
		return false
	}
	return x+16 <= 496 || x-16 >= 528 || y-16 >= 224 && y+16 <= 288
}

func (twoRooms) WaterLevel([3]float64) int                { return 0 }
func (twoRooms) WaterSurface(p [3]float64, _ int) float64 { return p[2] }

var _ World = twoRooms{}

func analyze(t *testing.T) *Report {
	t.Helper()
	spawns := []Thing{{spawnClass, [3]float64{100, 100, 37}}, {spawnClass, [3]float64{900, 400, 37}}}
	pickups := []Thing{{"weapon_rpg", [3]float64{960, 64, 24}}, {"weapon_shotgun", [3]float64{200, 400, 8}}}
	return Analyze("tworooms", twoRooms{}, spawns, pickups, nil, 100000)
}

func TestWalkGridReachesBothRoomsThroughTheDoor(t *testing.T) {
	r := analyze(t)
	g := r.G
	if a, b := g.Find(96, 96, 36), g.Find(928, 416, 36); a < 0 || b < 0 {
		t.Fatalf("want both rooms on the grid, got west %d east %d (%d nodes)", a, b, len(g.Nodes))
	}
	if g.Find(960, 64, 52) < 0 {
		t.Errorf("want the 16-unit platform on the grid at floor 16")
	}
	for _, p := range append(r.Spawns, r.Pickups...) {
		if p.Node < 0 {
			t.Errorf("%s at %v is off the grid", p.Class, p.Pos)
		}
	}
	for i, n := range g.Nodes {
		if n.X > 496 && n.X < 528 && (n.Y < 240 || n.Y > 272) {
			t.Errorf("node %d at (%.0f %.0f) is inside the wall", i, n.X, n.Y)
		}
	}
}

func TestDoorIsTheOnlyChokePoint(t *testing.T) {
	r := analyze(t)
	if len(r.Chokes) != 1 {
		t.Fatalf("want one choke point (the door), got %d: %+v", len(r.Chokes), r.Chokes)
	}
	if c := r.Chokes[0]; c.At[0] < 384 || c.At[0] > 640 {
		t.Errorf("choke point at %v, want it by the door at x 512", c.At)
	}
}

func TestSightIsBlockedByTheWall(t *testing.T) {
	w := twoRooms{}
	if Sees(w, [3]float64{100, 100, 64}, [3]float64{900, 100, 64}) {
		t.Error("sees through the wall")
	}
	if !Sees(w, [3]float64{100, 256, 64}, [3]float64{900, 256, 64}) {
		t.Error("doesn't see through the doorway")
	}
	if l := Ray(w, [3]float64{16, 256, 64}, 1, 0, 8192); l < 992 || l > 1024 {
		t.Errorf("ray through the doorway ran %.0f units, want about 1008", l)
	}
}

func TestReportMentionsTheSpawnAndGrab(t *testing.T) {
	r := analyze(t)
	var out bytes.Buffer
	if err := r.Print(&out, twoRooms{}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, want := range []string{"choke point at", "spawns: 2  pickups: 2 (1 power", "time from a spawn to its nearest weapon"} {
		if !strings.Contains(s, want) {
			t.Errorf("report lacks %q:\n%s", want, s)
		}
	}
	busy := 0
	for _, v := range r.Traffic {
		if v > 0 {
			busy++
		}
	}
	if busy == 0 {
		t.Error("no traffic anywhere")
	}
}

func TestTiers(t *testing.T) {
	for class, want := range map[string]Tier{
		"weapon_rpg": TierPower, "item_longjump": TierPower, "weapon_shotgun": TierWeapon,
		"weapon_crowbar": TierStart, "ammo_buckshot": TierItem, "item_battery": TierItem,
	} {
		if got := TierOf(class); got != want {
			t.Errorf("TierOf(%s) = %d, want %d", class, got, want)
		}
	}
}

// twoDoors is twoRooms with a second doorway at y 440..504, about 220 units from the first.
type twoDoors struct{ twoRooms }

func inDoor(y0, y1 float64) bool {
	return y0 >= 224 && y1 <= 288 || y0 >= 440 && y1 <= 504
}

func (r twoDoors) Opaque(p [3]float64) bool {
	x, y := p[0], p[1]
	if x > 496 && x < 528 && y > 0 && y < 512 && p[2] > 0 && p[2] < 256 {
		return !inDoor(y, y)
	}
	return r.twoRooms.Opaque(p)
}

func (r twoDoors) PlayerFree(p [3]float64) bool {
	x, y := p[0], p[1]
	if x+16 > 496 && x-16 < 528 {
		q := p
		q[0] = 100 // the same height checks, away from the wall
		return r.twoRooms.PlayerFree(q) && inDoor(y-16, y+16)
	}
	return r.twoRooms.PlayerFree(p)
}

func TestTwoDoorsAreNotAChokePoint(t *testing.T) {
	spawns := []Thing{{spawnClass, [3]float64{100, 100, 37}}, {spawnClass, [3]float64{900, 400, 37}}}
	r := Analyze("twodoors", twoDoors{}, spawns, nil, nil, 100000)
	if len(r.Chokes) != 0 {
		t.Errorf("two doors 216 units apart make %d choke points, want none: %+v", len(r.Chokes), r.Chokes)
	}
}
