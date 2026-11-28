package render

import (
	"math"

	"weathering/internal/math32"
)

// Camera is a simple pinhole camera looking at Target from Position.
type Camera struct {
	Position math32.Vec3
	Target   math32.Vec3
	Up       math32.Vec3
	FovY     float32 // radians
}

type basis struct {
	origin math32.Vec3
	right  math32.Vec3
	up     math32.Vec3
	dir    math32.Vec3
	f      float32
	aspect float32
}

func (c Camera) basis(aspect float32) basis {
	dir := math32.Normalize(math32.Sub(c.Target, c.Position))
	right := math32.Normalize(math32.Cross(dir, c.Up))
	up := math32.Cross(right, dir)
	f := float32(1 / math.Tan(float64(c.FovY)/2))
	return basis{
		origin: c.Position,
		// Camera-space unit steps; the projection divides by depth and f.
		right:  right,
		up:     up,
		dir:    dir,
		f:      f,
		aspect: aspect,
	}
}

// view transforms a world point into camera space (right, up, -forward).
func (b basis) view(p math32.Vec3) (x, y, depth float32) {
	rel := math32.Sub(p, b.origin)
	return math32.Dot(rel, b.right), math32.Dot(rel, b.up), math32.Dot(rel, b.dir)
}
