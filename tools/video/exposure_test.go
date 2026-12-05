package video

import "testing"

func mean(img []byte) float64 {
	s := 0.0
	for _, v := range img {
		s += float64(v)
	}
	return s / float64(len(img))
}

func TestAutoExpose(t *testing.T) {
	dark := make([]byte, 3*1000)
	for i := range dark {
		dark[i] = 40
	}
	AutoExpose(dark)
	if m := mean(dark); m < 85 || m > 100 {
		t.Errorf("dark frame mean %v, want about %v", m, ExposureTarget)
	}
	bright := make([]byte, 3*1000)
	for i := range bright {
		bright[i] = 150
	}
	AutoExpose(bright)
	if bright[0] != 150 {
		t.Errorf("bright frame changed to %d", bright[0])
	}
	black := make([]byte, 3*1000)
	AutoExpose(black)
	if black[0] != 0 {
		t.Errorf("pure black must stay black, got %d", black[0])
	}
}
