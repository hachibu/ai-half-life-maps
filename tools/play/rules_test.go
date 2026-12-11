package play

import (
	"strings"
	"testing"
)

func TestHardRules(t *testing.T) {
	// Two spawns facing each other through the doorway, and a battery 200 up where nobody can get.
	spawns := []Thing{{spawnClass, [3]float64{100, 256, 37}}, {spawnClass, [3]float64{900, 256, 37}}}
	pickups := []Thing{{"item_battery", [3]float64{100, 100, 200}}, {"ammo_9mmclip", [3]float64{512, 120, 8}}}
	r := Analyze("rules", twoRooms{}, spawns, pickups, nil, 100000)
	broken, _ := r.HardRules(Rules{})
	text := strings.Join(broken, "\n")
	if len(broken) != 2 || !strings.Contains(text, "item_battery") || !strings.Contains(text, "1 spawn pairs see each other") {
		t.Errorf("want the battery and the spawn pair broken (ammo excused), got:\n%s", text)
	}
	broken, notes := r.HardRules(Rules{SpawnPairsInSight: 3})
	if len(broken) != 1 || len(notes) != 1 || !strings.Contains(notes[0], "from 3 to 1") {
		t.Errorf("with an allowance of 3: want only the battery broken and a note to lower it, got %q %q", broken, notes)
	}
	r.Specials = &Specials{Movers: []Box{{[3]float64{64, 64, 0}, [3]float64{160, 160, 192}}}}
	if broken, _ = r.HardRules(Rules{SpawnPairsInSight: 1}); len(broken) != 0 {
		t.Errorf("a battery on a lift is excused, got %q", broken)
	}
}
