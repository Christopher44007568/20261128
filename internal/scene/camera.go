package scene

import (
	"math"

	"motionblur/internal/mathx"
)

type Ray struct {
	Origin    mathx.Vec3
	Direction mathx.Vec3
}

type Camera struct {
	Position   mathx.Vec3
	Forward    mathx.Vec3
	Right      mathx.Vec3
	Up         mathx.Vec3
	TanHalfFOV float64
	Aspect     float64
}

func NewCamera(position, target mathx.Vec3, fovYDegrees, aspect float64) Camera {
	forward := target.Sub(position).Normalize()
	right := forward.Cross(mathx.V3(0, 1, 0)).Normalize()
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

func (c Camera) Ray(uv mathx.Vec2) Ray {
	x := (uv.X*2 - 1) * c.Aspect * c.TanHalfFOV
	y := (1 - uv.Y*2) * c.TanHalfFOV
	return Ray{
		Origin:    c.Position,
		Direction: c.Forward.Add(c.Right.Mul(x)).Add(c.Up.Mul(y)).Normalize(),
	}
}

func (c Camera) Project(world mathx.Vec3) (mathx.Vec2, bool) {
	p := world.Sub(c.Position)
	depth := p.Dot(c.Forward)
	if depth <= 1e-5 {
		return mathx.Vec2{}, false
	}
	x := p.Dot(c.Right) / depth
	y := p.Dot(c.Up) / depth
	return mathx.Vec2{
		X: 0.5 + 0.5*x/(c.Aspect*c.TanHalfFOV),
		Y: 0.5 - 0.5*y/c.TanHalfFOV,
	}, true
}

func (c Camera) PixelPosition(world mathx.Vec3, width, height int) (mathx.Vec2, bool) {
	uv, ok := c.Project(world)
	return mathx.V2(uv.X*float64(width), uv.Y*float64(height)), ok
}

func (c Camera) ViewDepth(world mathx.Vec3) float64 {
	return world.Sub(c.Position).Dot(c.Forward)
}
