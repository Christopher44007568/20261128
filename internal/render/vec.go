package render

import "math"

// V3 is a three-dimensional vector in a right-handed, Y-up world.
type V3 struct {
	X, Y, Z float64
}

func (a V3) Add(b V3) V3      { return V3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a V3) Sub(b V3) V3      { return V3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a V3) Mul(s float64) V3 { return V3{a.X * s, a.Y * s, a.Z * s} }
func (a V3) Dot(b V3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func (a V3) Cross(b V3) V3 {
	return V3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}

func (a V3) Length() float64 { return math.Sqrt(a.Dot(a)) }

func (a V3) Normalize() V3 {
	n := a.Length()
	if n == 0 {
		return V3{}
	}
	return a.Mul(1 / n)
}

func (a V3) Clamp01() V3 {
	return V3{clamp(a.X, 0, 1), clamp(a.Y, 0, 1), clamp(a.Z, 0, 1)}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func mix(a, b V3, t float64) V3 {
	return V3{lerp(a.X, b.X, t), lerp(a.Y, b.Y, t), lerp(a.Z, b.Z, t)}
}

// Color is a linear RGB triple. The renderer applies gamma only at output.
type Color = V3

func (c Color) RGBA8() (uint8, uint8, uint8, uint8) {
	c = c.Clamp01()
	return uint8(math.Round(math.Pow(c.X, 1/2.2) * 255)),
		uint8(math.Round(math.Pow(c.Y, 1/2.2) * 255)),
		uint8(math.Round(math.Pow(c.Z, 1/2.2) * 255)), 255
}
