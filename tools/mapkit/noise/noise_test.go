package noise

import (
	"math"
	"testing"
)

func TestTilerWraps(t *testing.T) {
	tl := NewTiler(5, 4, 3, 3)
	for _, v := range []float64{0, 0.3, 0.77} {
		if a, b := tl.At(0, v), tl.At(1, v); math.Abs(a-b) > 1e-9 {
			t.Errorf("not seamless across u at v=%v: %v vs %v", v, a, b)
		}
		if a, b := tl.At(v, 0), tl.At(v, 1); math.Abs(a-b) > 1e-9 {
			t.Errorf("not seamless across v at u=%v: %v vs %v", v, a, b)
		}
	}
}

func TestFractalRange(t *testing.T) {
	lo, hi := 1.0, -1.0
	for i := range 2000 {
		v := Fractal(9, float64(i)*0.37, float64(i)*0.11, 4)
		lo, hi = min(lo, v), max(hi, v)
	}
	if lo < -1.01 || hi > 1.01 || hi-lo < 0.5 {
		t.Errorf("Fractal range %v..%v, want spread inside -1..1", lo, hi)
	}
}
