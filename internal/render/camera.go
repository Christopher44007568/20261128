package render

import "math"

type Camera struct {
	Position V3
	Target   V3
	Up       V3
	FovY     float64
}

func (c Camera) Ray(u, v float64) Ray {
	forward := c.Target.Sub(c.Position).Normalize()
	right := forward.Cross(c.Up).Normalize()
	up := right.Cross(forward)
	scale := math.Tan(c.FovY * 0.5)
	dir := forward.Add(right.Mul((2*u - 1) * scale)).Add(up.Mul((1 - 2*v) * scale))
	return Ray{Origin: c.Position, Dir: dir.Normalize()}
}
