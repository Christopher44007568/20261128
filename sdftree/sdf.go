package main

import "math"

// Segment is a tapered branch piece: a round cone (capsule with
// per-end radii) from A to B.
type Segment struct {
	A, B   Vec3
	R0, R1 float64
}

func glslSign(x float64) float64 {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

// sdRoundCone is the exact signed distance to a round cone
// (Inigo Quilez's formulation). Exactness matters: sphere tracing
// relies on the returned value never exceeding the true distance,
// which is what keeps thin twigs from being stepped over.
func sdRoundCone(p, a, b Vec3, r1, r2 float64) float64 {
	ba := b.Sub(a)
	l2 := ba.Dot(ba)
	rr := r1 - r2
	a2 := l2 - rr*rr
	il2 := 1.0 / l2

	pa := p.Sub(a)
	y := pa.Dot(ba)
	z := y - l2
	d := pa.Mul(l2).Sub(ba.Mul(y))
	x2 := d.Dot(d)
	y2 := y * y * l2
	z2 := z * z * l2

	k := glslSign(rr) * rr * rr * x2
	if glslSign(z)*a2*z2 > k {
		return math.Sqrt(x2+z2)*il2 - r2
	}
	if glslSign(y)*a2*y2 < k {
		return math.Sqrt(x2+y2)*il2 - r1
	}
	return (math.Sqrt(x2*a2*il2)+y*rr)*il2 - r1
}

func (s Segment) Dist(p Vec3) float64 {
	return sdRoundCone(p, s.A, s.B, s.R0, s.R1)
}
