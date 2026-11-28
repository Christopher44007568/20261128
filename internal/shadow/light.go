package shadow

import (
	"math"

	"shadowbias/internal/m3"
)

type Light struct {
	TowardLight m3.Vec
	Color       m3.Vec
	Intensity   float64
}

func NewLight(towardLight m3.Vec) Light {
	return Light{
		TowardLight: towardLight.Normalize(),
		Color:       m3.V(.95, .97, 1.0),
		Intensity:   1.05,
	}
}

type lightBasis struct {
	dir, u, v m3.Vec
}

func (l Light) basis() lightBasis {
	dir := l.TowardLight.Mul(-1)
	up := m3.V(0, 1, 0)
	if math.Abs(dir.Dot(up)) > 0.96 {
		up = m3.V(0, 0, 1)
	}
	u := dir.Cross(up).Normalize()
	v := u.Cross(dir).Normalize()
	return lightBasis{dir: dir, u: u, v: v}
}
