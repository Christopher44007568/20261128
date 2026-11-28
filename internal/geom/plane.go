package geom

// Plane is a half-space n.p + d = 0 with unit inward-facing normal n:
// points inside the volume satisfy n.p + d >= 0.
type Plane struct {
	N Vec3
	D float64
}

// SignedDistance is positive for points on the inside half-space.
func (p Plane) SignedDistance(point Vec3) float64 {
	return p.N.Dot(point) + p.D
}

// Normalize scales the plane so its normal has unit length.
func (p Plane) Normalize() Plane {
	length := p.N.Length()
	if length < 1e-12 {
		return p
	}
	inv := 1 / length
	return Plane{N: p.N.Scale(inv), D: p.D * inv}
}
