package tonemap

import (
	"image/color"
	"math"
	"testing"

	"pfmtool/pfm"
)

func TestNaNUsesDedicatedColor(t *testing.T) {
	im := pfm.NewRGB(1, 1)
	nan := float32(math.NaN())
	im.Pix[0], im.Pix[1], im.Pix[2] = nan, nan, nan
	opts := DefaultOptions()
	out := Render(im, opts)
	if out.RGBAAt(0, 0) != opts.NaNColor {
		t.Fatalf("NaN pixel = %v, want %v", out.RGBAAt(0, 0), opts.NaNColor)
	}
}

func TestHighlightsRemainFiniteAndDistinguishable(t *testing.T) {
	im := pfm.NewRGB(2, 1)
	// Pixel 0 is normal; pixel 1 holds a physically bright highlight.
	im.Pix[3], im.Pix[4], im.Pix[5] = 8, 8, 8
	opts := DefaultOptions()
	out := Render(im, opts)
	normal := out.RGBAAt(0, 0)
	hot := out.RGBAAt(1, 0)
	if hot == (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatal("highlight should be tinted, not plain clipped white")
	}
	if hot == normal {
		t.Fatal("highlight must be visually distinguishable from a normal pixel")
	}
	if im.Pix[3] != 8 {
		t.Fatalf("tone mapping mutated HDR buffer: %v", im.Pix[3])
	}
}

func TestGrayscaleRendering(t *testing.T) {
	im := pfm.NewGray(1, 1)
	im.Pix[0] = 0
	out := Render(im, DefaultOptions())
	if out.RGBAAt(0, 0) != (color.RGBA{A: 255}) {
		t.Fatalf("black pixel wrong: %v", out.RGBAAt(0, 0))
	}
}
