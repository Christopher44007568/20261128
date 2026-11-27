package tonecurve

import "math"

// Weights partitions the normalized intensity domain into smooth, overlapping
// shadow / midtone / highlight regions. Every weight is non-negative and the
// three sum to exactly 1.0, so blending the per-region curves is a convex
// combination: the junction is a C1 crossfade rather than a hard seam.
//
// shadowEnd and highlightStart define the crossfade ranges. Both are clamped
// to [0,1] and shadowEnd must not exceed highlightStart.
type Weights struct {
	shadowEnd      float64
	highlightStart float64
}

func NewWeights(shadowEnd, highlightStart float64) Weights {
	shadowEnd = clamp01(shadowEnd)
	highlightStart = clamp01(highlightStart)
	if highlightStart < shadowEnd {
		highlightStart = shadowEnd
	}
	return Weights{shadowEnd: shadowEnd, highlightStart: highlightStart}
}

func smoothstep(edge0, edge1, x float64) float64 {
	if edge1 == edge0 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

// At returns (shadow, midtone, highlight) weights at intensity x in [0,1].
func (w Weights) At(x float64) (sh, mid, hi float64) {
	sh = 1 - smoothstep(0, w.shadowEnd, x)
	hi = smoothstep(w.highlightStart, 1, x)
	mid = 1 - sh - hi
	if mid < 0 {
		mid = 0
	}
	return sh, mid, hi
}

// Curve is the combined three-zone tone curve. Each zone owns an independent
// monotone cubic spline; the zones are blended with Weights and the result is
// re-sampled through a second monotone spline so the global mapping is a
// single monotone curve with no junction artifacts.
type Curve struct {
	shadow, midtone, highlight *MonotoneSpline
	weights                    Weights
	final                      *MonotoneSpline
	samples                    int
}

// NewCurve assembles a tone curve from three zone control-point sets.
// Every set maps normalized input->output points, must include the behavior at
// 0 and 1, and must be monotone. resample controls the density of the
// monotonicity-enforcing lookup table.
func NewCurve(shadowPts, midtonePts, highlightPts []Point, w Weights, resample int) (*Curve, error) {
	shadow, err := NewMonotoneSpline(pointsToXY(shadowPts))
	if err != nil {
		return nil, err
	}
	mid, err := NewMonotoneSpline(pointsToXY(midtonePts))
	if err != nil {
		return nil, err
	}
	hi, err := NewMonotoneSpline(pointsToXY(highlightPts))
	if err != nil {
		return nil, err
	}
	if resample < 16 {
		resample = 256
	}
	c := &Curve{
		shadow:    shadow,
		midtone:   mid,
		highlight: hi,
		weights:   w,
		samples:   resample,
	}
	if err := c.build(); err != nil {
		return nil, err
	}
	return c, nil
}

// Point is one normalized (input, output) control point.
type Point struct{ X, Y float64 }

func pointsToXY(pts []Point) (xs, ys []float64) {
	xs = make([]float64, len(pts))
	ys = make([]float64, len(pts))
	for i, p := range pts {
		xs[i] = clamp01(p.X)
		ys[i] = clamp01(p.Y)
	}
	return xs, ys
}

// blendAt evaluates the raw convex combination before monotone re-fitting.
func (c *Curve) blendAt(x float64) float64 {
	sh, mid, hi := c.weights.At(x)
	y := sh*c.shadow.Eval(x) + mid*c.midtone.Eval(x) + hi*c.highlight.Eval(x)
	return clamp01(y)
}

func (c *Curve) build() error {
	xs := make([]float64, c.samples)
	ys := make([]float64, c.samples)
	for i := 0; i < c.samples; i++ {
		xs[i] = float64(i) / float64(c.samples-1)
		ys[i] = c.blendAt(xs[i])
	}
	// Numeric jitter can break strict monotonicity of the blended samples;
	// project onto the nearest non-decreasing sequence before re-fitting.
	for i := 1; i < len(ys); i++ {
		if ys[i] < ys[i-1] {
			ys[i] = ys[i-1]
		}
	}
	spline, err := NewMonotoneSpline(xs, ys)
	if err != nil {
		return err
	}
	c.final = spline
	return nil
}

// Apply maps one normalized intensity through the global monotone curve.
// Inputs outside [0,1] are clamped, so extreme values stay well defined.
func (c *Curve) Apply(x float64) float64 {
	return c.final.Eval(clamp01(x))
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Max(0, math.Min(1, v))
}
