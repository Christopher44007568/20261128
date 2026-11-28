package terrain

import "testing"

func smallConfig(seed uint64) Config {
	cfg := DefaultConfig(seed)
	cfg.Width, cfg.Height = 96, 72
	cfg.Iterations = 6
	return cfg
}

func TestEveryFlowPathIsContinuousAndReachesOutlet(t *testing.T) {
	t.Parallel()
	terrain, err := New(smallConfig(42))
	if err != nil {
		t.Fatal(err)
	}
	n := len(terrain.Flow.Receiver)
	for start := 0; start < n; start++ {
		path, err := terrain.Flow.PathToOutlet(start, n)
		if err != nil {
			t.Fatalf("path from %d: %v", start, err)
		}
		if len(path) == 0 || !terrain.Flow.Outlet[path[len(path)-1]] {
			t.Fatalf("path from %d does not terminate at an outlet", start)
		}
		for i := 1; i < len(path); i++ {
			if !areNeighbors8(terrain.Config.Width, terrain.Config.Height, int(path[i-1]), int(path[i])) {
				t.Fatalf("path from %d jumps from %d to %d", start, path[i-1], path[i])
			}
		}
	}
}

func TestAccumulationIsMonotonicDownstream(t *testing.T) {
	t.Parallel()
	terrain, err := New(smallConfig(7))
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range terrain.Flow.Receiver {
		if r < 0 {
			continue
		}
		if terrain.Accumulation[i] < 1 {
			t.Fatalf("cell %d has accumulation %g", i, terrain.Accumulation[i])
		}
		if terrain.Accumulation[r] <= terrain.Accumulation[i] {
			t.Fatalf("accumulation decreases at %d -> %d", i, r)
		}
	}
}

func TestSeedBuildsIndependentHydrology(t *testing.T) {
	t.Parallel()
	a, err := New(smallConfig(42))
	if err != nil {
		t.Fatal(err)
	}
	aAgain, err := New(smallConfig(42))
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(smallConfig(43))
	if err != nil {
		t.Fatal(err)
	}
	if b.Flow.Seed != 43 {
		t.Fatalf("flow network carries seed %d, want 43", b.Flow.Seed)
	}
	for i := range a.Flow.Receiver {
		if a.Flow.Receiver[i] != aAgain.Flow.Receiver[i] {
			t.Fatalf("same seed changed receiver at %d", i)
		}
	}
	changedReceivers, changedHeights := 0, 0
	for i := range a.Flow.Receiver {
		if a.Flow.Receiver[i] != b.Flow.Receiver[i] {
			changedReceivers++
		}
		if absFloat(a.Initial[i]-b.Initial[i]) > 1e-7 {
			changedHeights++
		}
	}
	minChanged := len(a.Flow.Receiver) / 10
	if changedReceivers < minChanged || changedHeights < minChanged {
		t.Fatalf("seed change reused too much state: receivers=%d heights=%d minimum=%d",
			changedReceivers, changedHeights, minChanged)
	}
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
