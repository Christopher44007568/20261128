package scene

import (
	"math"

	"lensflare/internal/vec"
)

// Ray is an origin plus a unit direction.
type Ray struct {
	Origin vec.V3
	Dir    vec.V3
}

func (r Ray) At(t float64) vec.V3 { return r.Origin.Add(r.Dir.Scale(t)) }

// Hit records the closest intersection along a ray.
type Hit struct {
	T        float64
	Point    vec.V3
	Normal   vec.V3
	Albedo   vec.V3
	Emissive vec.V3
}

func intersectSphere(center vec.V3, radius float64, r Ray) (float64, bool) {
	oc := r.Origin.Sub(center)
	b := oc.Dot(r.Dir)
	c := oc.Len2() - radius*radius
	disc := b*b - c
	if disc < 0 {
		return 0, false
	}
	s := math.Sqrt(disc)
	if t := -b - s; t > 1e-4 {
		return t, true
	}
	if t := -b + s; t > 1e-4 {
		return t, true
	}
	return 0, false
}

// intersectAABB returns the nearest positive intersection with an axis-aligned box.
func intersectAABB(min, max vec.V3, r Ray) (float64, bool) {
	tmin := 0.0
	tmax := math.Inf(1)
	for _, ax := range []struct{ o, d, lo, hi float64 }{
		{r.Origin.X, r.Dir.X, min.X, max.X},
		{r.Origin.Y, r.Dir.Y, min.Y, max.Y},
		{r.Origin.Z, r.Dir.Z, min.Z, max.Z},
	} {
		if math.Abs(ax.d) < 1e-12 {
			if ax.o < ax.lo || ax.o > ax.hi {
				return 0, false
			}
			continue
		}
		t1 := (ax.lo - ax.o) / ax.d
		t2 := (ax.hi - ax.o) / ax.d
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tmin {
			tmin = t1
		}
		if t2 < tmax {
			tmax = t2
		}
		if tmin > tmax {
			return 0, false
		}
	}
	if tmin > 1e-4 {
		return tmin, true
	}
	if tmax > 1e-4 {
		return tmax, true
	}
	return 0, false
}

// intersectCylinderSide intersects an infinite Y-axis cylinder and keeps only
// hits within the given Y span. Floor-to-ceiling pillars have no visible
// caps, which avoids silhouette shading errors at grazing angles.
func intersectCylinderSide(center vec.V3, radius, halfHeight float64, r Ray) (float64, bool) {
	oc := vec.New(r.Origin.X-center.X, 0, r.Origin.Z-center.Z)
	dir := vec.New(r.Dir.X, 0, r.Dir.Z)
	b := oc.Dot(dir)
	c := oc.Len2() - radius*radius
	disc := b*b - c
	if disc >= 0 {
		s := math.Sqrt(disc)
		for _, t := range []float64{-b - s, -b + s} {
			if t <= 1e-4 {
				continue
			}
			y := r.At(t).Y
			if y >= center.Y-halfHeight && y <= center.Y+halfHeight {
				return t, true
			}
		}
	}
	return 0, false
}
