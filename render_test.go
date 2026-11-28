package main

import "testing"

func TestUnloadedRenderIsVisible(t *testing.T) {
	p := buildPyramid(generatePhantom(BaseDim), MaxLevel+1)
	s := NewChunkStream(p)
	cam := Camera{Center: Vec3{0.50, 0.50, 0.5664}, Zoom: 1.65}
	img, stats := renderSlice(s, cam)
	if stats.FallbackRate() != 1 {
		t.Fatalf("root-only fallback rate = %.3f, want 1", stats.FallbackRate())
	}
	visible := 0
	for y := 0; y < SliceSize; y++ {
		for x := 0; x < SliceSize; x++ {
			c := img.RGBAAt(x, y)
			if int(c.R)+int(c.G)+int(c.B) > 120 {
				visible++
			}
		}
	}
	total := SliceSize * SliceSize
	if visible*100/total < 15 {
		t.Fatalf("unloaded slice is too dark: %d/%d visible pixels", visible, total)
	}
}
