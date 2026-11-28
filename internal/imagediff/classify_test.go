package imagediff

import (
	"image"
	"testing"
)

// interiorPatch builds a flat image with one centered patch, so patch pixels
// are far from any edge and local variance is zero (color-only territory).
func interiorPatch(w, h, inset int, bg, patch [3]uint8) *image.NRGBA {
	img := solid(w, h, bg)
	for y := inset; y < h-inset; y++ {
		for x := inset; x < w-inset; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = patch[0], patch[1], patch[2]
		}
	}
	return img
}

func centerCategory(t *testing.T, golden, current *image.NRGBA) Category {
	t.Helper()
	buf := classify(golden, current, DefaultThresholds())
	w, h := golden.Bounds().Dx(), golden.Bounds().Dy()
	idx := (h/2)*w + w/2
	if !buf.bad[idx] {
		t.Fatalf("center pixel not marked bad: dist=%.1f", buf.dist[idx])
	}
	return buf.cat[idx]
}

func TestColorAttribution(t *testing.T) {
	golden := interiorPatch(64, 64, 12, [3]uint8{200, 200, 200}, [3]uint8{90, 130, 200})
	current := interiorPatch(64, 64, 12, [3]uint8{200, 200, 200}, [3]uint8{62, 144, 222})
	if got := centerCategory(t, golden, current); got != CatColor {
		t.Fatalf("interior tone shift = %s, want color", got)
	}
}

func TestGeometryAttribution(t *testing.T) {
	// Same flat colors, but the patch edge moves by several pixels: the
	// displaced silhouette must be attributed to geometry.
	golden := interiorPatch(64, 64, 10, [3]uint8{30, 30, 30}, [3]uint8{220, 120, 60})
	current := interiorPatch(64, 64, 16, [3]uint8{30, 30, 30}, [3]uint8{220, 120, 60})
	buf := classify(golden, current, DefaultThresholds())
	geo := 0
	for i := range buf.cat {
		if buf.cat[i] == CatGeometry {
			geo++
		}
	}
	if geo == 0 {
		t.Fatalf("moving an edge produced no geometry pixels")
	}
}

func TestTextureAttribution(t *testing.T) {
	// Two high-frequency checker patterns at different frequencies, same
	// outer rectangle and mean brightness -> texture, not geometry/color.
	golden := solid(64, 64, [3]uint8{128, 128, 128})
	current := solid(64, 64, [3]uint8{128, 128, 128})
	fill := func(img *image.NRGBA, step int) {
		for y := 8; y < 56; y++ {
			for x := 8; x < 56; x++ {
				light := ((x-8)/step+(y-8)/step)%2 == 0
				v := uint8(60)
				if light {
					v = 210
				}
				i := img.PixOffset(x, y)
				img.Pix[i], img.Pix[i+1], img.Pix[i+2] = v, v, v
			}
		}
	}
	fill(golden, 8)
	fill(current, 4)
	buf := classify(golden, current, DefaultThresholds())
	counts := [5]int{}
	for _, c := range buf.cat {
		counts[c]++
	}
	if counts[CatTexture] < counts[CatGeometry] {
		t.Fatalf("pattern change not texture-dominant: %+v", counts)
	}
}

func TestAntiAliasingAttribution(t *testing.T) {
	// Identical hard-edged rectangles, current slightly softened only at the
	// edge ring. Matching edges with mild diff classify as anti-aliasing.
	golden := interiorPatch(64, 64, 20, [3]uint8{40, 40, 40}, [3]uint8{180, 90, 200})
	current := interiorPatch(64, 64, 20, [3]uint8{40, 40, 40}, [3]uint8{180, 90, 200})
	for _, p := range [][2]int{{20, 32}, {43, 32}, {32, 20}, {32, 43}} {
		i := current.PixOffset(p[0], p[1])
		current.Pix[i], current.Pix[i+1], current.Pix[i+2] = 150, 70, 170
	}
	buf := classify(golden, current, DefaultThresholds())
	aa := 0
	for _, c := range buf.cat {
		if c == CatAntiAliasing {
			aa++
		}
	}
	if aa == 0 {
		t.Fatalf("softened edge pixels not attributed to anti-aliasing")
	}
}

func TestPerChannelMetricsAndBias(t *testing.T) {
	golden := solid(16, 16, [3]uint8{100, 100, 100})
	current := solid(16, 16, [3]uint8{110, 90, 100})
	buf := classify(golden, current, DefaultThresholds())
	lm := levelMetrics(0, buf)
	if lm.Channels[0].MeanBias <= 0 || lm.Channels[1].MeanBias >= 0 {
		t.Fatalf("signed channel bias wrong: %+v", lm.Channels)
	}
	if lm.Channels[2].MAE != 0 || lm.Channels[0].MAE != 10 {
		t.Fatalf("per-channel MAE wrong: %+v", lm.Channels)
	}
}
