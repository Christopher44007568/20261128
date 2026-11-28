package scene

import (
	"math"

	"motionblur/internal/mathx"
)

const (
	BackgroundZ = 1.8
	FanZ        = 0.0
)

type Source uint32

const (
	SourceBackground Source = 0
	SourceFan        Source = 1
)

func (s Source) IsBackground() bool {
	return s == SourceBackground
}

type Hit struct {
	Point  mathx.Vec3
	Normal mathx.Vec3
	Color  mathx.Vec3
	Depth  float64
	Source Source
}

type Scene struct {
	BladeCount int
	Outer      float64
	Hub        float64
	HalfAngle  float64
}

func DefaultScene() Scene {
	return Scene{
		BladeCount: 6,
		Outer:      1.28,
		Hub:        0.10,
		HalfAngle:  0.155,
	}
}

func (s Scene) Trace(cam Camera, bladeAngle float64, uv mathx.Vec2) Hit {
	ray := cam.Ray(uv)
	if fan, ok := s.intersectFan(cam, ray, bladeAngle); ok {
		return fan
	}
	if background, ok := s.intersectBackground(cam, ray); ok {
		return background
	}

	point := ray.Origin.Add(ray.Direction.Mul(BackgroundZ - ray.Origin.Z))
	return Hit{
		Point:  point,
		Normal: mathx.V3(0, 0, -1),
		Color:  mathx.V3(0.03, 0.04, 0.06),
		Depth:  BackgroundZ + 2,
		Source: SourceBackground,
	}
}

func (s Scene) intersectFan(cam Camera, ray Ray, bladeAngle float64) (Hit, bool) {
	if math.Abs(ray.Direction.Z) < 1e-9 {
		return Hit{}, false
	}
	t := (FanZ - ray.Origin.Z) / ray.Direction.Z
	if t <= 1e-5 {
		return Hit{}, false
	}
	point := ray.Origin.Add(ray.Direction.Mul(t))
	radius := math.Hypot(point.X, point.Y)
	if radius > s.Outer {
		return Hit{}, false
	}
	if radius > s.Hub && !s.inBlade(point, bladeAngle) {
		return Hit{}, false
	}

	return Hit{
		Point:  point,
		Normal: mathx.V3(0, 0, -1),
		Color:  s.fanColor(point, bladeAngle),
		Depth:  cam.ViewDepth(point),
		Source: SourceFan,
	}, true
}

func (s Scene) inBlade(point mathx.Vec3, bladeAngle float64) bool {
	radius := math.Hypot(point.X, point.Y)
	if radius < s.Hub || radius > s.Outer {
		return false
	}
	angle := math.Atan2(point.Y, point.X) - bladeAngle
	sector := 2 * math.Pi / float64(s.BladeCount)
	for i := 0; i < s.BladeCount; i++ {
		delta := mathx.WrapAngle(angle - float64(i)*sector)
		if math.Abs(delta) <= s.HalfAngle {
			return true
		}
	}
	return false
}

func (s Scene) fanColor(point mathx.Vec3, bladeAngle float64) mathx.Vec3 {
	radius := math.Hypot(point.X, point.Y)
	angle := math.Atan2(point.Y, point.X) - bladeAngle
	sector := 2 * math.Pi / float64(s.BladeCount)
	edge := 1.0
	for i := 0; i < s.BladeCount; i++ {
		delta := math.Abs(mathx.WrapAngle(angle - float64(i)*sector))
		edge = math.Min(edge, math.Abs(s.HalfAngle-delta)/s.HalfAngle)
	}
	rim := mathx.Smoothstep(0.03, 0.16, edge)
	gradient := mathx.Clamp((radius-s.Hub)/(s.Outer-s.Hub), 0, 1)
	base := mathx.V3(0.96, 0.47, 0.12)
	tip := mathx.V3(1.0, 0.82, 0.26)
	color := base.Lerp(tip, gradient)
	return color.Mul(1 - 0.55*rim)
}

func (s Scene) intersectBackground(cam Camera, ray Ray) (Hit, bool) {
	if math.Abs(ray.Direction.Z) < 1e-9 {
		return Hit{}, false
	}
	t := (BackgroundZ - ray.Origin.Z) / ray.Direction.Z
	if t <= 1e-5 {
		return Hit{}, false
	}
	point := ray.Origin.Add(ray.Direction.Mul(t))
	return Hit{
		Point:  point,
		Normal: mathx.V3(0, 0, -1),
		Color:  s.backgroundColor(point),
		Depth:  cam.ViewDepth(point),
		Source: SourceBackground,
	}, true
}

func (s Scene) backgroundColor(point mathx.Vec3) mathx.Vec3 {
	const scale = 0.28
	ix := int(math.Floor(point.X / scale))
	iy := int(math.Floor(point.Y / scale))
	a := mathx.V3(0.075, 0.20, 0.23)
	b := mathx.V3(0.12, 0.34, 0.38)
	if (ix+iy)&1 != 0 {
		a, b = b, a
	}
	gridX := math.Abs((point.X/scale)-float64(ix)-0.5) * 2
	gridY := math.Abs((point.Y/scale)-float64(iy)-0.5) * 2
	grid := mathx.Smoothstep(0.92, 0.99, math.Max(gridX, gridY))
	return a.Lerp(b, 0.30).Add(mathx.V3(0.07, 0.12, 0.13).Mul(grid))
}
