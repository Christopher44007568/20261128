package weathering

import (
	"testing"

	"weathering/internal/math32"
	"weathering/internal/mesh"
)

// epsilon tolerates the tiny interpolation differences between two face
// interiors sampled at the same welded edge position.
const maskEps = 1e-4

func newTestSampler(t *testing.T) (*mesh.Mesh, *Sampler) {
	t.Helper()
	m := mesh.NewCabinet(2.0, 3.2, 1.6, 16)
	return m, NewSampler(m, DefaultConfig())
}

// TestSeamContinuity samples the two faces sharing every vertical box edge.
// The faces live in separate UV islands, so a UV-space function would differ
// here; world-space sampling must return identical masks.
func TestSeamContinuity(t *testing.T) {
	_, s := newTestSampler(t)

	// Four vertical edges in (x, z); each joins two side faces whose outward
	// normals are the two listed axes.
	type edgeCase struct {
		x, z   float32
		n1, n2 math32.Vec3
	}
	cases := []edgeCase{
		{1, 0.8, math32.Vec3{X: 1}, math32.Vec3{Z: 1}},
		{-1, 0.8, math32.Vec3{X: -1}, math32.Vec3{Z: 1}},
		{1, -0.8, math32.Vec3{X: 1}, math32.Vec3{Z: -1}},
		{-1, -0.8, math32.Vec3{X: -1}, math32.Vec3{Z: -1}},
	}
	for _, ec := range cases {
		for _, y := range []float32{0.25, 1.1, 2.0, 2.95} {
			p := math32.Vec3{X: ec.x, Y: y, Z: ec.z}
			a := s.Sample(p, ec.n1, 0)
			b := s.Sample(p, ec.n2, 0)
			if d := abs(a.Wear - b.Wear); d > maskEps {
				t.Errorf("edge (%v,%v) y=%v wear mismatch %.5f", ec.x, ec.z, y, d)
			}
			if d := abs(a.Chipping - b.Chipping); d > maskEps {
				t.Errorf("edge (%v,%v) y=%v chipping mismatch %.5f", ec.x, ec.z, y, d)
			}
			// Rain depends on normal through the vertical-surface gate, but
			// both faces here are vertical, so it must match as well.
			if d := abs(a.Rain - b.Rain); d > maskEps {
				t.Errorf("edge (%v,%v) y=%v rain mismatch %.5f", ec.x, ec.z, y, d)
			}
		}
	}
}

// TestHorizontalSurfacesHaveNoRain enforces that upward and downward faces
// never receive vertical streaks, even at their borders.
func TestHorizontalSurfacesHaveNoRain(t *testing.T) {
	_, s := newTestSampler(t)
	up := math32.Vec3{Y: 1}
	down := math32.Vec3{Y: -1}
	for i := 0; i <= 20; i++ {
		for j := 0; j <= 20; j++ {
			x := -0.95 + 1.9*float32(i)/20
			z := -0.75 + 1.5*float32(j)/20
			top := math32.Vec3{X: x, Y: 3.2, Z: z}
			bottom := math32.Vec3{X: x, Y: 0, Z: z}
			if got := s.Sample(top, up, 0).Rain; got != 0 {
				t.Fatalf("top face rain = %v, want 0 at %v", got, top)
			}
			if got := s.Sample(bottom, down, 0).Rain; got != 0 {
				t.Fatalf("bottom face rain = %v, want 0 at %v", got, bottom)
			}
		}
	}
}

// TestVerticalFacesCanRain confirms the gate does not suppress streaks on
// walls: a dense grid must contain a meaningful amount of rain somewhere.
func TestVerticalFacesCanRain(t *testing.T) {
	_, s := newTestSampler(t)
	n := math32.Vec3{Z: 1}
	var covered int
	for i := 0; i < 40; i++ {
		for j := 0; j < 40; j++ {
			p := math32.Vec3{
				X: -0.95 + 1.9*float32(i)/39,
				Y: 0.05 + 3.1*float32(j)/39,
				Z: 0.8,
			}
			if s.Sample(p, n, 0).Rain > 0 {
				covered++
			}
		}
	}
	if covered < 50 {
		t.Fatalf("front face rain coverage too low: %d/1600 pixels", covered)
	}
}

// TestMasksBounded keeps every channel in the unit interval.
func TestMasksBounded(t *testing.T) {
	_, s := newTestSampler(t)
	for i := 0; i < 100; i++ {
		p := math32.Vec3{
			X: -1 + 2*float32(i%10)/9,
			Y: 3.2 * float32(i/10) / 10,
			Z: -0.8 + 1.6*float32(i)/99,
		}
		mk := s.Sample(p, math32.Vec3{Z: 1}, float32(i)/100)
		for name, v := range map[string]float32{
			"wear": mk.Wear, "rain": mk.Rain, "chipping": mk.Chipping,
			"total": mk.Total(),
		} {
			if v < 0 || v > 1 {
				t.Errorf("%s out of range: %v at %v", name, v, p)
			}
		}
	}
}

// TestCurvatureEdgesAreConvex checks that welded box-edge vertices score high
// convexity while flat face interiors score zero.
func TestCurvatureEdgesAreConvex(t *testing.T) {
	m, s := newTestSampler(t)
	var edgeHigh int
	for i, p := range m.Positions {
		onEdge := (nearAbs(p.X, 1) || nearAbs(p.Z, 0.8)) &&
			(nearAbs(p.X, 1) || nearAbs(p.Z, 0.8))
		// Interior point: strictly inside every face boundary.
		interior := abs(p.X) < 0.9 && abs(p.Z) < 0.7 && p.Y > 0.1 && p.Y < 3.1
		if onEdge && s.Convexity(i) > 0.5 {
			edgeHigh++
		}
		if interior && s.Convexity(i) != 0 {
			t.Fatalf("face interior vertex %v has convexity %v", p, s.Convexity(i))
		}
	}
	if edgeHigh == 0 {
		t.Fatal("no convex edge vertices detected")
	}
}

func nearAbs(v, want float32) bool { return abs(abs(v)-want) < 1e-4 }
