package main

import "math"

type Vec3 struct{ X, Y, Z float64 }

func Add(a, b Vec3) Vec3           { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func Sub(a, b Vec3) Vec3           { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func Scale(a Vec3, s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func Dot(a, b Vec3) float64        { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func Cross(a, b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func Len(a Vec3) float64 { return math.Sqrt(Dot(a, a)) }
func Norm(a Vec3) Vec3   { return Scale(a, 1/Len(a)) }
func Lerp(a, b Vec3, t float64) Vec3 {
	return Vec3{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t, a.Z + (b.Z-a.Z)*t}
}

// Camera is fixed for the whole run: switching debug channels never
// touches it, which guarantees pixel-perfect alignment between views.
type Camera struct {
	Eye, Target, Up Vec3
	FovYDeg         float64
	Near, Far       float64

	forward, right, up Vec3
	tanHalf            float64
}

func NewCamera(eye, target, up Vec3, fovYDeg, near, far float64) *Camera {
	c := &Camera{Eye: eye, Target: target, Up: up, FovYDeg: fovYDeg, Near: near, Far: far}
	c.forward = Norm(Sub(target, eye))
	c.right = Norm(Cross(c.forward, up))
	c.up = Cross(c.right, c.forward)
	c.tanHalf = math.Tan(fovYDeg * math.Pi / 360)
	return c
}

// RayThrough returns the world-space ray for pixel center (px+0.5, py+0.5).
func (c *Camera) RayThrough(px, py int, w, h int) Vec3 {
	ndcX := (float64(px)+0.5)/float64(w)*2 - 1
	ndcY := 1 - (float64(py)+0.5)/float64(h)*2
	aspect := float64(w) / float64(h)
	dir := Add(c.forward,
		Add(Scale(c.right, ndcX*c.tanHalf*aspect),
			Scale(c.up, ndcY*c.tanHalf)))
	return Norm(dir)
}
