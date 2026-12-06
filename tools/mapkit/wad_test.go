package mapkit

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"halflifemaps/tools/mapkit/paint"
)

func TestWriteWADRejectsDuplicates(t *testing.T) {
	draw := func() *paint.Canvas { return paint.NewCanvas(16, 16, paint.Col{10, 20, 30}) }
	_, err := WriteWAD(filepath.Join(t.TempDir(), "a.wad"), []Texture{{"BRICK", draw}, {"WOOD", draw}, {"BRICK", draw}}, 0)
	if !errors.Is(err, errDupTexture) || !strings.Contains(err.Error(), `"BRICK"`) {
		t.Fatalf("want a duplicate-texture error naming BRICK, got %v", err)
	}
}
