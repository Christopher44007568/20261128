package m3

import "math"

type Vec struct {
	X, Y, Z float64
}

func V(x, y, z float64) Vec { return Vec{x, y, z} }

func (a Vec) Add(b Vec) Vec { return Vec{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec) Sub(b Vec) Vec { return Vec{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec) Mul(s float64) Vec {
	return Vec{a.X * s, a.Y * s, a.Z * s}
}
func (a Vec) MulV(b Vec) Vec { return Vec{a.X * b.X, a.Y * b.Y, a.Z * b.Z} }
func (a Vec) Dot(b Vec) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}
func (a Vec) Cross(b Vec) Vec {
	return Vec{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}
func (a Vec) Len2() float64 { return a.Dot(a) }
func (a Vec) Len() float64  { return math.Sqrt(a.Len2()) }
func (a Vec) Normalize() Vec {
	l := a.Len()
	if l < 1e-12 {
		return Vec{}
	}
	return a.Mul(1 / l)
}
func (a Vec) Lerp(b Vec, t float64) Vec {
	return a.Add(b.Sub(a).Mul(t))
}
func (a Vec) Clamp01() Vec {
	return Vec{clamp(a.X, 0, 1), clamp(a.Y, 0, 1), clamp(a.Z, 0, 1)}
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}
