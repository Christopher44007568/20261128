// Package math32 provides the small set of float32 vector helpers used by the
// weathering pipeline and the software renderer. It depends only on the
// standard library.
package math32

import "math"

// Vec3 is a three component float32 vector used for positions and directions.
type Vec3 struct {
	X, Y, Z float32
}

func V(x, y, z float32) Vec3 { return Vec3{x, y, z} }

func Add(a, b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func Sub(a, b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func Scale(a Vec3, s float32) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}

func Dot(a, b Vec3) float32 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func Cross(a, b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}

func Length(a Vec3) float32 { return float32(math.Sqrt(float64(Dot(a, a)))) }

func Length2(a Vec3) float32 { return Dot(a, a) }

// Normalize returns the unit vector. Zero vectors map to zero to avoid NaNs.
func Normalize(a Vec3) Vec3 {
	n := Length(a)
	if n < 1e-12 {
		return Vec3{}
	}
	return Scale(a, 1/n)
}

func Distance(a, b Vec3) float32 { return Length(Sub(a, b)) }

// Lerp linearly interpolates each component.
func Lerp(a, b Vec3, t float32) Vec3 {
	return Vec3{
		a.X + (b.X-a.X)*t,
		a.Y + (b.Y-a.Y)*t,
		a.Z + (b.Z-a.Z)*t,
	}
}

// Clamp01 clamps a scalar into the unit interval.
func Clamp01(x float32) float32 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// Clamp keeps x within [lo, hi].
func Clamp(x, lo, hi float32) float32 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// Smoothstep performs the classic Hermite smoothstep on [lo, hi].
func Smoothstep(lo, hi, x float32) float32 {
	t := Clamp((x-lo)/(hi-lo), 0, 1)
	return t * t * (3 - 2*t)
}

// Pi and friends as float32 to avoid repeated conversions at call sites.
const (
	Pi      = float32(math.Pi)
	PiOver2 = float32(math.Pi / 2)
)
