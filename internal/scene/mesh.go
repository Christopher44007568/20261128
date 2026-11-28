package scene

import (
	"math"

	"shadowbias/internal/m3"
)

type Material struct {
	Albedo        m3.Vec
	Checker       bool
	CheckerScale  float64
	CheckerAlbedo m3.Vec
}

type Vertex struct {
	P m3.Vec
	N m3.Vec
}

type Triangle struct {
	A, B, C  Vertex
	Material Material
	Object   int
}

func (t Triangle) Normal() m3.Vec {
	return t.B.P.Sub(t.A.P).Cross(t.C.P.Sub(t.A.P)).Normalize()
}

type Mesh struct {
	Triangles []Triangle
}

type Hit struct {
	T       float64
	U, V, W float64
	Index   int
	P, N    m3.Vec
}

func (m *Mesh) Intersect(r m3.Ray) (Hit, bool) {
	best := Hit{T: 1e30}
	found := false
	for i := range m.Triangles {
		t := &m.Triangles[i]
		d, u, v, ok := r.IntersectTriangle(t.A.P, t.B.P, t.C.P)
		if !ok || d >= best.T {
			continue
		}
		w := 1 - u - v
		n := m3.Vec{
			X: t.A.N.X*w + t.B.N.X*u + t.C.N.X*v,
			Y: t.A.N.Y*w + t.B.N.Y*u + t.C.N.Y*v,
			Z: t.A.N.Z*w + t.B.N.Z*u + t.C.N.Z*v,
		}
		if n.Len2() < 1e-16 {
			n = t.Normal()
		}
		n = n.Normalize()
		if n.Dot(r.Dir) > 0 {
			n = n.Mul(-1)
		}
		best = Hit{
			T: d, U: u, V: v, W: w, Index: i,
			P: r.At(d), N: n,
		}
		found = true
	}
	return best, found
}

func (m *Mesh) Append(tris ...Triangle) {
	m.Triangles = append(m.Triangles, tris...)
}

func (m *Mesh) AddQuad(a, b, c, d, n m3.Vec, mat Material, object int) {
	va := Vertex{P: a, N: n}
	vb := Vertex{P: b, N: n}
	vc := Vertex{P: c, N: n}
	vd := Vertex{P: d, N: n}
	m.Append(
		Triangle{A: va, B: vb, C: vc, Material: mat, Object: object},
		Triangle{A: va, B: vc, C: vd, Material: mat, Object: object},
	)
}

func (m *Mesh) AddBox(center, size m3.Vec, mat Material, object int) {
	h := size.Mul(0.5)
	x0, x1 := center.X-h.X, center.X+h.X
	y0, y1 := center.Y-h.Y, center.Y+h.Y
	z0, z1 := center.Z-h.Z, center.Z+h.Z

	m.AddQuad(m3.V(x0, y0, z1), m3.V(x1, y0, z1), m3.V(x1, y1, z1), m3.V(x0, y1, z1), m3.V(0, 0, 1), mat, object)
	m.AddQuad(m3.V(x1, y0, z0), m3.V(x0, y0, z0), m3.V(x0, y1, z0), m3.V(x1, y1, z0), m3.V(0, 0, -1), mat, object)
	m.AddQuad(m3.V(x0, y0, z0), m3.V(x1, y0, z0), m3.V(x1, y0, z1), m3.V(x0, y0, z1), m3.V(0, -1, 0), mat, object)
	m.AddQuad(m3.V(x0, y1, z1), m3.V(x1, y1, z1), m3.V(x1, y1, z0), m3.V(x0, y1, z0), m3.V(0, 1, 0), mat, object)
	m.AddQuad(m3.V(x1, y0, z1), m3.V(x1, y0, z0), m3.V(x1, y1, z0), m3.V(x1, y1, z1), m3.V(1, 0, 0), mat, object)
	m.AddQuad(m3.V(x0, y0, z0), m3.V(x0, y0, z1), m3.V(x0, y1, z1), m3.V(x0, y1, z0), m3.V(-1, 0, 0), mat, object)
}

func (m *Mesh) AddSphere(center m3.Vec, radius float64, rings, segments int, mat Material, object int) {
	for i := 0; i < rings; i++ {
		th0 := float64(i) * 3.141592653589793 / float64(rings)
		th1 := float64(i+1) * 3.141592653589793 / float64(rings)
		for j := 0; j < segments; j++ {
			ph0 := float64(j) * 2 * 3.141592653589793 / float64(segments)
			ph1 := float64(j+1) * 2 * 3.141592653589793 / float64(segments)
			verts := [4]Vertex{
				sphereVertex(center, radius, th0, ph0),
				sphereVertex(center, radius, th1, ph0),
				sphereVertex(center, radius, th1, ph1),
				sphereVertex(center, radius, th0, ph1),
			}
			m.Append(
				Triangle{A: verts[0], B: verts[1], C: verts[2], Material: mat, Object: object},
				Triangle{A: verts[0], B: verts[2], C: verts[3], Material: mat, Object: object},
			)
		}
	}
}

func sphereVertex(center m3.Vec, radius, theta, phi float64) Vertex {
	st, ct := sinCos(theta)
	sp, cp := sinCos(phi)
	n := m3.V(sp*st, ct, cp*st)
	return Vertex{P: center.Add(n.Mul(radius)), N: n}
}

func sinCos(a float64) (float64, float64) {
	return math.Sin(a), math.Cos(a)
}
