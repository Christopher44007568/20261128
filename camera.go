package main

import "math"

type Camera struct {
	Position          Vec3
	Target            Vec3
	Up                Vec3
	VerticalFOVDegree float64
	Aspect            float64
}

// Ray maps normalized screen coordinates in [-1, 1] to a camera ray.
func (camera Camera) Ray(screenX, screenY float64) Ray {
	forward := camera.Target.Sub(camera.Position).Normalize()
	up := camera.Up
	if up.Length() < 1e-9 {
		up = Vec3{0, 1, 0}
	}
	right := forward.Cross(up).Normalize()
	trueUp := right.Cross(forward).Normalize()
	halfHeight := math.Tan(camera.VerticalFOVDegree * math.Pi / 360)
	aspect := camera.Aspect
	if aspect <= 0 {
		aspect = 1
	}
	direction := forward.
		Add(right.Scale(screenX * halfHeight * aspect)).
		Add(trueUp.Scale(screenY * halfHeight))
	return NewRay(camera.Position, direction)
}

func filmicToneMap(color Vec3, exposure float64) Vec3 {
	mapped := color.Scale(exposure).EnsurePositive(0)
	mapped = Vec3{
		X: acesChannel(mapped.X),
		Y: acesChannel(mapped.Y),
		Z: acesChannel(mapped.Z),
	}
	return Vec3{
		X: math.Pow(clamp(mapped.X, 0, 1), 1/2.2),
		Y: math.Pow(clamp(mapped.Y, 0, 1), 1/2.2),
		Z: math.Pow(clamp(mapped.Z, 0, 1), 1/2.2),
	}
}

func acesChannel(value float64) float64 {
	return (value * (2.51*value + 0.03)) /
		(value*(2.43*value+0.59) + 0.14)
}
