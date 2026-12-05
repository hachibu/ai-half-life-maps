package main

import (
	"os"
	"path/filepath"
	"testing"

	"halflifemaps/tools/bspfile"
)

func ent(kv ...string) bspfile.Entity {
	e := bspfile.Entity{Val: map[string]string{}}
	for i := 0; i+1 < len(kv); i += 2 {
		e.Keys = append(e.Keys, kv[i])
		e.Val[kv[i]] = kv[i+1]
	}
	return e
}

func TestAssets(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "valve", "models", "x"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "valve", "models", "x", "here.mdl"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	bsp := filepath.Join(dir, "x.bsp")
	for name, tc := range map[string]struct {
		e   bspfile.Entity
		bad bool
	}{
		"fine light":      {ent("classname", "light", "_light", "255 200 130 300"), false},
		"float light":     {ent("classname", "light", "_light", "255.5 200 130"), false},
		"format leak":     {ent("classname", "light", "_light", "%!d(float64=255) 0 0 70"), true},
		"two numbers":     {ent("classname", "light", "_light", "255 200"), true},
		"model exists":    {ent("classname", "env_sprite", "model", "models/x/here.mdl"), false},
		"model missing":   {ent("classname", "env_sprite", "model", "models/x/gone.mdl"), true},
		"stock model":     {ent("classname", "env_sprite", "model", "models/hgibs.mdl"), false},
		"leak in message": {ent("classname", "trigger_hurt", "message", "%!s(MISSING)"), true},
	} {
		if got := assets(&bspfile.BSP{Entities: []bspfile.Entity{tc.e}}, bsp, nil); got != tc.bad {
			t.Errorf("%s: assets reported bad=%v, want %v", name, got, tc.bad)
		}
	}
}
