package mesh

import (
	"testing"

	"weathering/internal/math32"
)

func TestCabinetWeldingAndCounts(t *testing.T) {
	m := NewCabinet(2, 3.2, 1.6, 8)
	if m.TriCount() != 6*8*8*2 {
		t.Fatalf("triangle count = %d", m.TriCount())
	}
	// A box grid with n subdivisions per face has (n+1)^2 unique corners per
	// face but shared edge/corner positions; just assert positions are welded
	// well below the raw corner total.
	rawCorners := m.TriCount() * 3
	if len(m.Positions) >= rawCorners {
		t.Fatalf("positions not welded: %d >= %d", len(m.Positions), rawCorners)
	}
	if len(m.Normals) != len(m.Positions) || len(m.Curvature) != len(m.Positions) {
		t.Fatal("per-vertex normal/curvature arrays have wrong length")
	}
}

func TestFaceNormalsPointOutward(t *testing.T) {
	m := NewCabinet(2, 3.2, 1.6, 4)
	for _, fp := range m.CornerPos {
		a, b, c := m.Positions[fp[0]], m.Positions[fp[1]], m.Positions[fp[2]]
		n := math32.Normalize(math32.Cross(math32.Sub(b, a), math32.Sub(c, a)))
		center := math32.Vec3{X: 0, Y: 1.6, Z: 0}
		triCenter := math32.Scale(math32.Add(math32.Add(a, b), c), 1.0/3)
		if math32.Dot(n, math32.Sub(triCenter, center)) <= 0 {
			t.Fatalf("inward facing triangle at %v", triCenter)
		}
	}
}

func TestConvexEdgesHaveNegativeLaplacian(t *testing.T) {
	m := NewCabinet(2, 3.2, 1.6, 6)
	var foundConvex bool
	for i, p := range m.Positions {
		// A point on a vertical box edge has one coordinate at an extreme.
		onVerticalEdge := (near(p.X, 1) || near(p.X, -1)) &&
			(near(p.Z, 0.8) || near(p.Z, -0.8)) &&
			p.Y > 0.2 && p.Y < 3.0
		if onVerticalEdge {
			if m.Curvature[i] >= 0 {
				t.Fatalf("edge vertex %v curvature = %v, want negative", p, m.Curvature[i])
			}
			foundConvex = true
		}
	}
	if !foundConvex {
		t.Fatal("no vertical edge vertices sampled")
	}
}

func near(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 1e-4
}
