package scene

import (
	"math"

	"taa/internal/mathutil"
)

const MovingFrames = 24

func DemoTimeline(frame int) Scene {
	if frame < 0 {
		frame = 0
	}
	yaw := 0.24
	objectX := 2.4
	if frame < MovingFrames {
		t := float64(frame) / float64(MovingFrames-1)
		yaw = mathutil.Lerp(-0.24, 0.24, t)
		objectX = mathutil.Lerp(-2.5, 2.4, t)
	}

	position := mathutil.V3(0, 1.65, 7.0)
	forward := mathutil.V3(math.Sin(yaw), -0.09, -math.Cos(yaw)).Normalize()
	camera := NewCamera(position, position.Add(forward), 54, 16.0/9.0)

	dynamic := Sphere{
		Center: mathutil.V3(objectX, 0.72, 0.25),
		Radius: 0.72,
		Material: Material{
			Albedo:    mathutil.V3(0.95, 0.28, 0.055),
			Pattern:   Solid,
			Specular:  0.30,
			Shininess: 48,
		},
	}
	staticLeft := Sphere{
		Center: mathutil.V3(-3.05, 0.92, -1.55),
		Radius: 0.92,
		Material: Material{
			Albedo:    mathutil.V3(0.025, 0.42, 0.52),
			Pattern:   Solid,
			Specular:  0.22,
			Shininess: 36,
		},
	}
	staticRight := Sphere{
		Center: mathutil.V3(3.15, 1.12, -2.35),
		Radius: 1.12,
		Material: Material{
			Albedo:    mathutil.V3(0.38, 0.08, 0.58),
			Pattern:   Solid,
			Specular:  0.18,
			Shininess: 28,
		},
	}

	groundMaterial := Material{
		Albedo:       mathutil.V3(0.075, 0.09, 0.115),
		Albedo2:      mathutil.V3(0.48, 0.50, 0.53),
		Pattern:      CheckerXZ,
		CheckerScale: 0.75,
		Specular:     0.06,
		Shininess:    24,
	}
	wallMaterial := Material{
		Albedo:       mathutil.V3(0.055, 0.075, 0.11),
		Albedo2:      mathutil.V3(0.19, 0.25, 0.36),
		Pattern:      CheckerXY,
		CheckerScale: 0.92,
		Specular:     0.03,
		Shininess:    16,
	}

	return Scene{
		Camera:  camera,
		Spheres: []Sphere{dynamic, staticLeft, staticRight},
		Planes: []Plane{
			{Point: mathutil.V3(0, 0, 0), Normal: mathutil.V3(0, 1, 0), Material: groundMaterial},
			{Point: mathutil.V3(0, 0, -5.2), Normal: mathutil.V3(0, 0, 1), Material: wallMaterial},
		},
		SunDir:  mathutil.V3(-0.42, 0.83, 0.36).Normalize(),
		SkyLow:  mathutil.V3(0.40, 0.52, 0.68),
		SkyHigh: mathutil.V3(0.012, 0.035, 0.095),
	}
}
