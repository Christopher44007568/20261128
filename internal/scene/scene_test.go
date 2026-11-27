package scene

import (
	"testing"

	"halfres-upscale/upscale"
)

func TestDownsamplePreservesFractionalCoverage(t *testing.T) {
	src := upscale.NewFrame(2, 2)
	src.Set(0, 0, upscale.Color{R: 1, G: 1, B: 1, A: 1})
	src.SetDepth(0, 0, 1)
	for i := range src.Depth {
		if i != 0 {
			src.Depth[i] = 6
		}
	}

	got := Downsample(src, 2)
	c := got.At(0, 0)
	if c.A < 0.249999 || c.A > 0.250001 {
		t.Fatalf("coverage = %.6f, want 0.25", c.A)
	}
	if c.R < 0.999999 || c.G < 0.999999 || c.B < 0.999999 {
		t.Fatalf("unpremultiplied coverage color = %+v, want white", c)
	}
	if got.DepthAt(0, 0) != 1 {
		t.Fatalf("depth = %.3f, want nearest foreground depth 1", got.DepthAt(0, 0))
	}
}

func TestReferenceHasExpectedLayers(t *testing.T) {
	f := Reference()
	if f.Width != Width || f.Height != Height {
		t.Fatalf("reference dimensions = %dx%d", f.Width, f.Height)
	}
	if f.At(256, 160).A < 0.9 {
		t.Fatalf("background plate should contribute coverage")
	}
	if f.DepthAt(58, 120) != depthForeground {
		t.Fatalf("text depth = %.2f, want %.2f", f.DepthAt(58, 120), depthForeground)
	}
	if f.DepthAt(4, 4) != depthFar {
		t.Fatalf("outside depth = %.2f, want %.2f", f.DepthAt(4, 4), depthFar)
	}
}
