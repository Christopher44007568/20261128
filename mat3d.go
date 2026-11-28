package main

import "math"

// Vec3 is a 3-component float64 vector.
type Vec3 struct{ X, Y, Z float64 }

func (v Vec3) Add(o Vec3) Vec3      { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }
func (v Vec3) Sub(o Vec3) Vec3      { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }
func (v Vec3) Dot(o Vec3) float64   { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		v.Y*o.Z - v.Z*o.Y,
		v.Z*o.X - v.X*o.Z,
		v.X*o.Y - v.Y*o.X,
	}
}

func (v Vec3) Len() float64  { return math.Sqrt(v.Dot(v)) }
func (v Vec3) Len2() float64 { return v.Dot(v) }

func (v Vec3) Normalize() Vec3 {
	n := v.Len()
	if n < 1e-12 {
		return Vec3{}
	}
	return v.Scale(1 / n)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func clamp01(x float64) float64 { return clamp(x, 0, 1) }

func smoothstep(t float64) float64 {
	t = clamp01(t)
	return t * t * (3 - 2*t)
}

// Mat4 is a column-major 4x4 matrix (index [col][row]).
type Mat4 [16]float64

func (m Mat4) At(row, col int) float64 { return m[col*4+row] }

func identity() Mat4 {
	var m Mat4
	m[0], m[5], m[10], m[15] = 1, 1, 1, 1
	return m
}

// mul returns a*b (column-major, matching OpenGL conventions).
func mul(a, b Mat4) Mat4 {
	var out Mat4
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			s := 0.0
			for k := 0; k < 4; k++ {
				s += a.At(r, k) * b.At(k, c)
			}
			out[c*4+r] = s
		}
	}
	return out
}

// transformPoint applies m to a point with w=1 and returns the perspective divide.
func (m Mat4) transformPoint(v Vec3) Vec3 {
	x, y, z := v.X, v.Y, v.Z
	w := m.At(3, 0)*x + m.At(3, 1)*y + m.At(3, 2)*z + m.At(3, 3)
	return Vec3{
		(m.At(0, 0)*x + m.At(0, 1)*y + m.At(0, 2)*z + m.At(0, 3)) / w,
		(m.At(1, 0)*x + m.At(1, 1)*y + m.At(1, 2)*z + m.At(1, 3)) / w,
		(m.At(2, 0)*x + m.At(2, 1)*y + m.At(2, 2)*z + m.At(2, 3)) / w,
	}
}

// lookAt builds a view matrix with world-space up.
func lookAt(eye, center, up Vec3) Mat4 {
	f := center.Sub(eye).Normalize()
	s := f.Cross(up).Normalize()
	u := s.Cross(f)
	var m Mat4
	m[0], m[4], m[8] = s.X, s.Y, s.Z
	m[1], m[5], m[9] = u.X, u.Y, u.Z
	m[2], m[6], m[10] = -f.X, -f.Y, -f.Z
	m[12] = -s.Dot(eye)
	m[13] = -u.Dot(eye)
	m[14] = f.Dot(eye)
	m[15] = 1
	return m
}

// perspective builds a perspective projection with depth mapped to [0,1].
func perspective(fovy, aspect, near, far float64) Mat4 {
	f := 1 / math.Tan(fovy/2)
	var m Mat4
	m[0] = f / aspect
	m[5] = f
	m[10] = far / (near - far)
	m[11] = -1
	m[14] = (near * far) / (near - far)
	return m
}

// ortho builds an orthographic projection with x,y in [-1,1] and z in [0,1].
func ortho(left, right, bottom, top, near, far float64) Mat4 {
	var m Mat4
	m[0] = 2 / (right - left)
	m[5] = 2 / (top - bottom)
	m[10] = 1 / (far - near)
	m[12] = -(right + left) / (right - left)
	m[13] = -(top + bottom) / (top - bottom)
	m[14] = -near / (far - near)
	m[15] = 1
	return m
}

// frustumCorners returns the 8 world-space corners of a perspective sub-frustum.
// Corner order: 0-3 near plane (bottom-left,bottom-right,top-right,top-left),
// 4-7 far plane in the same order.
func frustumCorners(eye, forward, up, right Vec3, fovy, aspect, n, f float64) [8]Vec3 {
	tanHalf := math.Tan(fovy / 2)
	nh := tanHalf * n
	nw := nh * aspect
	fh := tanHalf * f
	fw := fh * aspect
	nCenter := eye.Add(forward.Scale(n))
	fCenter := eye.Add(forward.Scale(f))
	return [8]Vec3{
		nCenter.Sub(right.Scale(nw)).Sub(up.Scale(nh)),
		nCenter.Add(right.Scale(nw)).Sub(up.Scale(nh)),
		nCenter.Add(right.Scale(nw)).Add(up.Scale(nh)),
		nCenter.Sub(right.Scale(nw)).Add(up.Scale(nh)),
		fCenter.Sub(right.Scale(fw)).Sub(up.Scale(fh)),
		fCenter.Add(right.Scale(fw)).Sub(up.Scale(fh)),
		fCenter.Add(right.Scale(fw)).Add(up.Scale(fh)),
		fCenter.Sub(right.Scale(fw)).Add(up.Scale(fh)),
	}
}
