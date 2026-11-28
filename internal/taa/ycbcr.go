package taa

import "taa/internal/mathutil"

type YCoCg struct {
	Y, Co, Cg float64
}

func toYCoCg(c mathutil.Vec3) YCoCg {
	return YCoCg{
		Y:  0.25*c.X + 0.5*c.Y + 0.25*c.Z,
		Co: 0.5*c.X - 0.5*c.Z,
		Cg: -0.25*c.X + 0.5*c.Y - 0.25*c.Z,
	}
}

func (c YCoCg) Vec3() mathutil.Vec3 {
	return mathutil.Vec3{
		X: c.Y + c.Co - c.Cg,
		Y: c.Y + c.Cg,
		Z: c.Y - c.Co - c.Cg,
	}
}

func (c YCoCg) clamp(lo, hi YCoCg) YCoCg {
	return YCoCg{
		Y:  mathutil.Clamp(c.Y, lo.Y, hi.Y),
		Co: mathutil.Clamp(c.Co, lo.Co, hi.Co),
		Cg: mathutil.Clamp(c.Cg, lo.Cg, hi.Cg),
	}
}
