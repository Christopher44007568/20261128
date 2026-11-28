package main

import (
	"math"
	"testing"
)

func approx(a, b, eps float64) bool { return math.Abs(a-b) < eps }

func TestPracticalSplitMonotonic(t *testing.T) {
	const n, f, lambda = 0.5, 90.0, 0.55
	prev := 0.0
	for i := 0; i <= 3; i++ {
		s := practicalSplit(lambda, n, f, i, 3)
		if s < prev {
			t.Fatalf("splits must be monotonic, got %v after %v", s, prev)
		}
		if s < n || s > f {
			t.Fatalf("split %v outside [%v,%v]", s, n, f)
		}
		prev = s
	}
	if got := practicalSplit(lambda, n, f, 0, 3); !approx(got, n, 1e-9) {
		t.Fatalf("first split must equal near, got %v", got)
	}
	if got := practicalSplit(lambda, n, f, 3, 3); !approx(got, f, 1e-9) {
		t.Fatalf("last split must equal far, got %v", got)
	}
}

func TestLightBasisOrthonormal(t *testing.T) {
	r, u, fwd := lightBasis(sunDirection(145, 12))
	if !approx(r.Dot(u), 0, 1e-12) || !approx(r.Dot(fwd), 0, 1e-12) || !approx(u.Dot(fwd), 0, 1e-12) {
		t.Fatal("light basis is not orthogonal")
	}
	for _, v := range []Vec3{r, u, fwd} {
		if !approx(v.Len(), 1, 1e-12) {
			t.Fatalf("light basis vector not unit length: %v", v)
		}
	}
}

func TestOrthoRoundTrip(t *testing.T) {
	p := ortho(-10, 10, -5, 5, 0.2, 40)
	// Corner maps to the expected NDC limits and depth range [0,1].
	nd := p.transformPoint(Vec3{-10, -5, 0.2})
	if !approx(nd.X, -1, 1e-9) || !approx(nd.Y, -1, 1e-9) || !approx(nd.Z, 0, 1e-9) {
		t.Fatalf("near corner NDC wrong: %+v", nd)
	}
	nd = p.transformPoint(Vec3{10, 5, 40})
	if !approx(nd.X, 1, 1e-9) || !approx(nd.Y, 1, 1e-9) || !approx(nd.Z, 1, 1e-9) {
		t.Fatalf("far corner NDC wrong: %+v", nd)
	}
}

func TestStabilizationSnapsCenter(t *testing.T) {
	cb := casterSceneBounds()
	light := sunDirection(145, 12)
	cam := Camera{Eye: Vec3{0, 12, 18}, Pitch: -0.62, Fovy: 1.0,
		Aspect: 1.7, Near: 0.5, Far: 90}

	centers := map[int][]float64{}
	texels := map[int]float64{}
	for k := 0; k < 5; k++ {
		mv := cam
		mv.Eye.X = cam.Eye.X + float64(k)*0.01
		cs := BuildCascades(mv, light, cb, 512, 3, 0.55, true)
		for _, c := range cs {
			cx := -c.Proj.At(0, 3) / c.Proj.At(0, 0)
			centers[c.Index] = append(centers[c.Index], cx)
			texels[c.Index] = c.TexelWorld
		}
	}
	// The snapped center must always lie on the texel grid (integer number of
	// texels from origin); it only jumps by whole texels, never fractions.
	for idx, vals := range centers {
		grid := texels[idx]
		for _, v := range vals {
			steps := v / grid
			if math.Abs(steps-math.Round(steps)) > 1e-9 {
				t.Fatalf("cascade %d center %v not aligned to texel grid %v", idx, v, grid)
			}
		}
	}
}

func TestCasterExcludesGround(t *testing.T) {
	tris := buildScene()
	casters := casterTriangles(tris)
	if len(casters) >= len(tris) {
		t.Fatal("ground triangles should be excluded from the caster set")
	}
	for _, tr := range casters {
		if tr.N.Y > 0.99 {
			t.Fatal("up-facing ground normal leaked into caster set")
		}
	}
}

func TestShadowMapSentinel(t *testing.T) {
	sm := newShadowMap(8)
	if sm.Depth[0] != farDepth {
		t.Fatalf("empty depth must be the far sentinel, got %v", sm.Depth[0])
	}
}

func TestRayTriHits(t *testing.T) {
	tr := Tri{
		V:     [3]Vec3{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}},
		N:     Vec3{0, 0, 1},
		Color: Vec3{1, 1, 1},
	}
	if _, ok := rayTri(Vec3{0.2, 0.2, 2}, Vec3{0, 0, -1}, tr); !ok {
		t.Fatal("expected a ray-triangle hit")
	}
	if _, ok := rayTri(Vec3{2, 2, 2}, Vec3{0, 0, -1}, tr); ok {
		t.Fatal("missed ray incorrectly reported a hit")
	}
}

func TestTexelDensityDecreasesWithDistance(t *testing.T) {
	cb := casterSceneBounds()
	cam := Camera{Eye: Vec3{0, 12, 18}, Pitch: -0.62, Fovy: 1.0,
		Aspect: 1.7, Near: 0.5, Far: 90}
	cs := BuildCascades(cam, sunDirection(145, 12), cb, 512, 3, 0.55, true)
	for i := 1; i < len(cs); i++ {
		if cs[i].TexelWorld <= cs[i-1].TexelWorld {
			t.Fatalf("texel size must grow with distance: %v then %v",
				cs[i-1].TexelWorld, cs[i].TexelWorld)
		}
	}
}
