package glass

import "math"

// Vec2 is a point or direction in the scene's shadow-plane coordinates.
type Vec2 struct {
	X float64
	Y float64
}

// RGB stores linear-light values. Values are normally in [0, 1].
type RGB struct {
	R float64
	G float64
	B float64
}

func NewRGB(r, g, b float64) RGB {
	return RGB{R: r, G: g, B: b}
}

func (c RGB) Add(other RGB) RGB {
	return RGB{R: c.R + other.R, G: c.G + other.G, B: c.B + other.B}
}

func (c RGB) Sub(other RGB) RGB {
	return RGB{R: c.R - other.R, G: c.G - other.G, B: c.B - other.B}
}

func (c RGB) Mul(other RGB) RGB {
	return RGB{R: c.R * other.R, G: c.G * other.G, B: c.B * other.B}
}

func (c RGB) Scale(factor float64) RGB {
	return RGB{R: c.R * factor, G: c.G * factor, B: c.B * factor}
}

func (c RGB) Abs() RGB {
	return RGB{R: math.Abs(c.R), G: math.Abs(c.G), B: math.Abs(c.B)}
}

func (c RGB) Max() float64 {
	return math.Max(c.R, math.Max(c.G, c.B))
}

func (c RGB) Dot(other RGB) float64 {
	return c.R*other.R + c.G*other.G + c.B*other.B
}

// ExpNeg converts an optical depth (extinction times path length) into
// per-channel transmittance using the Beer-Lambert law.
func (c RGB) ExpNeg() RGB {
	return RGB{R: math.Exp(-c.R), G: math.Exp(-c.G), B: math.Exp(-c.B)}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func addVec2(a, b Vec2) Vec2 {
	return Vec2{X: a.X + b.X, Y: a.Y + b.Y}
}

func subVec2(a, b Vec2) Vec2 {
	return Vec2{X: a.X - b.X, Y: a.Y - b.Y}
}

func dotVec2(a, b Vec2) float64 {
	return a.X*b.X + a.Y*b.Y
}
