package geom

import "math"

type Bounds struct {
	Min Vec3
	Max Vec3
}

type Sphere struct {
	Center Vec3
	Radius float64
}

type Contact struct {
	Center Vec3
	Radius float64
	Count  int
}

type Mesh struct {
	Name     string
	Vertices []Vec3
	Normals  []Vec3
	Indices  []int
	Bounds   Bounds
	Sphere   Sphere
	Contact  Contact
}

func (m *Mesh) VertexCount() int {
	return len(m.Vertices)
}

func (m *Mesh) TriangleCount() int {
	return len(m.Indices) / 3
}

func (m *Mesh) Finalize() {
	m.recomputeNormals()
	m.Bounds = BoundsOf(m.Vertices)
	m.Sphere = BoundingSphere(m.Vertices)
	m.Contact = GroundContact(m.Vertices)
}

func (m *Mesh) recomputeNormals() {
	m.Normals = make([]Vec3, len(m.Vertices))
	for i := 0; i+2 < len(m.Indices); i += 3 {
		a := m.Vertices[m.Indices[i]]
		b := m.Vertices[m.Indices[i+1]]
		c := m.Vertices[m.Indices[i+2]]
		n := b.Sub(a).Cross(c.Sub(a))
		m.Normals[m.Indices[i]] = m.Normals[m.Indices[i]].Add(n)
		m.Normals[m.Indices[i+1]] = m.Normals[m.Indices[i+1]].Add(n)
		m.Normals[m.Indices[i+2]] = m.Normals[m.Indices[i+2]].Add(n)
	}
	for i := range m.Normals {
		m.Normals[i] = m.Normals[i].Normalize()
	}
}

func (m *Mesh) Translate(delta Vec3) {
	for i := range m.Vertices {
		m.Vertices[i] = m.Vertices[i].Add(delta)
	}
	m.Bounds.Min = m.Bounds.Min.Add(delta)
	m.Bounds.Max = m.Bounds.Max.Add(delta)
	m.Sphere.Center = m.Sphere.Center.Add(delta)
	m.Contact.Center = m.Contact.Center.Add(delta)
}

func BoundsOf(points []Vec3) Bounds {
	if len(points) == 0 {
		return Bounds{}
	}
	min, max := points[0], points[0]
	for _, p := range points[1:] {
		if p.X < min.X {
			min.X = p.X
		}
		if p.Y < min.Y {
			min.Y = p.Y
		}
		if p.Z < min.Z {
			min.Z = p.Z
		}
		if p.X > max.X {
			max.X = p.X
		}
		if p.Y > max.Y {
			max.Y = p.Y
		}
		if p.Z > max.Z {
			max.Z = p.Z
		}
	}
	return Bounds{Min: min, Max: max}
}

func BoundingSphere(points []Vec3) Sphere {
	if len(points) == 0 {
		return Sphere{}
	}
	p0 := points[0]
	a := p0
	for _, p := range points {
		if p.Distance(p0) > a.Distance(p0) {
			a = p
		}
	}
	b := points[0]
	for _, p := range points {
		if p.Distance(a) > b.Distance(a) {
			b = p
		}
	}
	center := a.Lerp(b, 0.5)
	radius := a.Distance(b) * 0.5
	for _, p := range points {
		d := p.Distance(center)
		if d <= radius {
			continue
		}
		newRadius := (radius + d) * 0.5
		center = center.Add(p.Sub(center).Mul((newRadius - radius) / d))
		radius = newRadius
	}
	return Sphere{Center: center, Radius: radius}
}

func GroundContact(points []Vec3) Contact {
	if len(points) == 0 {
		return Contact{}
	}
	minY := math.Inf(1)
	for _, p := range points {
		if p.Y < minY {
			minY = p.Y
		}
	}
	eps := math.Max(1e-5, 0.012)
	var sum Vec3
	n := 0
	for _, p := range points {
		if p.Y <= minY+eps {
			sum = sum.Add(p)
			n++
		}
	}
	if n == 0 {
		return Contact{Center: V3(0, minY, 0)}
	}
	center := sum.Div(float64(n))
	radius := 0.0
	for _, p := range points {
		if p.Y <= minY+eps {
			d := math.Hypot(p.X-center.X, p.Z-center.Z)
			if d > radius {
				radius = d
			}
		}
	}
	return Contact{
		Center: V3(center.X, minY, center.Z),
		Radius: radius,
		Count:  n,
	}
}

func AnchorToGround(m *Mesh) Vec3 {
	c := GroundContact(m.Vertices)
	delta := V3(-c.Center.X, -c.Center.Y, -c.Center.Z)
	m.Translate(delta)
	m.Contact = GroundContact(m.Vertices)
	m.Contact.Center = V3(0, 0, 0)
	return delta
}

func MergeSpheres(spheres []Sphere) Sphere {
	if len(spheres) == 0 {
		return Sphere{}
	}
	center := spheres[0].Center
	for _, s := range spheres[1:] {
		center = center.Add(s.Center)
	}
	center = center.Div(float64(len(spheres)))
	radius := 0.0
	for _, s := range spheres {
		r := center.Distance(s.Center) + s.Radius
		if r > radius {
			radius = r
		}
	}
	return Sphere{Center: center, Radius: radius}
}

func TriangleNormal(a, b, c Vec3) Vec3 {
	return b.Sub(a).Cross(c.Sub(a)).Normalize()
}
