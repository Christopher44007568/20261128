package main

import (
	"math"
	"math/rand"
	"testing"
)

func solidMaterial(int, int, int) Material {
	return Material{R: 220, G: 120, B: 40}
}

func TestTraceInsideSolidReturnsExitFace(t *testing.T) {
	tree := BuildOctree(0, Box{Min: V(0, 0, 0), Max: V(1, 1, 1)}, func(int, int, int) bool {
		return true
	}, solidMaterial)
	ray := Ray{Origin: V(0.5, 0.5, 0.5), Dir: V(1, 0, 0)}
	result := TraceRay(tree, ray, ClipPlane{})
	if !result.Hit {
		t.Fatal("expected exit hit from inside solid")
	}
	if math.Abs(result.TraceHit.T-0.5) > 1e-9 {
		t.Fatalf("expected exit at t=0.5, got %.12f", result.TraceHit.T)
	}
	if !result.TraceHit.ExitFace {
		t.Fatal("hit should be marked as an exit face")
	}
	if result.TraceHit.Normal.X < 0.99 {
		t.Fatalf("expected +X exit normal, got %+v", result.TraceHit.Normal)
	}
}

func TestTraceInsideChildLeafReturnsItsExitFace(t *testing.T) {
	tree := BuildOctree(2, Box{Min: V(0, 0, 0), Max: V(1, 1, 1)}, func(i, j, k int) bool {
		return i == 1 && j == 1 && k == 1
	}, solidMaterial)
	ray := Ray{Origin: V(0.375, 0.375, 0.375), Dir: V(1, 0, 0)}
	result := TraceRay(tree, ray, ClipPlane{})
	if !result.Hit {
		t.Fatal("expected exit hit from inside child leaf")
	}
	if math.Abs(result.TraceHit.T-0.125) > 1e-9 {
		t.Fatalf("expected child leaf exit at t=0.125, got %.12f", result.TraceHit.T)
	}
	if !result.TraceHit.ExitFace || result.TraceHit.Normal.X < 0.99 {
		t.Fatalf("unexpected child leaf exit face: %+v", result.TraceHit)
	}
}

func TestThinWallVoxelIsHit(t *testing.T) {
	const depth = 6
	const wall = 1 << (depth - 1)
	tree := BuildOctree(depth, Box{Min: V(0, 0, 0), Max: V(1, 1, 1)}, func(i, j, k int) bool {
		return i == wall
	}, solidMaterial)
	ray := Ray{Origin: V(-0.25, 0.5, 0.5), Dir: V(1, 0, 0)}
	result := TraceRay(tree, ray, ClipPlane{})
	if !result.Hit {
		t.Fatal("one-voxel wall was skipped by hierarchical traversal")
	}
	expected := 0.25 + float64(wall)/float64(1<<depth)
	if math.Abs(result.TraceHit.T-expected) > 1e-9 {
		t.Fatalf("expected wall hit at %.9f, got %.9f", expected, result.TraceHit.T)
	}
	if result.Stats.EmptySkips == 0 {
		t.Fatal("expected empty node skipping through the leading space")
	}
	if result.Stats.NodesVisited >= 1<<depth {
		t.Fatalf("traversal visited too many nodes: %d", result.Stats.NodesVisited)
	}
}

func TestClipPlaneCreatesCap(t *testing.T) {
	tree := BuildOctree(0, Box{Min: V(0, 0, 0), Max: V(1, 1, 1)}, func(int, int, int) bool {
		return true
	}, solidMaterial)
	clip := ClipPlane{Enabled: true, Normal: V(1, 0, 0), Offset: 0.5}
	ray := Ray{Origin: V(2, 0.5, 0.5), Dir: V(-1, 0, 0)}
	result := TraceRay(tree, ray, clip)
	if !result.Hit {
		t.Fatal("expected clipped solid to produce a cut cap")
	}
	if math.Abs(result.TraceHit.T-1.5) > 1e-9 {
		t.Fatalf("expected cap at t=1.5, got %.12f", result.TraceHit.T)
	}
	if math.Abs(result.TraceHit.Point.X-0.5) > 1e-9 {
		t.Fatalf("expected cap at x=0.5, got %+v", result.TraceHit.Point)
	}
}

func TestHierarchicalDDAAgainstBruteForce(t *testing.T) {
	const depth = 4
	const resolution = 1 << depth
	rng := rand.New(rand.NewSource(31))
	tree := BuildOctree(depth, Box{Min: V(0, 0, 0), Max: V(1, 1, 1)}, func(i, j, k int) bool {
		if i == 0 || j == 0 || k == 0 || i == resolution-1 || j == resolution-1 || k == resolution-1 {
			return (i+j+k)%7 != 0
		}
		return rng.Intn(19) == 0
	}, solidMaterial)

	for n := 0; n < 120; n++ {
		origin := V(
			-1.5+rng.Float64()*0.8,
			-1.5+rng.Float64()*0.8,
			-1.5+rng.Float64()*0.8,
		)
		dir := V(0.5+rng.Float64(), 0.5+rng.Float64(), 0.5+rng.Float64()).Normalize()
		ray := Ray{Origin: origin, Dir: dir}
		result := TraceRay(tree, ray, ClipPlane{})
		tExpected, expected := bruteForceFirstHit(tree, ray)
		if expected != result.Hit {
			t.Fatalf("ray %d hit mismatch: brute=%v dda=%v at t=%v", n, expected, result.Hit, tExpected)
		}
		if expected && math.Abs(result.TraceHit.T-tExpected) > 2e-6 {
			t.Fatalf("ray %d time mismatch: brute=%.9f dda=%.9f", n, tExpected, result.TraceHit.T)
		}
	}
}

func bruteForceFirstHit(tree *Octree, ray Ray) (float64, bool) {
	ray.Dir = ray.Dir.Normalize()
	if !IntersectBox(ray, tree.Bounds, 0, math.Inf(1)).Hit {
		return 0, false
	}
	best := math.Inf(1)
	found := false
	var visit func(int32, Vec3, float64)
	visit = func(index int32, min Vec3, size float64) {
		if index == noNode {
			return
		}
		node := tree.Nodes[index]
		if node.Kind == NodeLeaf {
			box := Box{Min: min, Max: min.Add(V(size, size, size))}
			hit := IntersectBox(ray, box, 0, math.Inf(1))
			if hit.Hit && hit.Enter < best && hit.Enter >= 0 {
				best = hit.Enter
				found = true
			}
			return
		}
		half := size * 0.5
		for i := 0; i < 8; i++ {
			childMin := Vec3{
				X: min.X + float64(i&1)*half,
				Y: min.Y + float64((i>>1)&1)*half,
				Z: min.Z + float64((i>>2)&1)*half,
			}
			visit(node.Children[i], childMin, half)
		}
	}
	visit(tree.Root, tree.Bounds.Min, tree.Bounds.Size().X)
	return best, found
}
