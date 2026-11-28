package icecrack

import "testing"

func syntheticWorld(n int) *World {
	inside := make([]bool, n*n)
	for k := range inside {
		inside[k] = true
	}
	return &World{
		N:        n,
		Lake:     &Lake{N: n, Inside: inside, Dist: make([]int, n*n), Shore: make([]bool, n*n)},
		Crack:    make([]bool, n*n),
		Depth:    make([]float64, n*n),
		Through:  make([]bool, n*n),
		Junction: make([]bool, n*n),
	}
}

func TestCanRemoveSimplePoint(t *testing.T) {
	n := 7

	// Extending the tip of a straight crack never disconnects the ice.
	w := syntheticWorld(n)
	for _, k := range []int{idx(n, 1, 3), idx(n, 2, 3)} {
		w.Crack[k] = true
	}
	if !w.canRemove(idx(n, 3, 3)) {
		t.Fatal("straight crack extension should be a simple point")
	}

	// Closing a crack ring around an ice cell must be rejected.
	w = syntheticWorld(n)
	cx, cy := 3, 3
	for _, d := range neighbor4 {
		w.Crack[idx(n, cx+d.dx, cy+d.dy)] = true
	}
	if w.canRemove(idx(n, cx, cy)) {
		t.Fatal("sealing the last exit of an ice pocket must be rejected")
	}

	// Extending a staircase diagonal wall that pinches off 4-connectivity is rejected.
	w = syntheticWorld(n)
	// Existing diagonal chain running from the top edge toward the centre.
	for i := 0; i < 3; i++ {
		w.Crack[idx(n, 3+i, 1+i)] = true
		w.Crack[idx(n, 2+i, 2+i)] = true
	}
	// A cell pinched between two diagonal crack contacts would join the wall
	// and separate the free sides, so it must be refused.
	if w.canRemove(idx(n, 4, 4)) {
		t.Fatal("extending a diagonal sealing wall must be rejected")
	}
}

func TestBankActsAsObstacle(t *testing.T) {
	n := 5
	w := syntheticWorld(n)
	// Carve the lake so only a narrow neck of ice at column 2 remains; a crack
	// cutting that neck would separate ice and must be refused.
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if x != 2 {
				w.Lake.Inside[idx(n, x, y)] = false
			}
		}
	}
	if w.canRemove(idx(n, 2, 2)) {
		t.Fatal("cutting the only ice neck against the bank must be rejected")
	}
}
