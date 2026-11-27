package render

import "math"

type Material struct {
	Color Color
}

type Box struct {
	Min, Max V3
	Material Material
}

func (b Box) Center() V3 {
	return b.Min.Add(b.Max).Mul(0.5)
}

func (b Box) Size() V3 {
	return b.Max.Sub(b.Min)
}

type Scene struct {
	Boxes       []Box
	LightDir    V3
	LightRadius float64
}

func (s Scene) Intersect(r Ray) (Hit, bool) {
	best := Hit{T: math.Inf(1)}
	if r.Dir.Y < -1e-9 {
		t := -r.Origin.Y / r.Dir.Y
		if t > 1e-6 {
			best = Hit{T: t, Point: r.At(t), Normal: V3{0, 1, 0}, Box: -1, Ground: true}
		}
	}
	for i := range s.Boxes {
		if t, n, ok := intersectBox(r, s.Boxes[i]); ok && t < best.T {
			best = Hit{T: t, Point: r.At(t), Normal: n, Box: i}
		}
	}
	return best, !math.IsInf(best.T, 1)
}

// Occluded tests a shadow ray against the same analytic occluders used by the
// primary view. The small epsilon rejects intersections at the ray origin.
func (s Scene) Occluded(origin, direction V3) bool {
	r := Ray{Origin: origin, Dir: direction.Normalize()}
	for _, box := range s.Boxes {
		if t, _, ok := intersectBox(r, box); ok && t > 1e-5 {
			return true
		}
	}
	return false
}

func intersectBox(r Ray, b Box) (float64, V3, bool) {
	tmin, tmax := -math.Inf(1), math.Inf(1)
	axis := 0
	sign := 1.0
	for a := 0; a < 3; a++ {
		var o, d, lo, hi float64
		switch a {
		case 0:
			o, d, lo, hi = r.Origin.X, r.Dir.X, b.Min.X, b.Max.X
		case 1:
			o, d, lo, hi = r.Origin.Y, r.Dir.Y, b.Min.Y, b.Max.Y
		default:
			o, d, lo, hi = r.Origin.Z, r.Dir.Z, b.Min.Z, b.Max.Z
		}
		if math.Abs(d) < 1e-12 {
			if o < lo || o > hi {
				return 0, V3{}, false
			}
			continue
		}
		t1, t2 := (lo-o)/d, (hi-o)/d
		s := 1.0
		if t1 > t2 {
			t1, t2 = t2, t1
			s = -1.0
		}
		if t1 > tmin {
			tmin, axis, sign = t1, a, s
		}
		if t2 < tmax {
			tmax = t2
		}
		if tmin > tmax {
			return 0, V3{}, false
		}
	}
	if tmin <= 1e-6 {
		return 0, V3{}, false
	}
	var n V3
	switch axis {
	case 0:
		n = V3{sign, 0, 0}
	case 1:
		n = V3{0, sign, 0}
	default:
		n = V3{0, 0, sign}
	}
	return tmin, n, true
}
