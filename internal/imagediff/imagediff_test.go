package imagediff

import (
	"image"
	"testing"
)

func solid(w, h int, col [3]uint8) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] =
				col[0], col[1], col[2], 255
		}
	}
	return img
}

func TestDownsampleAreaHalvesAndAverages(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	cols := [][3]uint8{{0, 0, 0}, {10, 20, 30}, {40, 50, 60}, {70, 80, 90}}
	for x := 0; x < 4; x++ {
		for y := 0; y < 2; y++ {
			i := src.PixOffset(x, y)
			src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] =
				cols[x][0], cols[x][1], cols[x][2], 255
		}
	}
	dst := DownsampleArea(src)
	if got := dst.Bounds().Dx(); got != 2 || dst.Bounds().Dy() != 1 {
		t.Fatalf("size = %dx%d, want 2x1", got, dst.Bounds().Dy())
	}
	r, g, b := pixel(dst, 0, 0)
	if r != 5 || g != 10 || b != 15 {
		t.Fatalf("first block avg = (%d,%d,%d), want (5,10,15)", r, g, b)
	}
	r, g, b = pixel(dst, 1, 0)
	if r != 55 || g != 65 || b != 75 {
		t.Fatalf("second block avg = (%d,%d,%d), want (55,65,75)", r, g, b)
	}
}

func TestPyramidDepth(t *testing.T) {
	base := solid(128, 64, [3]uint8{100, 100, 100})
	levels := BuildPyramid(base, 0, 16)
	if len(levels) != 3 {
		t.Fatalf("levels = %d, want 3 (128->64->32, then 16 edge stop)", len(levels))
	}
	if levels[2].Bounds().Dx() != 32 || levels[2].Bounds().Dy() != 16 {
		t.Fatalf("coarsest = %v, want 32x16", levels[2].Bounds())
	}
	r, g, b := pixel(levels[1], 0, 0)
	if r != 100 || g != 100 || b != 100 {
		t.Fatalf("solid color lost in pyramid: (%d,%d,%d)", r, g, b)
	}
}

func TestIdenticalImagesPassEveryCategory(t *testing.T) {
	scene := DefaultDemoScene()
	ref := scene.ReferencePath()
	g := NewGolden("same", ref, 0, 16)
	rep, err := Compare(g, ref, DefaultConfig(), t.TempDir(), "g", "c")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OverallPass || rep.SizeMismatch {
		t.Fatalf("identical comparison should pass: %+v", rep.Category)
	}
	if got := rep.Levels[0].BadPixels; got != 0 {
		t.Fatalf("bad pixels = %d, want 0", got)
	}
	for c := CatGeometry; c <= CatColor; c++ {
		if !rep.Category[c].Pass || rep.Category[c].Pixels != 0 {
			t.Fatalf("category %s not clean: %+v", c, rep.Category[c])
		}
	}
}
