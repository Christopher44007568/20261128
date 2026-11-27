package tonecurve

import (
	"math"
	"testing"
)

// aggressivePoints deliberately pushes each zone hard so a naive blended
// curve would overshoot; the monotone refit must keep the global map sane.
func testCurve(t *testing.T) *Curve {
	t.Helper()
	shadow := []Point{{0, 0}, {0.25, 0.42}, {0.5, 0.62}, {1, 1}}
	mid := []Point{{0, 0}, {0.5, 0.42}, {0.75, 0.6}, {1, 1}}
	highlight := []Point{{0, 0}, {0.5, 0.4}, {0.75, 0.55}, {1, 0.82}}
	curve, err := NewCurve(shadow, mid, highlight, NewWeights(0.32, 0.68), 512)
	if err != nil {
		t.Fatalf("NewCurve: %v", err)
	}
	return curve
}

func TestSplineInterpolatesAndIsMonotone(t *testing.T) {
	xs := []float64{0, 0.25, 0.5, 0.75, 1}
	ys := []float64{0, 0.42, 0.4, 0.7, 1} // non-monotone raw data must error
	if _, err := NewMonotoneSpline(xs, ys); err == nil {
		t.Fatal("expected error for non-monotone ys")
	}

	ys = []float64{0, 0.1, 0.5, 0.55, 1}
	s, err := NewMonotoneSpline(xs, ys)
	if err != nil {
		t.Fatal(err)
	}
	for i, x := range xs {
		if got := s.Eval(x); math.Abs(got-ys[i]) > 1e-12 {
			t.Errorf("interpolation at %v: got %.4f want %.4f", x, got, ys[i])
		}
	}
	prev := -1.0
	for i := 0; i <= 2000; i++ {
		v := s.Eval(float64(i) / 2000)
		if v < prev-1e-12 {
			t.Fatalf("spline decreased: %.6f -> %.6f", prev, v)
		}
		if v < -1e-12 || v > 1+1e-12 {
			t.Fatalf("spline out of range: %.6f", v)
		}
		prev = v
	}
	// Clamping outside the domain.
	if s.Eval(-5) != s.Eval(0) || s.Eval(9) != s.Eval(1) {
		t.Fatal("domain clamping failed")
	}
}

func TestWeightsPartitionOfUnity(t *testing.T) {
	w := NewWeights(0.3, 0.7)
	for i := 0; i <= 1000; i++ {
		x := float64(i) / 1000
		sh, mid, hi := w.At(x)
		if sh < 0 || mid < 0 || hi < 0 {
			t.Fatalf("negative weight at %.3f: %v %v %v", x, sh, mid, hi)
		}
		if sum := sh + mid + hi; math.Abs(sum-1) > 1e-12 {
			t.Fatalf("weights sum %.6f at %.3f", sum, x)
		}
	}
	// Endpoints belong to a single zone.
	if sh, _, hi := w.At(0); sh != 1 || hi != 0 {
		t.Fatal("shadow must own x=0")
	}
	if _, _, hi := w.At(1); hi != 1 {
		t.Fatal("highlight must own x=1")
	}
}

func TestCurveMonotoneAcrossJunctions(t *testing.T) {
	curve := testCurve(t)
	prev := -1.0
	for i := 0; i <= 10000; i++ {
		v := curve.Apply(float64(i) / 10000)
		if v < prev-1e-9 {
			t.Fatalf("mapping decreased at step %d: %.8f -> %.8f", i, prev, v)
		}
		if v < 0 || v > 1 {
			t.Fatalf("mapping out of [0,1]: %.8f", v)
		}
		prev = v
	}
}

func TestExtremeInputsAreClamped(t *testing.T) {
	curve := testCurve(t)
	lo := curve.Apply(math.Inf(-1))
	hi := curve.Apply(math.Inf(1))
	if lo != curve.Apply(0) || hi != curve.Apply(1) {
		t.Fatal("infinite inputs not clamped to domain ends")
	}
	if math.IsNaN(curve.Apply(math.NaN())) {
		t.Fatal("NaN input must map to a defined value")
	}
	for _, v := range []float64{-10, 10, -0.0001, 1.0001} {
		out := curve.Apply(v)
		if out < 0 || out > 1 {
			t.Fatalf("extreme input %.2f mapped out of range: %.4f", v, out)
		}
	}
}

func TestNeutralGrayHasNoColorCast(t *testing.T) {
	curve := testCurve(t)
	for i := 0; i <= 255; i++ {
		v := float64(i) / 255
		r, g, b := AdjustRGB(curve, v, v, v)
		if math.Abs(r-g) > 1e-12 || math.Abs(g-b) > 1e-12 {
			t.Fatalf("neutral %.3f took a cast: %.6f %.6f %.6f", v, r, g, b)
		}
		if r < 0 || r > 1 {
			t.Fatalf("neutral output out of range: %.6f", r)
		}
	}
	// Black and white endpoints stay well defined.
	r, g, b := AdjustRGB(curve, 0, 0, 0)
	if r != 0 || g != 0 || b != 0 {
		t.Fatal("black did not map to black")
	}
}

