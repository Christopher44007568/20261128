package ssr

import "math"

type Material struct {
	Name         string
	Albedo       Vec3
	Roughness    float64
	Metalness    float64
	Reflectivity float64
	Emission     Vec3
}

type Hit struct {
	T        float64
	Point    Vec3
	Normal   Vec3
	ObjectID int
	Material *Material
}

type Primitive interface {
	Intersect(origin, dir Vec3) (t, u, v float64, normal Vec3, ok bool)
	ID() int
	Material() *Material
}

// Plane is an infinite axis-aligned y=height plane, used as the mirror floor.
type Plane struct {
	Height float64
	Mat    *Material
	Oid    int
}

func (p Plane) ID() int             { return p.Oid }
func (p Plane) Material() *Material { return p.Mat }
func (p Plane) Intersect(o, d Vec3) (float64, float64, float64, Vec3, bool) {
	if math.Abs(d.Y) < 1e-9 {
		return 0, 0, 0, Vec3{}, false
	}
	t := (p.Height - o.Y) / d.Y
	if t <= 1e-4 {
		return 0, 0, 0, Vec3{}, false
	}
	hit := o.Add(d.Scale(t))
	return t, hit.X, hit.Z, Vec3{0, 1, 0}, true
}

// Sphere is a ray-traced sphere primitive.
type Sphere struct {
	Center Vec3
	Radius float64
	Mat    *Material
	Oid    int
}

func (s Sphere) ID() int             { return s.Oid }
func (s Sphere) Material() *Material { return s.Mat }
func (s Sphere) Intersect(o, d Vec3) (float64, float64, float64, Vec3, bool) {
	oc := o.Sub(s.Center)
	b := oc.Dot(d)
	c := oc.Dot(oc) - s.Radius*s.Radius
	disc := b*b - c
	if disc < 0 {
		return 0, 0, 0, Vec3{}, false
	}
	sq := math.Sqrt(disc)
	t := -b - sq
	if t <= 1e-4 {
		t = -b + sq
	}
	if t <= 1e-4 {
		return 0, 0, 0, Vec3{}, false
	}
	hit := o.Add(d.Scale(t))
	n := hit.Sub(s.Center).Scale(1 / s.Radius)
	return t, n.X, n.Y, n, true
}

// Box is an axis-aligned box centered at Center with full dimensions Size.
type Box struct {
	Center Vec3
	Size   Vec3
	Mat    *Material
	Oid    int
}

func (b Box) ID() int             { return b.Oid }
func (b Box) Material() *Material { return b.Mat }
func (b Box) Intersect(o, d Vec3) (float64, float64, float64, Vec3, bool) {
	min := b.Center.Sub(b.Size.Scale(0.5))
	max := b.Center.Add(b.Size.Scale(0.5))
	tmin, tmax := 1e-6, math.MaxFloat64
	hitAxis, hitSign := 0, 1.0
	origin := [3]float64{o.X, o.Y, o.Z}
	dir := [3]float64{d.X, d.Y, d.Z}
	lo := [3]float64{min.X, min.Y, min.Z}
	hi := [3]float64{max.X, max.Y, max.Z}
	for i := 0; i < 3; i++ {
		if math.Abs(dir[i]) < 1e-12 {
			if origin[i] < lo[i] || origin[i] > hi[i] {
				return 0, 0, 0, Vec3{}, false
			}
			continue
		}
		t1 := (lo[i] - origin[i]) / dir[i]
		t2 := (hi[i] - origin[i]) / dir[i]
		sign := -1.0
		if t1 > t2 {
			t1, t2 = t2, t1
			sign = 1.0
		}
		if t1 > tmin {
			tmin = t1
			hitAxis = i
			hitSign = sign
		}
		if t2 < tmax {
			tmax = t2
		}
		if tmin > tmax {
			return 0, 0, 0, Vec3{}, false
		}
	}
	if tmin <= 1e-4 {
		return 0, 0, 0, Vec3{}, false
	}
	var n Vec3
	switch hitAxis {
	case 0:
		n = Vec3{hitSign, 0, 0}
	case 1:
		n = Vec3{0, hitSign, 0}
	default:
		n = Vec3{0, 0, hitSign}
	}
	return tmin, 0, 0, n, true
}

type Scene struct {
	Pris []Primitive
}

func (s *Scene) Trace(o, d Vec3) (Hit, bool) {
	best := Hit{T: math.MaxFloat64}
	found := false
	for _, pr := range s.Pris {
		t, _, _, n, ok := pr.Intersect(o, d)
		if ok && t < best.T {
			best.T = t
			best.Point = o.Add(d.Scale(t))
			best.Normal = n
			best.ObjectID = pr.ID()
			best.Material = pr.Material()
			found = true
		}
	}
	return best, found
}
