package tonecurve

import (
	"fmt"
	"math"
	"sort"
)

// MonotoneSpline is a Fritsch–Carlson monotone cubic Hermite interpolator.
// Given a non-decreasing (or non-increasing) set of samples it produces a
// piecewise cubic curve that never overshoots, so the resulting mapping is
// guaranteed to stay monotone even with aggressive control points.
type MonotoneSpline struct {
	xs, ys, ms []float64
	incr       bool
}

// NewMonotoneSpline builds an interpolator through (xs[i], ys[i]).
// xs must be strictly increasing and ys must be monotone; either direction
// is supported. A single-point degenerate case yields a constant curve.
func NewMonotoneSpline(xs, ys []float64) (*MonotoneSpline, error) {
	n := len(xs)
	if n != len(ys) || n == 0 {
		return nil, fmt.Errorf("need equal, non-empty xs/ys, got %d and %d", len(xs), len(ys))
	}
	for i := 1; i < n; i++ {
		if xs[i] <= xs[i-1] {
			return nil, fmt.Errorf("xs must be strictly increasing")
		}
	}
	incr := true
	for i := 1; i < n; i++ {
		if ys[i] < ys[i-1] {
			incr = false
			break
		}
	}
	if !incr {
		for i := 1; i < n; i++ {
			if ys[i] > ys[i-1] {
				return nil, fmt.Errorf("ys must be monotone")
			}
		}
	}

	s := &MonotoneSpline{
		xs:   append([]float64(nil), xs...),
		ys:   append([]float64(nil), ys...),
		ms:   make([]float64, n),
		incr: incr,
	}

	if n == 1 {
		return s, nil
	}

	// Secant slopes per interval.
	ds := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		ds[i] = (ys[i+1] - ys[i]) / (xs[i+1] - xs[i])
	}

	// Initial tangents: average of adjacent secants.
	s.ms[0] = ds[0]
	s.ms[n-1] = ds[n-2]
	for i := 1; i < n-1; i++ {
		if ds[i-1] == 0 || ds[i] == 0 || (ds[i-1] > 0) != (ds[i] > 0) {
			s.ms[i] = 0 // local extremum: flatten
		} else {
			s.ms[i] = (ds[i-1] + ds[i]) * 0.5
		}
	}

	// Fritsch–Carlson constraints prevent overshoot and preserve monotonicity.
	for i := 0; i < n-1; i++ {
		if ds[i] == 0 {
			s.ms[i] = 0
			s.ms[i+1] = 0
			continue
		}
		ak := s.ms[i] / ds[i]
		bk := s.ms[i+1] / ds[i]
		h := math.Hypot(ak, bk)
		if h > 3 {
			t := 3 / h
			s.ms[i] = t * ak * ds[i]
			s.ms[i+1] = t * bk * ds[i]
		}
	}
	return s, nil
}

// Eval returns the interpolated value at x, clamped to the sample domain.
func (s *MonotoneSpline) Eval(x float64) float64 {
	n := len(s.xs)
	if n == 1 || x <= s.xs[0] {
		return s.ys[0]
	}
	if x >= s.xs[n-1] {
		return s.ys[n-1]
	}
	i := sort.Search(n-1, func(k int) bool { return x < s.xs[k+1] })
	h := s.xs[i+1] - s.xs[i]
	t := (x - s.xs[i]) / h
	t2 := t * t
	t3 := t2 * t
	h00 := 2*t3 - 3*t2 + 1
	h10 := t3 - 2*t2 + t
	h01 := -2*t3 + 3*t2
	h11 := t3 - t2
	return h00*s.ys[i] + h10*h*s.ms[i] + h01*s.ys[i+1] + h11*h*s.ms[i+1]
}
