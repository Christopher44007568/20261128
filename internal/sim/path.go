package sim

import "math"

import "frustumdiag/internal/geom"

// CameraAt returns the camera for frame t of frames. The camera drives a
// serpentine curve with a gentle vertical bob and a yaw that follows the
// tangent, so boundary boxes alternate between entering and leaving each
// side plane.
func CameraAt(t, frames int, p Params) geom.Camera {
	u := float64(t) / float64(frames-1)
	z := 4 - u*96
	x := 6 * math.Sin(u*2*math.Pi*1.5)
	y := 2.2 + 0.8*math.Sin(u*2*math.Pi*3)

	eye := geom.V(x, y, z)

	// Analytic path tangent d(eye)/du; well defined at both endpoints and
	// keeps the final frame from collapsing the view direction.
	dx := 6 * 2 * math.Pi * 1.5 * math.Cos(u*2*math.Pi*1.5)
	dy := 0.8 * 2 * math.Pi * 3 * math.Cos(u*2*math.Pi*3)
	dz := -96.0
	tangent := geom.V(dx, dy, dz).Normalize()
	lookAt := eye.Add(tangent)

	return geom.Camera{
		Eye:    eye,
		LookAt: lookAt,
		Up:     geom.V(0, 1, 0),
		FOVY:   p.FOVY,
		Aspect: p.Aspect,
		Near:   p.Near,
		Far:    p.Far,
	}
}

// PathPoint is one sampled camera position for the continuity chart.
type PathPoint struct {
	Frame int
	Eye   geom.Vec3
}

// CameraPath samples every camera position used by the run.
func CameraPath(frames int, p Params) []PathPoint {
	points := make([]PathPoint, frames)
	for t := 0; t < frames; t++ {
		points[t] = PathPoint{Frame: t, Eye: CameraAt(t, frames, p).Eye}
	}
	return points
}
