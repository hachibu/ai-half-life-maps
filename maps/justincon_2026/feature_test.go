package main

import "testing"

func TestFeaturesAreRegisteredWell(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range features {
		if f.name == "" || seen[f.name] {
			t.Errorf("feature %q: the name must be set and unique", f.name)
		}
		seen[f.name] = true
		if f.build != nil && len(f.views) == 0 {
			t.Errorf("feature %q builds something visible but has no view (CI's visual gate needs a shot of it)", f.name)
		}
	}
	names := map[string]bool{}
	for _, v := range views() {
		if names[v.Name] {
			t.Errorf("two views are named %q", v.Name)
		}
		names[v.Name] = true
	}
}
