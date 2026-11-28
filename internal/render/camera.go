package render

import (
	"math"

	"shadowbias/internal/m3"
)

type Camera struct {
	Position m3.Vec
	Target   m3.Vec
	Up       m3.Vec
	FOVY     float64
	Width    int
	Height   int
}

func (c Camera) Ray(x, y int) m3.Ray {
	forward := c.Target.Sub(c.Position).Normalize()
	right := forward.Cross(c.Up).Normalize()
	up := right.Cross(forward).Normalize()
	aspect := float64(c.Width) / float64(c.Height)
	tanHalf := math.Tan(c.FOVY * math.Pi / 360)
	nx := (float64(x)+0.5)/float64(c.Width)*2 - 1
	ny := 1 - (float64(y)+0.5)/float64(c.Height)*2
	dir := forward.Add(right.Mul(nx * aspect * tanHalf)).Add(up.Mul(ny * tanHalf)).Normalize()
	return m3.Ray{Origin: c.Position, Dir: dir}
}
