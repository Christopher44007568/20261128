package m3

import "math"

type Ray struct {
	Origin, Dir Vec
}

func (r Ray) At(t float64) Vec { return r.Origin.Add(r.Dir.Mul(t)) }

// IntersectTriangle returns the ray parameter and barycentric coordinates.
// Both front and back faces are accepted so thin shadow casters remain solid.
func (r Ray) IntersectTriangle(a, b, c Vec) (t, u, v float64, ok bool) {
	edge1 := b.Sub(a)
	edge2 := c.Sub(a)
	p := r.Dir.Cross(edge2)
	det := edge1.Dot(p)
	if math.Abs(det) < 1e-12 {
		return 0, 0, 0, false
	}
	invDet := 1 / det
	s := r.Origin.Sub(a)
	u = s.Dot(p) * invDet
	if u < -1e-8 || u > 1+1e-8 {
		return 0, 0, 0, false
	}
	q := s.Cross(edge1)
	v = r.Dir.Dot(q) * invDet
	if v < -1e-8 || u+v > 1+1e-8 {
		return 0, 0, 0, false
	}
	t = edge2.Dot(q) * invDet
	if t <= 1e-7 {
		return 0, 0, 0, false
	}
	return t, u, v, true
}

func (r Ray) IntersectPlane(point, normal Vec) (float64, bool) {
	denom := r.Dir.Dot(normal)
	if math.Abs(denom) < 1e-10 {
		return 0, false
	}
	t := point.Sub(r.Origin).Dot(normal) / denom
	return t, t > 1e-7
}
