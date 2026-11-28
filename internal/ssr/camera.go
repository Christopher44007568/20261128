package ssr

import "math"

// Camera is a pinhole perspective camera. View space uses x=right, y=up,
// z=forward, so the stored depth buffer value is the positive view-space z.
type Camera struct {
	Eye    Vec3
	Target Vec3
	Up     Vec3
	FovY   float64
	Aspect float64

	forward Vec3
	right   Vec3
	up      Vec3
	tanHalf float64
}

func NewCamera(eye, target Vec3, fovY, aspect float64) *Camera {
	c := &Camera{Eye: eye, Target: target, Up: Vec3{0, 1, 0}, FovY: fovY, Aspect: aspect}
	c.forward = target.Sub(eye).Norm()
	c.right = c.forward.Cross(c.Up).Norm()
	c.up = c.right.Cross(c.forward).Norm()
	c.tanHalf = math.Tan(fovY * 0.5)
	return c
}

// RayDir returns the world-space ray direction for pixel (px, py).
func (c *Camera) RayDir(px, py, w, h int) Vec3 {
	ndcX := 2*(float64(px)+0.5)/float64(w) - 1
	ndcY := 1 - 2*(float64(py)+0.5)/float64(h)
	dir := c.forward.
		Add(c.right.Scale(ndcX * c.Aspect * c.tanHalf)).
		Add(c.up.Scale(ndcY * c.tanHalf))
	return dir.Norm()
}

// ToView transforms a world point into camera view space.
func (c *Camera) ToView(p Vec3) Vec3 {
	d := p.Sub(c.Eye)
	return Vec3{d.Dot(c.right), d.Dot(c.up), d.Dot(c.forward)}
}

// ToWorld transforms a view-space direction back into world space.
func (c *Camera) ToWorldDir(v Vec3) Vec3 {
	return c.right.Scale(v.X).Add(c.up.Scale(v.Y)).Add(c.forward.Scale(v.Z)).Norm()
}

// ToWorldPoint transforms a view-space point back into world space.
func (c *Camera) ToWorldPoint(v Vec3) Vec3 {
	return c.Eye.Add(c.right.Scale(v.X)).Add(c.up.Scale(v.Y)).Add(c.forward.Scale(v.Z))
}

// Project maps a view-space point to floating-point pixel coordinates.
// ok is false when the point sits behind the camera plane.
func (c *Camera) Project(v Vec3, w, h int) (u, q float64, ok bool) {
	if v.Z <= 1e-4 {
		return 0, 0, false
	}
	sx := v.X / (v.Z * c.tanHalf * c.Aspect)
	sy := v.Y / (v.Z * c.tanHalf)
	u = (sx + 1) * 0.5 * float64(w)
	q = (1 - sy) * 0.5 * float64(h)
	return u, q, true
}

// FrameBasis exposes the orthonormal basis for diagrams and tests.
func (c *Camera) FrameBasis() (forward, right, up Vec3) {
	return c.forward, c.right, c.up
}
