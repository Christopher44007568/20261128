package vec

import "math"

// V3 is a 3-component float64 vector used for positions, directions and colors.
type V3 struct {
	X, Y, Z float64
}

func New(x, y, z float64) V3 { return V3{X: x, Y: y, Z: z} }

func (a V3) Add(b V3) V3        { return V3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a V3) Sub(b V3) V3        { return V3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a V3) Scale(s float64) V3 { return V3{a.X * s, a.Y * s, a.Z * s} }
func (a V3) Mul(b V3) V3        { return V3{a.X * b.X, a.Y * b.Y, a.Z * b.Z} }
func (a V3) Dot(b V3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func (a V3) Cross(b V3) V3 {
	return V3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

func (a V3) Len2() float64 { return a.Dot(a) }
func (a V3) Len() float64  { return math.Sqrt(a.Len2()) }
func (a V3) Normalize() V3 {
	l := a.Len()
	if l == 0 {
		return a
	}
	return a.Scale(1 / l)
}

// Luminance is the Rec. 709 relative luminance of a linear RGB value.
func (a V3) Luminance() float64 {
	return 0.2126*a.X + 0.7152*a.Y + 0.0722*a.Z
}

func Clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// Smoothstep performs Hermite interpolation between edge0 and edge1.
func Smoothstep(edge0, edge1, x float64) float64 {
	t := Clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

// Lerp linearly interpolates between a and b.
func Lerp(a, b, t float64) float64 { return a + (b-a)*t }

func Pi() float64 { return math.Pi }
