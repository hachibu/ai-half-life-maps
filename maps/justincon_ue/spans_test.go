package main

import (
	"slices"
	"testing"
)

// TestSpans checks a wall strip is cut at its doorways and nowhere else.
func TestSpans(t *testing.T) {
	for _, c := range []struct {
		gaps [][2]float64
		want [][2]float64
	}{
		{nil, [][2]float64{{-376, 376}}},
		{[][2]float64{{-48, 48}}, [][2]float64{{-376, -48}, {48, 376}}},
		{[][2]float64{{-376, -300}}, [][2]float64{{-300, 376}}},
		{[][2]float64{{300, 376}}, [][2]float64{{-376, 300}}},
	} {
		if got := spans(-376, 376, c.gaps); !slices.Equal(got, c.want) {
			t.Errorf("spans(-376, 376, %v) = %v, want %v", c.gaps, got, c.want)
		}
	}
}
