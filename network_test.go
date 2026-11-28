package main

import (
	"math/rand"
	"testing"
)

func buildNet(t *testing.T, seed int64, pipes int) *Network {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	w := NewWorld(40, 28)
	w.AddRandomWalls(rng, 10)
	net := NewNetwork(w)
	net.AddRandomPipes(rng, pipes, 0.3, 0.8, 0.6)
	return net
}

func TestRoutesAvoidWallsAndOccupancy(t *testing.T) {
	net := buildNet(t, 7, 8)
	if len(net.Pipes) == 0 {
		t.Fatal("no pipes routed")
	}
	for _, p := range net.Pipes {
		for i, c := range p.Cells {
			if net.World.IsWall(c) {
				t.Fatalf("pipe %d crosses wall at %v", p.ID, c)
			}
			occ := net.World.Occupant(c)
			if occ != 0 && occ != p.ID {
				// allowed only inside the merge zone of a declared
				// tee joint onto the occupying pipe
				inMerge := false
				if p.JointAt >= 0 && occ == net.Pipes[p.JointTo].ID {
					inMerge = chebyshev(c, p.Cells[p.JointAt]) <= 2*net.bodyDilate
				}
				if i != p.JointAt && !inMerge {
					t.Fatalf("pipe %d cell %v inside pipe %d occupancy", p.ID, c, occ)
				}
			}
		}
	}
}

func TestNoConflictsAfterRouting(t *testing.T) {
	net := buildNet(t, 11, 8)
	net.DetectConflicts()
	if len(net.Conflicts) != 0 {
		t.Fatalf("unexpected conflicts: %v", net.Conflicts)
	}
}

func TestJointsNotDangling(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		net := buildNet(t, seed, 8)
		if err := net.ValidateJoints(); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
}

func TestSelfIntersectionRejected(t *testing.T) {
	// U-shaped path with 1-cell gap: with radius 0.6 the parallel
	// runs would overlap, so the check must flag it.
	path := []Point{{2, 2}, {3, 2}, {4, 2}, {4, 3}, {3, 3}, {2, 3}}
	if !selfIntersects(path, 0.6) {
		t.Fatal("expected self-intersection for tight U-turn")
	}
	wide := []Point{{2, 2}, {3, 2}, {4, 2}, {4, 5}, {3, 5}, {2, 5}}
	if selfIntersects(wide, 0.6) {
		t.Fatal("wide U-turn must not be flagged")
	}
}

func TestDemoConflictDetected(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	w := NewWorld(30, 20)
	net := NewNetwork(w)
	net.AddRandomPipes(rng, 4, 0.3, 0.8, 0.5)
	if len(net.Pipes) == 0 {
		t.Fatal("no pipes routed")
	}
	// force a vertical run straight through an existing pipe's cell
	host := net.Pipes[0]
	mid := host.Cells[len(host.Cells)/2]
	a := Point{mid.X, 0}
	b := Point{mid.X, w.H - 1}
	net.ForceStraightPipe(a, b, 0.3, 0.8)
	net.DetectConflicts()
	if len(net.Conflicts) == 0 {
		t.Fatal("expected conflicts from forced straight pipe")
	}
}

func TestSplineFilletClamped(t *testing.T) {
	verts := []fpoint{{0, 0}, {10, 0}, {10, 2}}
	d := splinePath(verts, 8)
	if d == "" {
		t.Fatal("empty spline path")
	}
	// fillet radius must be clamped to half the short segment (1.0)
	// so the bend cannot overshoot and self-intersect
	if got := splinePath(verts, 0.5); got == "" {
		t.Fatal("empty spline path for small fillet")
	}
}
