package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// TestPackageLeavesOutSources checks the release zip carries the playable valve/ folder and the README, but not the
// generated .map and .wad.
func TestPackageLeavesOutSources(t *testing.T) {
	root := t.TempDir()
	bd := filepath.Join(root, "build", "demo")
	for path, body := range map[string]string{
		filepath.Join(bd, "demo.bsp"):                    "bsp",
		filepath.Join(bd, "demo.map"):                    "map",
		filepath.Join(bd, "demo.wad"):                    "wad",
		filepath.Join(root, "maps", "demo", "README.md"): "readme",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := cmdPackage(root, "demo"); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(filepath.Join(bd, "demo.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close() //nolint:errcheck // read-only
	got := map[string]bool{}
	for _, f := range r.File {
		got[f.Name] = true
	}
	for _, want := range []string{"valve/maps/demo.bsp", "README.md"} {
		if !got[want] {
			t.Errorf("zip is missing %s; has %v", want, got)
		}
	}
	for _, unwanted := range []string{"source/demo.map", "source/demo.wad"} {
		if got[unwanted] {
			t.Errorf("zip has %s; sources stay out of the release", unwanted)
		}
	}
}
