package render

import (
	"math"

	"rocklod/internal/geom"
)

type Camera struct {
	Eye    geom.Vec3
	Target geom.Vec3
	Up     geom.Vec3
	FOVY   float64
}

type cameraBasis struct {
	right, up, forward geom.Vec3
	tanHalf            float64
}

func (c Camera) basis() cameraBasis {
	forward := c.Target.Sub(c.Eye).Normalize()
	upHint := c.Up
	if upHint.Len() < 1e-9 {
		upHint = geom.V3(0, 1, 0)
	}
	right := forward.Cross(upHint).Normalize()
	up := right.Cross(forward).Normalize()
	return cameraBasis{right: right, up: up, forward: forward, tanHalf: math.Tan(c.FOVY * math.Pi / 360)}
}

func (c Camera) Project(p geom.Vec3, w, h int) (geom.Vec2, float64, bool) {
	b := c.basis()
	rel := p.Sub(c.Eye)
	x, y, z := rel.Dot(b.right), rel.Dot(b.up), rel.Dot(b.forward)
	if z <= 0.015 {
		return geom.Vec2{}, z, false
	}
	aspect := float64(w) / float64(h)
	sx := float64(w)*0.5 + (x/(z*b.tanHalf*aspect))*float64(w)*0.5
	sy := float64(h)*0.5 - (y/(z*b.tanHalf))*float64(h)*0.5
	return geom.Vec2{X: sx, Y: sy}, z, true
}

func (c Camera) Ray(nx, ny float64, w, h int) geom.Vec3 {
	b := c.basis()
	aspect := float64(w) / float64(h)
	return b.forward.
		Add(b.right.Mul(nx * b.tanHalf * aspect)).
		Add(b.up.Mul(ny * b.tanHalf)).
		Normalize()
}

func SampleCamera(sphere geom.Sphere, ratio float64, azimuth, elevation float64) Camera {
	r := sphere.Radius * ratio
	eye := sphere.Center.Add(geom.V3(
		math.Cos(elevation)*math.Cos(azimuth)*r,
		math.Sin(elevation)*r,
		math.Cos(elevation)*math.Sin(azimuth)*r,
	))
	return Camera{
		Eye:    eye,
		Target: sphere.Center.Add(geom.V3(0, -0.08*sphere.Radius, 0)),
		Up:     geom.V3(0, 1, 0),
		FOVY:   31,
	}
}
