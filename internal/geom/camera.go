package geom

import "math"

// Camera is a pinhole camera with a vertical field of view in radians.
type Camera struct {
	Eye    Vec3
	LookAt Vec3
	Up     Vec3
	FOVY   float64
	Aspect float64
	Near   float64
	Far    float64
}

// Frustum returns the six inward-facing clipping planes for this camera.
func (c Camera) Frustum() Frustum {
	forward := c.LookAt.Sub(c.Eye).Normalize()
	right := forward.Cross(c.Up).Normalize()
	up := right.Cross(forward).Normalize()

	halfHeight := math.Tan(c.FOVY*0.5) * c.Near
	halfWidth := halfHeight * c.Aspect

	nc := c.Eye.Add(forward.Scale(c.Near))
	fc := c.Eye.Add(forward.Scale(c.Far))

	planes := [6]Plane{
		// Near: inward normal points toward the camera along +forward.
		planeFromNormalPoint(forward, nc),
		// Far: inward normal points away from the camera.
		planeFromNormalPoint(forward.Scale(-1), fc),
		// Left: inward normal points right.
		planeFromNormalPoint(forward.Scale(halfWidth).Add(right).Normalize(), nc),
		// Right: inward normal points left.
		planeFromNormalPoint(forward.Scale(halfWidth).Sub(right).Normalize(), nc),
		// Bottom: inward normal points up.
		planeFromNormalPoint(forward.Scale(halfHeight).Add(up).Normalize(), nc),
		// Top: inward normal points down.
		planeFromNormalPoint(forward.Scale(halfHeight).Sub(up).Normalize(), nc),
	}

	return Frustum{Planes: planes, Camera: c}
}

func planeFromNormalPoint(normal Vec3, point Vec3) Plane {
	return Plane{N: normal.Normalize(), D: -normal.Normalize().Dot(point)}
}

// Frustum holds the six clipping planes in a fixed order:
// near, far, left, right, bottom, top.
type Frustum struct {
	Planes [6]Plane
	Camera Camera
}
