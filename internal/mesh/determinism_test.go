package mesh

import (
	"testing"

	"weathering/internal/math32"
)

// TestCurvatureDeterministic guards against map-iteration nondeterminism: two
// identically built meshes must produce bit-equal normals and curvature.
func TestCurvatureDeterministic(t *testing.T) {
	a := NewCabinet(2, 3.2, 1.6, 10)
	for attempt := 0; attempt < 3; attempt++ {
		b := NewCabinet(2, 3.2, 1.6, 10)
		if len(b.Curvature) != len(a.Curvature) || len(b.Normals) != len(a.Normals) {
			t.Fatal("mesh size differs across builds")
		}
		for i := range a.Curvature {
			if a.Curvature[i] != b.Curvature[i] {
				t.Fatalf("curvature[%d] nondeterministic: %v vs %v",
					i, a.Curvature[i], b.Curvature[i])
			}
			if a.Normals[i] != (math32.Vec3{}) && a.Normals[i] != b.Normals[i] {
				t.Fatalf("normal[%d] nondeterministic: %v vs %v", i, a.Normals[i], b.Normals[i])
			}
		}
	}
}
