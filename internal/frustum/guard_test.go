package frustum

import (
	"testing"

	"frustumdiag/internal/geom"
)

// Sweep a box across every frustum plane and assert that the conservative
// culler never drops a box that the exact test still intersects. This is the
// core correctness contract: boundary boxes are retained, not merely counted.
func TestConservativeNeverFalseCullsAcrossSweep(t *testing.T) {
	const margin = 0.5
	cam := testCamera()
	fr := cam.Frustum()

	sweeps := []geom.AABB{
		geom.NewAABB(geom.V(0, 0, 0), geom.V(2, 2, 2)),       // large box
		geom.NewAABB(geom.V(0, 0, 0), geom.V(0.3, 0.3, 0.3)), // small box
		geom.NewAABB(geom.V(0, 0, 0), geom.V(6, 0.5, 0.5)),   // wide flat box
	}

	for step := 0; step <= 200; step++ {
		d := -30 + float64(step)*0.4
		for axis := 0; axis < 3; axis++ {
			for _, sign := range []float64{-1, 1} {
				for _, template := range sweeps {
					center := geom.V(0, 0, -12)
					switch axis {
					case 0:
						center.X = sign * d
					case 1:
						center.Y = sign * d
					case 2:
						center.Z = -12 + sign*d
					}
					box := geom.NewAABB(center, template.HalfExtents())
					exact := ExactIntersects(fr, box)
					culled := ConservativeAABBCulled(fr, box, margin)
					if exact && culled {
						t.Fatalf("false cull: axis=%d sign=%v d=%.2f box=%+v", axis, sign, d, box)
					}
				}
			}
		}
	}
}

// The naive test must demonstrably fail on at least some sweep positions,
// proving the diagnostic can actually distinguish a bad culler from a good one.
func TestNaiveProducesFalseCullsOnSweep(t *testing.T) {
	cam := testCamera()
	fr := cam.Frustum()
	falseCulls := 0
	box := geom.NewAABB(geom.V(0, 0, 0), geom.V(6, 0.5, 0.5))
	for step := 0; step <= 120; step++ {
		d := float64(step) * 0.2
		center := geom.V(d, 0, -12)
		moved := geom.NewAABB(center, box.HalfExtents())
		if ExactIntersects(fr, moved) && NaiveCenterCulled(fr, moved) {
			falseCulls++
		}
	}
	if falseCulls == 0 {
		t.Fatal("expected the naive culler to produce false culls during the sweep")
	}
}
