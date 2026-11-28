package ssr

// CameraPath is the sequence used for the camera-motion study. The camera
// strafes around the front of the scene so reflectors repeatedly leave and
// re-enter the screen, exercising the off-screen fallback path.
type CamPoint struct {
	Eye    Vec3
	Target Vec3
	Label  string
}

func DefaultCameraPath() []CamPoint {
	pts := make([]CamPoint, 0, 8)
	for k := 0; k < 8; k++ {
		a := -1.0 + 2.0*float64(k)/7.0 // -1 .. 1
		eye := Vec3{5.2 * a, 3.1, 6.4 - 0.8*mathAbs(a)}
		pts = append(pts, CamPoint{
			Eye:    eye,
			Target: Vec3{0, 1.1, -2.4},
			Label:  "F" + itoa(k),
		})
	}
	return pts
}

func HeroCamera() CamPoint {
	return CamPoint{
		Eye:    Vec3{0, 3.1, 6.4},
		Target: Vec3{0, 1.1, -2.4},
		Label:  "HERO",
	}
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
