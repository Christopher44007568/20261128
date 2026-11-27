package scene

import (
	"math"
	"testing"

	"lensflare/internal/vec"
)

func TestSphereIntersect(t *testing.T) {
	center := vec.New(0, 0, -5)
	r := Ray{Origin: vec.New(0, 0, 0), Dir: vec.New(0, 0, -1)}
	got, ok := intersectSphere(center, 1, r)
	if !ok || math.Abs(got-4) > 1e-9 {
		t.Fatalf("sphere hit t=%v ok=%v, want 4", got, ok)
	}

	miss := Ray{Origin: vec.New(0, 0, 0), Dir: vec.New(0, 1, 0)}
	if _, ok := intersectSphere(center, 1, miss); ok {
		t.Fatal("ray parallel above sphere should not hit")
	}
}

func TestCylinderSideIntersect(t *testing.T) {
	center := vec.New(0, 2, -4)
	r := Ray{Origin: vec.New(0, 2, 0), Dir: vec.New(0, 0, -1)}
	got, ok := intersectCylinderSide(center, 0.5, 2, r)
	if !ok || math.Abs(got-3.5) > 1e-9 {
		t.Fatalf("cylinder side t=%v ok=%v, want 3.5", got, ok)
	}

	// Ray aimed above the cylinder span should miss.
	high := Ray{Origin: vec.New(0, 10, 0), Dir: vec.New(0, 0, -1)}
	if _, ok := intersectCylinderSide(center, 0.5, 2, high); ok {
		t.Fatal("ray outside Y span should not intersect the cylinder side")
	}
}

func TestAABBOcclusion(t *testing.T) {
	min := vec.New(-1, -1, -3)
	max := vec.New(1, 1, -2)
	hit := Ray{Origin: vec.New(0, 0, 0), Dir: vec.New(0, 0, -1)}
	if _, ok := intersectAABB(min, max, hit); !ok {
		t.Fatal("ray through box center should intersect")
	}
	miss := Ray{Origin: vec.New(5, 5, 0), Dir: vec.New(0, 0, -1)}
	if _, ok := intersectAABB(min, max, miss); ok {
		t.Fatal("ray outside box should not intersect")
	}
}

func TestPillarOccludesLamp(t *testing.T) {
	s := New()
	s.SetPillarX(0)
	// A mid-height point looking toward the lamp is shadowed when the pillar
	// stands directly between them.
	p := vec.New(0, 2.6, 0)
	if !s.Occluded(p) {
		t.Fatal("pillar between point and lamp should report occlusion")
	}

	s.SetPillarX(2.6)
	if s.Occluded(p) {
		t.Fatal("pillar moved aside should not occlude")
	}
}
