package render

import (
	"testing"

	"lensflare/internal/vec"
)

// A strong light must not push ordinary wall pixels to full white: ACES
// keeps mid-tone albedos well below clipping even when flare HDR is added.
func TestToneMappingKeepsWallsBelowWhite(t *testing.T) {
	f := NewFrame(4, 4)
	for i := range f.Color {
		// Typical lit wall in linear HDR, including a modest flare addition.
		f.Color[i] = vec.New(0.45, 0.44, 0.42)
	}
	img := EncodeImage(f)

	for i := 0; i < len(img.Pix); i += 4 {
		for _, ch := range []uint8{img.Pix[i], img.Pix[i+1], img.Pix[i+2]} {
			if ch >= 250 {
				t.Fatalf("wall channel clipped to %d, expected a mid-tone", ch)
			}
		}
	}
}

// The bright lamp still maps brighter than the wall, so tone mapping preserves
// contrast rather than flattening the whole frame.
func TestToneMappingPreservesContrast(t *testing.T) {
	wall := vec.New(0.4, 0.4, 0.4)
	lamp := vec.New(12, 11, 9.5)

	wImg := acesFilm(wall.Luminance())
	lImg := acesFilm(lamp.Luminance())
	if lImg <= wImg {
		t.Fatalf("lamp tone %v should exceed wall tone %v", lImg, wImg)
	}
	if lImg > 1 || wImg <= 0 {
		t.Fatal("tone mapping output out of normalized range")
	}
}
