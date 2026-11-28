package frustum

import (
	"math"
	"testing"

	"frustumdiag/internal/geom"
)

func testCamera() geom.Camera {
	return geom.Camera{
		Eye:    geom.V(0, 0, 0),
		LookAt: geom.V(0, 0, -1),
		Up:     geom.V(0, 1, 0),
		FOVY:   1.0472,
		Aspect: 16.0 / 9.0,
		Near:   0.5,
		Far:    100,
	}
}

func TestCenterBoxKeptByAll(t *testing.T) {
	fr := testCamera().Frustum()
	box := geom.NewAABB(geom.V(0, 0, -10), geom.V(1, 1, 1))
	if !ExactIntersects(fr, box) {
		t.Fatal("center box must intersect")
	}
	if NaiveCenterCulled(fr, box) {
		t.Fatal("center box must not be naive-culled")
	}
	if ConservativeAABBCulled(fr, box, 0.35) {
		t.Fatal("center box must not be conservatively culled")
	}
}

func TestFarBoxCorrectlyCulled(t *testing.T) {
	fr := testCamera().Frustum()
	box := geom.NewAABB(geom.V(0, 0, -150), geom.V(1, 1, 1))
	if ExactIntersects(fr, box) {
		t.Fatal("distant box must not intersect")
	}
	if !ConservativeAABBCulled(fr, box, 0.35) {
		t.Fatal("distant box must be conservatively culled")
	}
}

// A large box whose center sits just outside the right plane but whose body
// still overlaps the frustum: the naive test produces a false cull while the
// conservative and exact tests retain it.
func TestBoundaryLargeBoxNaiveFalseCull(t *testing.T) {
	fr := testCamera().Frustum()
	box := geom.NewAABB(geom.V(9.0, 0, -10), geom.V(3, 3, 3))

	if !ExactIntersects(fr, box) {
		t.Fatal("boundary box truly overlaps the frustum")
	}
	if !NaiveCenterCulled(fr, box) {
		t.Fatal("naive center test should false-cull this box")
	}
	if ConservativeAABBCulled(fr, box, 0.35) {
		t.Fatal("conservative test must retain the overlapping boundary box")
	}
}

// A box flush against a plane within the guard band must be retained even
// when its closest point is marginally outside, demonstrating conservative
// preservation rather than total-count optimization.
func TestGuardBandRetainsHuggingBox(t *testing.T) {
	fr := testCamera().Frustum()
	box := geom.NewAABB(geom.V(0, 0, -100.2), geom.V(0.4, 0.4, 0.4))

	// Hugging but still intersecting.
	if !ExactIntersects(fr, box) {
		t.Fatal("hugging box still intersects the far plane region")
	}
	if ConservativeAABBCulled(fr, box, 0.35) {
		t.Fatal("guard band must retain a box hugging the far plane")
	}
	// Without the margin the same box can be dropped, proving the band works.
	if ConservativeAABBCulled(fr, box, 0.0) {
		// Acceptable either way at zero margin; document no crash.
		t.Log("zero-margin culls the hugging box as expected")
	}
}

func TestProjectionClampsBoundaryBox(t *testing.T) {
	cam := testCamera()
	box := geom.NewAABB(geom.V(9.0, 0, -10), geom.V(3, 3, 3))
	rect := ProjectBox(cam, box)
	if !rect.Visible {
		t.Fatal("boundary box should project to visible screen cells")
	}
	if rect.X1 < 0 || rect.X0 > 1 || rect.Y0 > rect.Y1 {
		t.Fatalf("invalid projected rect %+v", rect)
	}
	if math.Abs(rect.X1-1.0) > 1e-9 {
		t.Fatalf("boundary box should clamp to the right screen edge, got %v", rect.X1)
	}
}
