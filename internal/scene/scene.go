package scene

import (
	"math"

	"taa/internal/mathutil"
)

type Pattern int

const (
	Solid Pattern = iota
	CheckerXZ
	CheckerXY
)

type Material struct {
	Albedo       mathutil.Vec3
	Albedo2      mathutil.Vec3
	Pattern      Pattern
	CheckerScale float64
	Specular     float64
	Shininess    float64
}

func (m Material) Color(point, normal mathutil.Vec3) mathutil.Vec3 {
	if m.Pattern == Solid {
		return m.Albedo
	}
	var a, b float64
	switch m.Pattern {
	case CheckerXZ:
		a, b = point.X, point.Z
	case CheckerXY:
		a, b = point.X, point.Y
	}
	ix := int(math.Floor(a / m.CheckerScale))
	iy := int(math.Floor(b / m.CheckerScale))
	if (ix+iy)&1 == 0 {
		return m.Albedo
	}
	return m.Albedo2
}

type Sphere struct {
	Center   mathutil.Vec3
	Radius   float64
	Material Material
}

type Plane struct {
	Point    mathutil.Vec3
	Normal   mathutil.Vec3
	Material Material
}

type Scene struct {
	Camera  Camera
	Spheres []Sphere
	Planes  []Plane
	SunDir  mathutil.Vec3
	SkyLow  mathutil.Vec3
	SkyHigh mathutil.Vec3
}

type Hit struct {
	T        float64
	Point    mathutil.Vec3
	Normal   mathutil.Vec3
	Material Material
	ObjectID int
}

func (s Scene) Intersect(ray Ray) (Hit, bool) {
	best := Hit{T: math.Inf(1), ObjectID: -1}
	found := false
	for i := range s.Spheres {
		if t, ok := intersectSphere(ray, s.Spheres[i]); ok && t < best.T {
			point := ray.Origin.Add(ray.Direction.Mul(t))
			normal := point.Sub(s.Spheres[i].Center).Normalize()
			best = Hit{
				T:        t,
				Point:    point,
				Normal:   normal,
				Material: s.Spheres[i].Material,
				ObjectID: i,
			}
			found = true
		}
	}
	for i := range s.Planes {
		if t, ok := intersectPlane(ray, s.Planes[i]); ok && t < best.T {
			best = Hit{
				T:        t,
				Point:    ray.Origin.Add(ray.Direction.Mul(t)),
				Normal:   s.Planes[i].Normal,
				Material: s.Planes[i].Material,
				ObjectID: -1,
			}
			found = true
		}
	}
	return best, found
}

func intersectSphere(ray Ray, sphere Sphere) (float64, bool) {
	oc := ray.Origin.Sub(sphere.Center)
	b := oc.Dot(ray.Direction)
	c := oc.Dot(oc) - sphere.Radius*sphere.Radius
	disc := b*b - c
	if disc < 0 {
		return 0, false
	}
	root := math.Sqrt(disc)
	t := -b - root
	if t <= 1e-5 {
		t = -b + root
	}
	return t, t > 1e-5
}

func intersectPlane(ray Ray, plane Plane) (float64, bool) {
	denom := ray.Direction.Dot(plane.Normal)
	if math.Abs(denom) < 1e-8 {
		return 0, false
	}
	t := plane.Point.Sub(ray.Origin).Dot(plane.Normal) / denom
	return t, t > 1e-5
}

func (s Scene) Occluded(origin, direction mathutil.Vec3) bool {
	for i := range s.Spheres {
		if _, ok := intersectSphere(Ray{origin, direction}, s.Spheres[i]); ok {
			return true
		}
	}
	return false
}

func (s Scene) Sky(direction mathutil.Vec3) mathutil.Vec3 {
	t := mathutil.Clamp(direction.Y*1.5+0.15, 0, 1)
	return s.SkyLow.Lerp(s.SkyHigh, t)
}

func (s Scene) Shade(hit Hit) mathutil.Vec3 {
	albedo := hit.Material.Color(hit.Point, hit.Normal)
	light := s.SunDir
	nDotL := math.Max(0, hit.Normal.Dot(light))
	shadow := 1.0
	if nDotL > 0 {
		origin := hit.Point.Add(hit.Normal.Mul(1e-3))
		if s.Occluded(origin, light) {
			shadow = 0
		}
	}
	ambient := s.Sky(hit.Normal).Mul(0.22)
	direct := albedo.Mul(nDotL * shadow * 0.95)
	color := ambient.MulVec(albedo).Add(direct)

	if hit.Material.Specular > 0 && nDotL > 0 && shadow > 0 {
		view := s.Camera.Position.Sub(hit.Point).Normalize()
		halfVector := light.Add(view).Normalize()
		spec := math.Pow(math.Max(0, hit.Normal.Dot(halfVector)), hit.Material.Shininess)
		color = color.Add(mathutil.V3(1, 0.95, 0.85).Mul(spec * hit.Material.Specular))
	}
	return color
}

func (s Scene) PreviousWorld(hit Hit, previous Scene) mathutil.Vec3 {
	if hit.ObjectID < 0 || hit.ObjectID >= len(s.Spheres) {
		return hit.Point
	}
	offset := hit.Point.Sub(s.Spheres[hit.ObjectID].Center)
	return previous.Spheres[hit.ObjectID].Center.Add(offset)
}
