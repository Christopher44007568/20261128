package geom

import "math"

type Vec3 struct {
	X, Y, Z float64
}

func (v Vec3) Add(o Vec3) Vec3 {
	return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z}
}

func (v Vec3) Sub(o Vec3) Vec3 {
	return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z}
}

func (v Vec3) Mul(s float64) Vec3 {
	return Vec3{v.X * s, v.Y * s, v.Z * s}
}

func (v Vec3) Dot(o Vec3) float64 {
	return v.X*o.X + v.Y*o.Y + v.Z*o.Z
}

func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		X: v.Y*o.Z - v.Z*o.Y,
		Y: v.Z*o.X - v.X*o.Z,
		Z: v.X*o.Y - v.Y*o.X,
	}
}

func (v Vec3) Length() float64 {
	return math.Sqrt(v.Dot(v))
}

func (v Vec3) Normalize() Vec3 {
	n := v.Length()
	if n == 0 {
		return Vec3{}
	}
	return v.Mul(1 / n)
}

type Box struct {
	Min Vec3
	Max Vec3
}

func NewBox(x0, y0, z0, x1, y1, z1 float64) Box {
	return Box{
		Min: Vec3{X: math.Min(x0, x1), Y: math.Min(y0, y1), Z: math.Min(z0, z1)},
		Max: Vec3{X: math.Max(x0, x1), Y: math.Max(y0, y1), Z: math.Max(z0, z1)},
	}
}

func (b Box) Corners() [8]Vec3 {
	return [8]Vec3{
		{X: b.Min.X, Y: b.Min.Y, Z: b.Min.Z},
		{X: b.Max.X, Y: b.Min.Y, Z: b.Min.Z},
		{X: b.Max.X, Y: b.Max.Y, Z: b.Min.Z},
		{X: b.Min.X, Y: b.Max.Y, Z: b.Min.Z},
		{X: b.Min.X, Y: b.Min.Y, Z: b.Max.Z},
		{X: b.Max.X, Y: b.Min.Y, Z: b.Max.Z},
		{X: b.Max.X, Y: b.Max.Y, Z: b.Max.Z},
		{X: b.Min.X, Y: b.Max.Y, Z: b.Max.Z},
	}
}

type Face struct {
	Corners [4]Vec3
	Normal  Vec3
}

func (b Box) Faces() [6]Face {
	c := b.Corners()
	return [6]Face{
		{Corners: [4]Vec3{c[0], c[3], c[2], c[1]}, Normal: Vec3{Y: -1}},
		{Corners: [4]Vec3{c[4], c[5], c[6], c[7]}, Normal: Vec3{Y: 1}},
		{Corners: [4]Vec3{c[0], c[1], c[5], c[4]}, Normal: Vec3{Z: -1}},
		{Corners: [4]Vec3{c[3], c[7], c[6], c[2]}, Normal: Vec3{Z: 1}},
		{Corners: [4]Vec3{c[0], c[4], c[7], c[3]}, Normal: Vec3{X: -1}},
		{Corners: [4]Vec3{c[1], c[2], c[6], c[5]}, Normal: Vec3{X: 1}},
	}
}
