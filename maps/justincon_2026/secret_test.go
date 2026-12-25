package main

import (
	"maps"
	"strings"
	"testing"

	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
)

func TestSecretLevelPickups(t *testing.T) {
	g := &gen{Maker: &mapkit.Maker{Scale: scale, Sizes: map[string][2]int{texSecret: {128, 32}}}}
	g.secretLevel()
	got := make(map[string]int)
	for _, entity := range bspfile.ParseEntities(strings.Join(g.ents, "")) {
		class := entity.Get("classname")
		if strings.HasPrefix(class, "weapon_") || strings.HasPrefix(class, "ammo_") || strings.HasPrefix(class, "item_") {
			got[class]++
		}
	}
	want := map[string]int{weaponRPG: 1, "item_battery": 1}
	if !maps.Equal(got, want) {
		t.Errorf("secret level pickups = %v, want %v", got, want)
	}
}
