package main

import "math"

// Tri is a scene triangle with flat per-vertex colors and a world-space normal.
type Tri struct {
	V     [3]Vec3
	N     Vec3
	Color Vec3
}

// AABB is an axis-aligned bounding box used for global caster bounds.
type AABB struct {
	Min, Max Vec3
}

func (b AABB) corners() [8]Vec3 {
	lo, hi := b.Min, b.Max
	return [8]Vec3{
		{lo.X, lo.Y, lo.Z}, {hi.X, lo.Y, lo.Z}, {hi.X, hi.Y, lo.Z}, {lo.X, hi.Y, lo.Z},
		{lo.X, lo.Y, hi.Z}, {hi.X, lo.Y, hi.Z}, {hi.X, hi.Y, hi.Z}, {lo.X, hi.Y, hi.Z},
	}
}

// center returns the bounding-sphere center of the box.
func (b AABB) center() Vec3 {
	return b.Min.Add(b.Max).Scale(0.5)
}

// radius returns the bounding-sphere radius of the box.
func (b AABB) radius() float64 {
	return b.Max.Sub(b.Min).Scale(0.5).Len()
}

// addBox appends the 12 outward-facing triangles of an axis-aligned box.
func addBox(tris []Tri, center Vec3, hx, hy, hz float64, color Vec3) []Tri {
	x0, x1 := center.X-hx, center.X+hx
	y0, y1 := center.Y-hy, center.Y+hy
	z0, z1 := center.Z-hz, center.Z+hz
	p := func(x, y, z float64) Vec3 { return Vec3{x, y, z} }
	quad := func(a, b, c, d Vec3, n Vec3) {
		tris = append(tris, Tri{[3]Vec3{a, b, c}, n, color})
		tris = append(tris, Tri{[3]Vec3{a, c, d}, n, color})
	}
	quad(p(x0, y0, z1), p(x1, y0, z1), p(x1, y1, z1), p(x0, y1, z1), Vec3{0, 0, 1})
	quad(p(x1, y0, z0), p(x0, y0, z0), p(x0, y1, z0), p(x1, y1, z0), Vec3{0, 0, -1})
	quad(p(x1, y0, z1), p(x1, y0, z0), p(x1, y1, z0), p(x1, y1, z1), Vec3{1, 0, 0})
	quad(p(x0, y0, z0), p(x0, y0, z1), p(x0, y1, z1), p(x0, y1, z0), Vec3{-1, 0, 0})
	quad(p(x0, y1, z1), p(x1, y1, z1), p(x1, y1, z0), p(x0, y1, z0), Vec3{0, 1, 0})
	quad(p(x0, y0, z0), p(x1, y0, z0), p(x1, y0, z1), p(x0, y0, z1), Vec3{0, -1, 0})
	return tris
}

// buildScene constructs a low-sun-friendly scene dominated by a long wall.
func buildScene() []Tri {
	ground := Vec3{0.42, 0.45, 0.40}
	wall := Vec3{0.62, 0.55, 0.46}
	boxA := Vec3{0.55, 0.40, 0.35}
	boxB := Vec3{0.35, 0.48, 0.60}

	var tris []Tri
	// Ground plane, two triangles, normal +Y.
	tris = append(tris,
		Tri{[3]Vec3{{-90, 0, -90}, {90, 0, -90}, {90, 0, 90}}, Vec3{0, 1, 0}, ground},
		Tri{[3]Vec3{{-90, 0, -90}, {90, 0, 90}, {-90, 0, 90}}, Vec3{0, 1, 0}, ground},
	)
	// Long thin wall along X: the classic low-angle-sun shimmer case.
	tris = addBox(tris, Vec3{0, 3, 6}, 30, 3, 0.6, wall)
	tris = addBox(tris, Vec3{-14, 1.2, -1}, 1.4, 1.2, 1.4, boxA)
	tris = addBox(tris, Vec3{8, 2.0, -4}, 1.0, 2.0, 1.0, boxB)
	tris = addBox(tris, Vec3{20, 0.9, 2}, 1.6, 0.9, 1.2, boxA)
	tris = addBox(tris, Vec3{-24, 1.6, -7}, 1.1, 1.6, 1.1, boxB)
	return tris
}

// casterTriangles returns only the raised occluders. Shadow receivers (the
// large ground plane) are excluded from depth rendering so the low sun cannot
// turn ground-vs-ground depth quantization into self-shadow acne stripes.
func casterTriangles(all []Tri) []Tri {
	out := make([]Tri, 0, len(all))
	for _, t := range all {
		isGround := t.N.Y > 0.99
		if !isGround {
			out = append(out, t)
		}
	}
	return out
}

// casterSceneBounds bounds only the raised occluders; the ground plane is a
// shadow receiver and must not inflate the light-space depth range.
func casterSceneBounds() AABB {
	boxes := []struct {
		center     Vec3
		hx, hy, hz float64
	}{
		{Vec3{0, 3, 6}, 30, 3, 0.6},
		{Vec3{-14, 1.2, -1}, 1.4, 1.2, 1.4},
		{Vec3{8, 2.0, -4}, 1.0, 2.0, 1.0},
		{Vec3{20, 0.9, 2}, 1.6, 0.9, 1.2},
		{Vec3{-24, 1.6, -7}, 1.1, 1.6, 1.1},
	}
	b := AABB{Min: Vec3{math.Inf(1), math.Inf(1), math.Inf(1)},
		Max: Vec3{math.Inf(-1), math.Inf(-1), math.Inf(-1)}}
	for _, bx := range boxes {
		b.Min = minVec(b.Min, bx.center.Sub(Vec3{bx.hx, bx.hy, bx.hz}))
		b.Max = maxVec(b.Max, bx.center.Add(Vec3{bx.hx, bx.hy, bx.hz}))
	}
	return b
}

func minVec(a, b Vec3) Vec3 {
	return Vec3{math.Min(a.X, b.X), math.Min(a.Y, b.Y), math.Min(a.Z, b.Z)}
}

func maxVec(a, b Vec3) Vec3 {
	return Vec3{math.Max(a.X, b.X), math.Max(a.Y, b.Y), math.Max(a.Z, b.Z)}
}

// Camera is a simple pinhole camera.
type Camera struct {
	Eye    Vec3
	Yaw    float64 // radians, 0 looks toward -Z
	Pitch  float64
	Fovy   float64
	Aspect float64
	Near   float64
	Far    float64
}

func (c Camera) forward() Vec3 {
	cp := math.Cos(c.Pitch)
	return Vec3{math.Sin(c.Yaw) * cp, math.Sin(c.Pitch), -math.Cos(c.Yaw) * cp}
}

func (c Camera) basis() (f, right, up Vec3) {
	f = c.forward()
	worldUp := Vec3{0, 1, 0}
	right = f.Cross(worldUp).Normalize()
	up = right.Cross(f).Normalize()
	return f, right, up
}

func (c Camera) view() Mat4 {
	f, _, up := c.basis()
	return lookAt(c.Eye, c.Eye.Add(f), up)
}

// sunDirection converts an azimuth/elevation description into a light direction.
func sunDirection(azimuth, elevation float64) Vec3 {
	e := elevation * math.Pi / 180
	a := azimuth * math.Pi / 180
	return Vec3{math.Cos(e) * math.Cos(a), math.Sin(e), math.Cos(e) * math.Sin(a)}.Normalize()
}
