package main

import "math"

const eps = 1e-6

type Ray struct {
	Origin Vec3
	Dir    Vec3
}

func (r Ray) At(t float64) Vec3 {
	return r.Origin.Add(r.Dir.Scale(t))
}

type Camera struct {
	Position    Vec3
	Target      Vec3
	Up          Vec3
	VerticalFOV float64
}

func (c Camera) Ray(u, v, aspect float64) Ray {
	forward := c.Target.Sub(c.Position).Normalized()
	upWorld := c.Up
	if upWorld.LengthSquared() < eps {
		upWorld = Vec3{Y: 1}
	}
	right := upWorld.Cross(forward).Normalized()
	up := forward.Cross(right)
	tanHalf := math.Tan(c.VerticalFOV * math.Pi / 360)
	sx := 2*u - 1
	sy := 1 - 2*v
	dir := forward.
		Add(right.Scale(sx * tanHalf * aspect)).
		Add(up.Scale(sy * tanHalf)).
		Normalized()
	return Ray{Origin: c.Position, Dir: dir}
}

func (c Camera) PixelRay(width, height, x, y int) Ray {
	u := (float64(x) + 0.5) / float64(width)
	v := (float64(y) + 0.5) / float64(height)
	return c.Ray(u, v, float64(width)/float64(height))
}

type Texture int

const (
	TexturePlain Texture = iota
	TextureFloor
	TexturePanel
	TextureBrick
	TextureMetal
)

type Material struct {
	Albedo    Color
	Accent    Color
	Emissive  Color
	Specular  float64
	Shininess float64
	Texture   Texture
}

type PrimKind uint8

const (
	PrimPlaneX PrimKind = iota
	PrimPlaneY
	PrimPlaneZ
	PrimBox
	PrimSphere
)

type Primitive struct {
	Kind     PrimKind
	Offset   float64
	Normal   float64
	Center   Vec3
	Half     Vec3
	Radius   float64
	Material Material
	Tag      string
}

type Hit struct {
	T      float64
	Point  Vec3
	Normal Vec3
	Mat    Material
	Tag    string
}

type PointLight struct {
	Position  Vec3
	Color     Color
	Intensity float64
	Radius    float64
}

type Scene struct {
	Camera        Camera
	Primitives    []Primitive
	ShadowCasters []int
	Lights        []PointLight
}

func intersectPrimitive(p *Primitive, r Ray, maxT float64) (Hit, bool) {
	switch p.Kind {
	case PrimPlaneX, PrimPlaneY, PrimPlaneZ:
		return intersectPlane(p, r, maxT)
	case PrimBox:
		return intersectBox(p, r, maxT)
	case PrimSphere:
		return intersectSphere(p, r, maxT)
	default:
		return Hit{}, false
	}
}

func intersectPlane(p *Primitive, r Ray, maxT float64) (Hit, bool) {
	var origin, dir float64
	var normal Vec3
	switch p.Kind {
	case PrimPlaneX:
		origin, dir = r.Origin.X, r.Dir.X
		normal = Vec3{X: p.Normal}
	case PrimPlaneY:
		origin, dir = r.Origin.Y, r.Dir.Y
		normal = Vec3{Y: p.Normal}
	case PrimPlaneZ:
		origin, dir = r.Origin.Z, r.Dir.Z
		normal = Vec3{Z: p.Normal}
	}
	if math.Abs(dir) < 1e-10 {
		return Hit{}, false
	}
	t := (p.Offset - origin) / dir
	if t <= eps || t >= maxT {
		return Hit{}, false
	}
	return Hit{T: t, Point: r.At(t), Normal: normal, Mat: p.Material, Tag: p.Tag}, true
}

func intersectBox(p *Primitive, r Ray, maxT float64) (Hit, bool) {
	min := p.Center.Sub(p.Half)
	max := p.Center.Add(p.Half)
	tNear := math.Inf(-1)
	tFar := math.Inf(1)
	var nearNormal Vec3

	check := func(origin, dir, lo, hi float64, negN, posN Vec3) bool {
		if math.Abs(dir) < 1e-10 {
			return origin >= lo && origin <= hi
		}
		t0 := (lo - origin) / dir
		t1 := (hi - origin) / dir
		n0 := negN
		if t0 > t1 {
			t0, t1 = t1, t0
			n0 = posN
		}
		if t0 > tNear {
			tNear = t0
			nearNormal = n0
		}
		if t1 < tFar {
			tFar = t1
		}
		return tNear <= tFar
	}

	if !check(r.Origin.X, r.Dir.X, min.X, max.X, Vec3{X: -1}, Vec3{X: 1}) ||
		!check(r.Origin.Y, r.Dir.Y, min.Y, max.Y, Vec3{Y: -1}, Vec3{Y: 1}) ||
		!check(r.Origin.Z, r.Dir.Z, min.Z, max.Z, Vec3{Z: -1}, Vec3{Z: 1}) {
		return Hit{}, false
	}
	if tFar <= eps {
		return Hit{}, false
	}
	t := tNear
	if t <= eps {
		t = tFar
		nearNormal = faceNormal(r.At(t), min, max)
	}
	if t <= eps || t >= maxT {
		return Hit{}, false
	}
	return Hit{T: t, Point: r.At(t), Normal: nearNormal, Mat: p.Material, Tag: p.Tag}, true
}

func faceNormal(p, min, max Vec3) Vec3 {
	tol := 1e-5
	switch {
	case math.Abs(p.X-min.X) < tol:
		return Vec3{X: -1}
	case math.Abs(p.X-max.X) < tol:
		return Vec3{X: 1}
	case math.Abs(p.Y-min.Y) < tol:
		return Vec3{Y: -1}
	case math.Abs(p.Y-max.Y) < tol:
		return Vec3{Y: 1}
	case math.Abs(p.Z-min.Z) < tol:
		return Vec3{Z: -1}
	default:
		return Vec3{Z: 1}
	}
}

func intersectSphere(p *Primitive, r Ray, maxT float64) (Hit, bool) {
	oc := r.Origin.Sub(p.Center)
	b := oc.Dot(r.Dir)
	c := oc.Dot(oc) - p.Radius*p.Radius
	disc := b*b - c
	if disc < 0 {
		return Hit{}, false
	}
	root := math.Sqrt(disc)
	t := -b - root
	if t <= eps {
		t = -b + root
	}
	if t <= eps || t >= maxT {
		return Hit{}, false
	}
	point := r.At(t)
	return Hit{
		T:      t,
		Point:  point,
		Normal: point.Sub(p.Center).Scale(1 / p.Radius),
		Mat:    p.Material,
		Tag:    p.Tag,
	}, true
}

func (s *Scene) Trace(r Ray, maxT float64) (Hit, bool) {
	var best Hit
	found := false
	for i := range s.Primitives {
		h, ok := intersectPrimitive(&s.Primitives[i], r, maxT)
		if ok && (!found || h.T < best.T) {
			best = h
			found = true
			maxT = h.T
		}
	}
	return best, found
}

func (s *Scene) Blocked(a, b Vec3) bool {
	delta := b.Sub(a)
	dist := delta.Length()
	if dist < eps {
		return false
	}
	r := Ray{Origin: a, Dir: delta.Scale(1 / dist)}
	for _, index := range s.ShadowCasters {
		h, ok := intersectPrimitive(&s.Primitives[index], r, dist-eps)
		if ok && h.T > eps {
			return true
		}
	}
	return false
}
