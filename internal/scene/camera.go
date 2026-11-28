package scene

import (
	"math"

	"taa/internal/mathutil"
)

type Camera struct {
	Position   mathutil.Vec3
	Forward    mathutil.Vec3
	Right      mathutil.Vec3
	Up         mathutil.Vec3
	TanHalfFOV float64
	Aspect     float64
}

func NewCamera(position, target mathutil.Vec3, fovYDegrees, aspect float64) Camera {
	forward := target.Sub(position).Normalize()
	worldUp := mathutil.V3(0, 1, 0)
	right := forward.Cross(worldUp).Normalize()
	up := right.Cross(forward).Normalize()
	return Camera{
		Position:   position,
		Forward:    forward,
		Right:      right,
		Up:         up,
		TanHalfFOV: math.Tan(fovYDegrees * math.Pi / 360),
		Aspect:     aspect,
	}
}

type Ray struct {
	Origin    mathutil.Vec3
	Direction mathutil.Vec3
}

func (c Camera) Ray(uv mathutil.Vec2) Ray {
	x := (uv.X*2 - 1) * c.Aspect * c.TanHalfFOV
	y := (1 - uv.Y*2) * c.TanHalfFOV
	return Ray{
		Origin:    c.Position,
		Direction: c.Forward.Add(c.Right.Mul(x)).Add(c.Up.Mul(y)).Normalize(),
	}
}

func (c Camera) Project(world mathutil.Vec3) (mathutil.Vec2, bool) {
	p := world.Sub(c.Position)
	depth := p.Dot(c.Forward)
	if depth <= 1e-5 {
		return mathutil.Vec2{}, false
	}
	x := p.Dot(c.Right) / depth
	y := p.Dot(c.Up) / depth
	return mathutil.Vec2{
		X: 0.5 + 0.5*x/(c.Aspect*c.TanHalfFOV),
		Y: 0.5 - 0.5*y/c.TanHalfFOV,
	}, true
}

func (c Camera) ViewDepth(world mathutil.Vec3) float64 {
	return world.Sub(c.Position).Dot(c.Forward)
}
