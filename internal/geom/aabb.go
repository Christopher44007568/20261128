package geom

// AABB is an axis-aligned bounding box defined by its min and max corners.
type AABB struct {
	Min Vec3
	Max Vec3
}

// NewAABB builds an AABB from a center and half-extents.
func NewAABB(center Vec3, half Vec3) AABB {
	return AABB{Min: center.Sub(half), Max: center.Add(half)}
}

// Center returns the box center.
func (b AABB) Center() Vec3 {
	return b.Min.Add(b.Max).Scale(0.5)
}

// HalfExtents returns the half size along each axis.
func (b AABB) HalfExtents() Vec3 {
	return b.Max.Sub(b.Min).Scale(0.5)
}

// Vertices returns the eight corners of the box.
func (b AABB) Vertices() [8]Vec3 {
	return [8]Vec3{
		{b.Min.X, b.Min.Y, b.Min.Z},
		{b.Max.X, b.Min.Y, b.Min.Z},
		{b.Max.X, b.Max.Y, b.Min.Z},
		{b.Min.X, b.Max.Y, b.Min.Z},
		{b.Min.X, b.Min.Y, b.Max.Z},
		{b.Max.X, b.Min.Y, b.Max.Z},
		{b.Max.X, b.Max.Y, b.Max.Z},
		{b.Min.X, b.Max.Y, b.Max.Z},
	}
}

// SupportPoint returns the corner furthest along direction d.
// For an inward-facing plane normal, this is the minimum signed-distance corner.
func (b AABB) SupportPoint(d Vec3) Vec3 {
	p := b.Center()
	h := b.HalfExtents()
	if d.X < 0 {
		p.X -= h.X
	} else {
		p.X += h.X
	}
	if d.Y < 0 {
		p.Y -= h.Y
	} else {
		p.Y += h.Y
	}
	if d.Z < 0 {
		p.Z -= h.Z
	} else {
		p.Z += h.Z
	}
	return p
}
