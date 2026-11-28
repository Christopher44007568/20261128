package frustum

import (
	"math"

	"frustumdiag/internal/geom"
)

// NaiveCenterCulled reports a box as culled when its center is outside any
// plane. This is the classic source of false culls for large or boundary
// boxes whose center sits just outside the frustum while the box still
// overlaps it.
func NaiveCenterCulled(f geom.Frustum, box geom.AABB) bool {
	center := box.Center()
	for _, plane := range f.Planes {
		if plane.SignedDistance(center) < 0 {
			return true
		}
	}
	return false
}

// ConservativeAABBCulled culls only when the entire box is provably outside
// one plane. margin expands the acceptance band so boxes hugging a frustum
// edge are retained even under floating-point and rasterization slop.
func ConservativeAABBCulled(f geom.Frustum, box geom.AABB, margin float64) bool {
	half := box.HalfExtents()
	for _, plane := range f.Planes {
		n := plane.N
		// Largest reach of the box toward the outside of this plane.
		radius := math.Abs(n.X)*half.X + math.Abs(n.Y)*half.Y + math.Abs(n.Z)*half.Z
		closestDistance := plane.SignedDistance(box.Center()) + radius
		if closestDistance < -margin {
			return true
		}
	}
	return false
}

// ExactIntersects reports whether the box truly intersects the frustum using
// the separating axis theorem. It is the reference ground truth used to
// classify every cull as correct or a false cull.
func ExactIntersects(f geom.Frustum, box geom.AABB) bool {
	center := box.Center()
	half := box.HalfExtents()

	// Axis 1: each frustum plane normal.
	for _, plane := range f.Planes {
		radius := abs3(plane.N).Dot(half)
		distance := plane.SignedDistance(center)
		if distance+radius < 0 {
			return false
		}
	}

	// Build the frustum edges as cross products of its plane normals.
	var axes []geom.Vec3
	for i := 0; i < 6; i++ {
		for j := i + 1; j < 6; j++ {
			axis := f.Planes[i].N.Cross(f.Planes[j].N)
			if axis.Length() > 1e-9 {
				axes = append(axes, axis.Normalize())
			}
		}
	}

	corners := frustumCorners(f)
	for _, axis := range axes {
		var boxMin, boxMax float64
		first := true
		for _, corner := range box.Vertices() {
			p := corner.Dot(axis)
			if first || p < boxMin {
				boxMin = p
			}
			if first || p > boxMax {
				boxMax = p
			}
			first = false
		}
		var frMin, frMax float64
		first = true
		for _, corner := range corners {
			p := corner.Dot(axis)
			if first || p < frMin {
				frMin = p
			}
			if first || p > frMax {
				frMax = p
			}
			first = false
		}
		if boxMax < frMin || boxMin > frMax {
			return false
		}
	}
	return true
}

func abs3(v geom.Vec3) geom.Vec3 {
	return geom.Vec3{X: math.Abs(v.X), Y: math.Abs(v.Y), Z: math.Abs(v.Z)}
}

// frustumCorners computes the eight vertices by intersecting the three
// planes that meet at each corner.
func frustumCorners(f geom.Frustum) [8]geom.Vec3 {
	// Plane indices: 0 near, 1 far, 2 left, 3 right, 4 bottom, 5 top.
	combos := [8][3]int{
		{0, 2, 4}, {0, 3, 4}, {0, 3, 5}, {0, 2, 5},
		{1, 2, 4}, {1, 3, 4}, {1, 3, 5}, {1, 2, 5},
	}
	var corners [8]geom.Vec3
	for i, combo := range combos {
		corners[i] = intersectThreePlanes(
			f.Planes[combo[0]], f.Planes[combo[1]], f.Planes[combo[2]])
	}
	return corners
}

func intersectThreePlanes(a, b, c geom.Plane) geom.Vec3 {
	crossBC := b.N.Cross(c.N)
	det := a.N.Dot(crossBC)
	if math.Abs(det) < 1e-12 {
		return geom.Vec3{}
	}
	return crossBC.Scale(-a.D).
		Add(c.N.Cross(a.N).Scale(-b.D)).
		Add(a.N.Cross(b.N).Scale(-c.D)).
		Scale(1 / det)
}
