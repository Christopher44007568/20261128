package main

import (
	"math"
	"math/rand"
	"testing"
)

func testScene() *Scene {
	segs := generateTree(20261128, 5)
	return &Scene{Tree: BuildBVH(segs), GroundY: 0, Ground: true}
}

// The hierarchical BVH distance must equal the brute-force minimum
// over all segments (bounds may only prune, never change results).
func TestBVHDistMatchesBruteForce(t *testing.T) {
	segs := generateTree(20261128, 5)
	bvh := BuildBVH(segs)
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 500; i++ {
		p := V(rng.Float64()*10-5, rng.Float64()*8-1, rng.Float64()*10-5)
		want := math.Inf(1)
		for _, s := range segs {
			if d := s.Dist(p); d < want {
				want = d
			}
		}
		if got := bvh.Dist(p); math.Abs(got-want) > 1e-9 {
			t.Fatalf("p=%v: bvh=%v brute=%v", p, got, want)
		}
	}
}

// A ray starting inside the trunk must report the exit surface.
func TestInteriorExit(t *testing.T) {
	sc := testScene()
	ro := V(0.1, 1.0, 0) // inside the trunk (radius ~0.3 there)
	if sc.Dist(ro) >= 0 {
		t.Fatal("ray origin should be inside the tree")
	}
	res := Trace(sc, ro, V(1, 0.2, 0.1).Norm(), traceCfg)
	if !res.Hit || !res.Inside {
		t.Fatalf("expected interior exit hit, got %+v", res)
	}
	p := ro.Add(V(1, 0.2, 0.1).Norm().Mul(res.T))
	if d := math.Abs(sc.Dist(p)); d > 1e-3 {
		t.Fatalf("exit point not on surface: |d|=%v", d)
	}
}

// A grazing ray whose closest approach stays above the safe
// threshold must be a near miss, not a background-colored "hit".
func TestGrazingRayIsNotAHit(t *testing.T) {
	twig := []Segment{{A: V(0, 0, 0), B: V(0, 0, 2), R0: 0.02, R1: 0.02}}
	sc := &Scene{Tree: BuildBVH(twig)}
	// Ray parallel to the twig axis, offset so the closest approach
	// to the surface is 2e-3: above EpsAbs (1e-4) but well below the
	// coarse threshold eps(t) at t~25 (approx 6e-3).
	gap := 0.02 + 2e-3
	ro := V(gap, 0, -25)
	rd := V(0, 0, 1)
	res := Trace(sc, ro, rd, traceCfg)
	if res.Hit {
		t.Fatalf("grazing ray falsely reported a hit at t=%v", res.T)
	}
}

// A ray aimed straight at a thin twig must still hit it: exact
// sphere-tracing steps cannot jump over thin features.
func TestThinTwigIsHit(t *testing.T) {
	twig := []Segment{{A: V(0, 0, 0), B: V(0, 0, 2), R0: 0.02, R1: 0.02}}
	sc := &Scene{Tree: BuildBVH(twig)}
	ro := V(0.01, 0.005, -25)
	rd := V(0, 0, 0).Sub(ro).Norm()
	res := Trace(sc, ro, rd, traceCfg)
	if !res.Hit {
		t.Fatal("direct ray missed a thin twig")
	}
	if math.Abs(res.T-25) > 0.05 {
		t.Fatalf("hit at unexpected distance t=%v", res.T)
	}
}
