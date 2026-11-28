package road

import "math"

// Spline is a centripetal Catmull-Rom curve through a set of control points.
// The centripetal parameterization (alpha = 0.5) prevents cusps and loops on
// sharp corners, which is the first line of defense against flipped faces.
type Spline struct {
	Pts    []Vec3
	Closed bool
}

const catmullAlpha = 0.5

func (s *Spline) pointAt(i int) Vec3 {
	n := len(s.Pts)
	if s.Closed {
		return s.Pts[(i%n+n)%n]
	}
	if i < 0 {
		// Zero-tangent phantom point: mirror P1 about P0 so the curve leaves
		// the first control point with zero end derivative and no overshoot.
		return s.Pts[0].Scale(2).Sub(s.Pts[1])
	}
	if i >= n {
		return s.Pts[n-1].Scale(2).Sub(s.Pts[n-2])
	}
	return s.Pts[i]
}

func (s *Spline) segmentCount() int {
	if s.Closed {
		return len(s.Pts)
	}
	return len(s.Pts) - 1
}

// evalSegment evaluates segment i at local parameter t in [0,1].
func (s *Spline) evalSegment(i int, u float64) Vec3 {
	p0 := s.pointAt(i - 1)
	p1 := s.pointAt(i)
	p2 := s.pointAt(i + 1)
	p3 := s.pointAt(i + 2)

	dt := func(a, b Vec3) float64 { return math.Pow(a.Sub(b).Len(), catmullAlpha) }
	t0 := 0.0
	t1 := t0 + dt(p1, p0)
	t2 := t1 + dt(p2, p1)
	t3 := t2 + dt(p3, p2)
	// The caller passes a local t in [0,1]; map it onto this segment's knot
	// interval [t1,t2] before evaluating the nested interpolations.
	t := t1 + clamp01(u)*(t2-t1)

	// Each level linearly blends by the normalized local parameter, so the
	// curve interpolates p1 at t=t1 and p2 at t=t2 exactly.
	a1 := p0.Lerp(p1, (t-t0)/(t1-t0))
	a2 := p1.Lerp(p2, (t-t1)/(t2-t1))
	a3 := p2.Lerp(p3, (t-t2)/(t3-t2))
	b1 := a1.Lerp(a2, (t-t0)/(t2-t0))
	b2 := a2.Lerp(a3, (t-t1)/(t3-t1))
	return b1.Lerp(b2, (t-t1)/(t2-t1))
}

// densePolyline rasterizes every segment into a fine polyline and returns the
// points together with cumulative arc length at each point.
func (s *Spline) densePolyline(perSegment int) ([]Vec3, []float64) {
	segs := s.segmentCount()
	points := make([]Vec3, 0, segs*perSegment+1)
	lengths := make([]float64, 0, cap(points))
	total := 0.0
	for i := 0; i < segs; i++ {
		start := 0
		if i > 0 {
			start = 1
		}
		for k := start; k <= perSegment; k++ {
			p := s.evalSegment(i, float64(k)/float64(perSegment))
			if len(points) > 0 {
				total += p.Sub(points[len(points)-1]).Len()
			}
			points = append(points, p)
			lengths = append(lengths, total)
		}
	}
	return points, lengths
}

// Station holds one uniformly spaced sample of the centerline.
type Station struct {
	S        float64 // arc length from the start
	Pos      Vec3
	Tangent  Vec3    // unit tangent (travel direction)
	CurveVec Vec3    // dT/ds, magnitude equals curvature 1/R
	Kappa    float64 // unsigned curvature
}

// Sample resamples the centerline at uniform arc length. n is the number of
// stations (for a closed spline station n wraps onto station 0).
func (s *Spline) Sample(n, perSegment int) []Station {
	points, lengths := s.densePolyline(perSegment)
	total := lengths[len(lengths)-1]

	at := func(dist float64) Vec3 {
		dist = math.Max(0, math.Min(dist, total))
		lo, hi := 0, len(lengths)-1
		for hi-lo > 1 {
			mid := (lo + hi) / 2
			if lengths[mid] <= dist {
				lo = mid
			} else {
				hi = mid
			}
		}
		span := lengths[hi] - lengths[lo]
		u := 0.0
		if span > 0 {
			u = (dist - lengths[lo]) / span
		}
		return points[lo].Lerp(points[hi], u)
	}

	count := n
	if s.Closed {
		count = n - 1
	}
	out := make([]Station, 0, n)
	step := total / float64(count)
	epsilon := math.Max(total*1e-6, 1e-9)

	for i := 0; i < n; i++ {
		dist := float64(i) * step
		if i == n-1 {
			dist = total
		}
		pos := at(dist)
		before := at(dist - epsilon)
		after := at(dist + epsilon)
		if s.Closed {
			// Wrap neighborhoods across the seam.
			if dist-epsilon < 0 {
				before = at(total + dist - epsilon)
			}
			if dist+epsilon > total {
				after = at(dist + epsilon - total)
			}
		}
		tangent := after.Sub(before).Norm()
		out = append(out, Station{S: math.Min(dist, total), Pos: pos, Tangent: tangent})
	}

	// Curvature vectors from central differences of the unit tangent.
	for i := range out {
		prev := out[(i-1+n)%n].Tangent
		next := out[(i+1)%n].Tangent
		if !s.Closed {
			if i == 0 {
				prev = out[0].Tangent
			}
			if i == n-1 {
				next = out[n-1].Tangent
			}
		}
		ds := 2 * step
		if (!s.Closed && (i == 0 || i == n-1)) || ds == 0 {
			ds = step
		}
		cv := next.Sub(prev).Scale(1 / ds)
		out[i].CurveVec = cv
		out[i].Kappa = cv.Len()
	}
	return out
}

// Length returns the total arc length using the same density as sampling.
func (s *Spline) Length(perSegment int) float64 {
	_, lengths := s.densePolyline(perSegment)
	return lengths[len(lengths)-1]
}
