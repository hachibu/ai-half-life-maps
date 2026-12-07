package video

import (
	"strings"
	"testing"
)

func TestCheckReel(t *testing.T) {
	ok := []Clip{{0, 10, 2}, {20, 45, 1}}
	if err := CheckReel(ok); err != nil {
		t.Fatal(err)
	}
	if l := Length(ok); l != 30 {
		t.Fatalf("length %v, want 30", l)
	}
	if err := CheckReel([]Clip{{0, 40, 1}}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]Clip{nil, {{5, 5, 1}}, {{0, 10, 3}}, {{0, 41, 1}}, {{0, 10, 1}}, {{0, 25.5, 1}}} {
		if CheckReel(bad) == nil {
			t.Errorf("CheckReel(%v) passed", bad)
		}
	}
}

func TestReelFilter(t *testing.T) {
	f := reelFilter([]Clip{{0, 10, 2}, {20, 30, 1}})
	for _, want := range []string{"trim=0:10", "atempo=2", "fade=t=in:st=0:d=0.3:color=white[v1]", "concat=n=2:v=1:a=1", "[v]", "[a]"} {
		if !strings.Contains(f, want) {
			t.Errorf("filter lacks %q: %s", want, f)
		}
	}
}
