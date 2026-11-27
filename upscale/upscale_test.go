package upscale

import (
	"math"
	"testing"
)

func TestBilinearUsesPremultipliedTransparentRGB(t *testing.T) {
	src := NewFrame(2, 1)
	src.Set(0, 0, Color{R: 1, A: 1})
	src.Set(1, 0, Color{B: 1, A: 0})

	got := Bilinear(src, 2)
	if got.Width != 4 || got.Height != 2 {
		t.Fatalf("dimensions = %dx%d, want 4x2", got.Width, got.Height)
	}
	leftEdge := got.At(1, 0)
	if !near(leftEdge.A, 0.75) {
		t.Fatalf("alpha at partial edge = %.4f, want 0.75", leftEdge.A)
	}
	if !near(leftEdge.R, 1) || !near(leftEdge.B, 0) {
		t.Fatalf("transparent RGB leaked into edge: %+v", leftEdge)
	}
	rightEdge := got.At(2, 0)
	if !near(rightEdge.A, 0.25) || !near(rightEdge.R, 1) || !near(rightEdge.B, 0) {
		t.Fatalf("right edge = %+v, want red at alpha 0.25", rightEdge)
	}
}

func TestDepthGuideRejectsOppositePlaneColors(t *testing.T) {
	src := sineDepthEdge()
	got := DepthGuided(src, 2, DefaultDepthConfig())

	foreground := got.At(3, 0)
	if colorDistance(foreground, src.At(1, 0)) > 0.01 {
		t.Fatalf("foreground side pulled toward background: %+v", foreground)
	}
	background := got.At(4, 0)
	if background.R > 0.08 || background.G > 0.10 || background.B > 0.16 {
		t.Fatalf("background side contains foreground halo: %+v", background)
	}
}

func TestNeighborhoodWeightsRejectOppositeColor(t *testing.T) {
	src := sineDepthEdge()
	got := NeighborhoodWeighted(src, 2, DefaultNeighborhoodConfig())

	foreground := got.At(3, 0)
	if colorDistance(foreground, src.At(1, 0)) > 0.01 {
		t.Fatalf("foreground side pulled toward background: %+v", foreground)
	}
	background := got.At(4, 0)
	if background.R > 0.10 || background.G > 0.14 || background.B > 0.22 {
		t.Fatalf("background side contains foreground halo: %+v", background)
	}
}

func TestFilteredAlgorithmsKeepBilinearCoverage(t *testing.T) {
	src := NewFrame(4, 1)
	for x := 0; x < 4; x++ {
		src.Set(x, 0, Color{R: 1, A: []float64{0, 1, 1, 0}[x]})
		src.SetDepth(x, 0, 1)
	}
	bilinear := Bilinear(src, 2)
	depth := DepthGuided(src, 2, DefaultDepthConfig())
	neighborhood := NeighborhoodWeighted(src, 2, DefaultNeighborhoodConfig())
	for x := 0; x < gotWidth(src, 2); x++ {
		a := bilinear.At(x, 0).A
		if !near(depth.At(x, 0).A, a) {
			t.Fatalf("depth alpha at %d = %.4f, bilinear = %.4f", x, depth.At(x, 0).A, a)
		}
		if !near(neighborhood.At(x, 0).A, a) {
			t.Fatalf("neighborhood alpha at %d = %.4f, bilinear = %.4f", x, neighborhood.At(x, 0).A, a)
		}
	}

	partial := bilinear.At(2, 0)
	if partial.A <= 0.20 || partial.A >= 0.80 {
		t.Fatalf("expected fractional coverage at a transparent edge, got %.4f", partial.A)
	}
	if depth.At(2, 0).R < 0.999 || neighborhood.At(2, 0).R < 0.999 {
		t.Fatalf("transparent RGB darkened a soft edge: depth=%+v neighborhood=%+v",
			depth.At(2, 0), neighborhood.At(2, 0))
	}
}

func TestCompareExactImageHasZeroError(t *testing.T) {
	src := sineDepthEdge()
	got := Compare(src, src)
	if got.Mean != 0 || got.EdgeMean != 0 || got.Max != 0 || got.CoverageError != 0 {
		t.Fatalf("self-comparison is not zero: %+v", got)
	}
}

func sineDepthEdge() *Frame {
	src := NewFrame(4, 1)
	for x := 0; x < 4; x++ {
		if x < 2 {
			src.Set(x, 0, Color{R: 1, G: 0.97, B: 0.90, A: 1})
			src.SetDepth(x, 0, 1)
		} else {
			src.Set(x, 0, Color{R: 0.03, G: 0.05, B: 0.09, A: 1})
			src.SetDepth(x, 0, 6)
		}
	}
	return src
}

func gotWidth(f *Frame, scale int) int {
	return f.Width * scale
}

func near(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func colorDistance(a, b Color) float64 {
	dr := a.R - b.R
	dg := a.G - b.G
	db := a.B - b.B
	return math.Sqrt(dr*dr + dg*dg + db*db)
}
