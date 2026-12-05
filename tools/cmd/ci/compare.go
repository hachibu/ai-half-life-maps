package main

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"halflifemaps/tools/video"
)

var errNoViews = errors.New("no views to compare")

func cmdVideoCheck(files []string) error {
	var errs []error
	for _, f := range files {
		if err := video.CheckFile(f); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return png.Decode(f)
}

// meanDiff is the mean absolute difference of two images' colour values (0..255), or 255 when their sizes differ.
func meanDiff(a, b image.Image) float64 {
	if a.Bounds() != b.Bounds() {
		return 255
	}
	r := a.Bounds()
	var sum float64
	for y := r.Min.Y; y < r.Max.Y; y += 2 {
		for x := r.Min.X; x < r.Max.X; x += 2 {
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := b.At(x, y).RGBA()
			sum += math.Abs(float64(ar)-float64(br)) + math.Abs(float64(ag)-float64(bg)) + math.Abs(float64(ab)-float64(bb))
		}
	}
	return sum / 3 / 257 / float64((r.Dx()/2+1)*(r.Dy()/2+1))
}

// cmdCompare writes OUT: one row per view, the before image on the left and the after image on the right, in the
// order printed. With no views named, it takes the (up to 6) views that changed most. Before images come from
// `make baseline` (run it before editing).
func cmdCompare(beforeDir, afterDir, out string, views []string) error {
	if len(views) == 0 {
		type ch struct {
			name string
			d    float64
		}
		var changed []ch
		files, _ := filepath.Glob(filepath.Join(afterDir, "*.png"))
		for _, f := range files {
			n := strings.TrimSuffix(filepath.Base(f), ".png")
			a, err1 := loadPNG(filepath.Join(beforeDir, n+".png"))
			b, err2 := loadPNG(f)
			if err1 != nil || err2 != nil {
				changed = append(changed, ch{n, 256}) // a new view
				continue
			}
			if d := meanDiff(a, b); d > 0.5 {
				changed = append(changed, ch{n, d})
			}
		}
		sort.Slice(changed, func(i, j int) bool { return changed[i].d > changed[j].d })
		for _, c := range changed[:min(len(changed), 6)] {
			views = append(views, c.name)
		}
	}
	if len(views) == 0 {
		return errNoViews
	}
	const w = 560
	var rows [][2]image.Image
	for _, v := range views {
		a, err := loadPNG(filepath.Join(beforeDir, v+".png"))
		if err != nil {
			a = image.NewRGBA(image.Rect(0, 0, 640, 360)) // a new view: nothing before
		}
		b, err := loadPNG(filepath.Join(afterDir, v+".png"))
		if err != nil {
			return fmt.Errorf("no view %q in %s: %w", v, afterDir, err)
		}
		rows = append(rows, [2]image.Image{a, b})
	}
	h := w * 9 / 16
	sheet := image.NewRGBA(image.Rect(0, 0, 2*w, h*len(rows)))
	for i, r := range rows {
		for k, im := range r {
			scaled := image.NewRGBA(image.Rect(0, 0, w, h))
			sb := im.Bounds()
			for y := range h {
				for x := range w {
					scaled.Set(x, y, im.At(sb.Min.X+x*sb.Dx()/w, sb.Min.Y+y*sb.Dy()/h))
				}
			}
			draw.Draw(sheet, image.Rect(k*w, i*h, (k+1)*w, (i+1)*h), scaled, image.Point{}, draw.Src)
		}
		fmt.Printf("row %d: %s\n", i+1, views[i])
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, sheet); err != nil {
		_ = f.Close()
		return err
	}
	fmt.Printf("%s: before on the left, after on the right\n", out)
	return f.Close()
}