func TestHueRatiosPreservedInGamut(t *testing.T) {
	curve := testCurve(t)
	cases := [][3]float64{
		{0.8, 0.2, 0.1},
		{0.15, 0.6, 0.3},
		{0.2, 0.3, 0.75},
		{0.5, 0.5, 0.2},
	}
	for _, c := range cases {
		r, g, b := AdjustRGB(curve, c[0], c[1], c[2])
		for _, v := range []float64{r, g, b} {
			if v < 0 || v > 1 {
				t.Fatalf("out-of-gamut result %v from %v", [3]float64{r, g, b}, c)
			}
		}
		lumaIn := Luma(c[0], c[1], c[2])
		target := curve.Apply(lumaIn)
		gain := target / lumaIn
		if gain <= 1 {
			// Darkening path scales every channel uniformly: ratios are exact.
			for j, in := range c {
				got := [3]float64{r, g, b}[j]
				if math.Abs(got-in*gain) > 1e-12 {
					t.Fatalf("channel %d not uniformly scaled: %.6f vs %.6f", j, got, in*gain)
				}
			}
		}
	}
}

func TestIdentityCurveLeavesImageUnchanged(t *testing.T) {
	identity := []Point{{0, 0}, {1, 1}}
	curve, err := NewCurve(identity, identity, identity, NewWeights(0.3, 0.7), 256)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i <= 100; i++ {
		v := float64(i) / 100
		if got := curve.Apply(v); math.Abs(got-v) > 1e-9 {
			t.Fatalf("identity drift: %.6f -> %.6f", v, got)
		}
	}
}

// TestJunctionSmoothness verifies there is no slope discontinuity where the
// shadow->midtone and midtone->highlight weight crossfades live. The numeric
// first derivative must stay finite and bounded instead of jumping.
func TestJunctionSmoothness(t *testing.T) {
	curve := testCurve(t)
	const eps = 1e-5
	const n = 20000
	prevSlope := math.Inf(1)
	maxJump := 0.0
	for i := 1; i < n; i++ {
		x := float64(i) / n
		slope := (curve.Apply(x+eps) - curve.Apply(x-eps)) / (2 * eps)
		if slope < -1e-9 {
			t.Fatalf("negative slope %.6f at %.4f", slope, x)
		}
		if i > 1 {
			if jump := math.Abs(slope - prevSlope); jump > maxJump {
				maxJump = jump
			}
		}
		prevSlope = slope
	}
	// A hard seam would produce a derivative jump on the order of O(1) or
	// larger between adjacent samples; a C1 crossfade stays well under that.
	if maxJump > 0.05 {
		t.Fatalf("junction slope jump too large: %.4f", maxJump)
	}
}

// TestAdjustedRampMonotone exercises the full render path end to end: the
// adjusted neutral ramp must itself be non-decreasing column by column.
func TestAdjustedRampMonotone(t *testing.T) {
	curve := testCurve(t)
	img := RenderCurveOnGradient(curve, 4096, 4)
	prev := uint8(0)
	for x := 0; x < 4096; x++ {
		c := img.RGBAAt(x, 0)
		if c.R != c.G || c.G != c.B {
			t.Fatalf("ramp pixel %d not neutral: %v", x, c)
		}
		if c.R < prev {
			t.Fatalf("rendered ramp decreased at column %d: %d < %d", x, c.R, prev)
		}
		prev = c.R
	}
}

// TestRandomExtremePointsStaysMonotone feeds random aggressive control points
// through all three zones to prove monotonicity does not depend on tuning.
func TestRandomExtremePointsStaysMonotone(t *testing.T) {
	seed := int64(12345)
	next := func() float64 {
		seed = (seed*1103515245 + 12345) & 0x7fffffff
		return float64(seed) / 0x7fffffff
	}
	for iter := 0; iter < 50; iter++ {
		mk := func() []Point {
			pts := make([]Point, 0, 5)
			ys := []float64{0, next(), next(), next(), 1}
			for i := 1; i < 4; i++ {
				for j := i; j > 0 && ys[j] < ys[j-1]; j-- {
					ys[j], ys[j-1] = ys[j-1], ys[j]
				}
			}
			for i := 1; i < 4; i++ {
				pts = append(pts, Point{
					X: float64(i) / 4,
					Y: ys[i],
				})
			}
			pts = append([]Point{{0, 0}}, pts...)
			pts = append(pts, Point{1, 1})
			return pts
		}
		curve, err := NewCurve(mk(), mk(), mk(), NewWeights(0.3, 0.7), 512)
		if err != nil {
			t.Fatalf("iteration %d: %v", iter, err)
		}
		prev := -1.0
		for i := 0; i <= 2000; i++ {
			v := curve.Apply(float64(i) / 2000)
			if v < prev-1e-9 || v < 0 || v > 1 {
				t.Fatalf("iteration %d broke monotonicity/range", iter)
			}
			prev = v
		}
	}
}
