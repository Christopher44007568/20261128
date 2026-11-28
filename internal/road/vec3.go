package road

import "math"

// Vec3 is a right-handed 3D vector. All road math uses this single type so
// the spline, frame and mesh stages share one convention.
type Vec3 struct {
	X, Y, Z float64
}

func V(x, y, z float64) Vec3 { return Vec3{X: x, Y: y, Z: z} }

func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }

func (a Vec3) Norm() Vec3 {
	n := a.Len()
	if n < 1e-12 {
		return Vec3{}
	}
	return a.Scale(1 / n)
}

// Lerp returns the linear interpolation a + t*(b-a).
func (a Vec3) Lerp(b Vec3, t float64) Vec3 {
	return Vec3{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
		Z: a.Z + (b.Z-a.Z)*t,
	}
}

// Rotate rotates the vector around the unit axis by angle (radians) using
// Rodrigues' formula. The axis must be normalized.
func (a Vec3) Rotate(axis Vec3, angle float64) Vec3 {
	cos := math.Cos(angle)
	sin := math.Sin(angle)
	term := axis.Cross(a).Scale(sin)
	return a.Scale(cos).Add(term).Add(axis.Scale(axis.Dot(a) * (1 - cos)))
}

func clamp01(t float64) float64 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

// smoothstep is the cubic Hermite ease, C1 continuous at both ends.
func smoothstep(t float64) float64 {
	t = clamp01(t)
	return t * t * (3 - 2*t)
}

func rad(degrees float64) float64 { return degrees * math.Pi / 180 }
func deg(r float64) float64       { return r * 180 / math.Pi }

// Rad converts degrees to radians for callers outside the package.
func Rad(degrees float64) float64 { return rad(degrees) }
