package terrain

import "testing"

func TestFixedBudgetMatchesIncrementalSteps(t *testing.T) {
	t.Parallel()
	cfg := smallConfig(1234)
	cfg.Iterations = 9
	oneShot, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	incremental, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	oneShot.ErodeFixed(cfg.Iterations)
	for i := 0; i < cfg.Iterations; i++ {
		incremental.Step()
	}
	if oneShot.CompletedIterations != cfg.Iterations || incremental.CompletedIterations != cfg.Iterations {
		t.Fatalf("completed iterations: one-shot=%d incremental=%d", oneShot.CompletedIterations, incremental.CompletedIterations)
	}
	for i := range oneShot.Heights {
		if oneShot.Heights[i] != incremental.Heights[i] {
			t.Fatalf("height %d differs between one-shot and incremental: %g != %g",
				i, oneShot.Heights[i], incremental.Heights[i])
		}
	}
}

func TestErosionIsLocalAndProducesBothCutAndFill(t *testing.T) {
	t.Parallel()
	cfg := smallConfig(2026)
	cfg.Iterations = 10
	terrain, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	terrain.ErodeFixed(cfg.Iterations)
	total := cfg.Width * cfg.Height
	if terrain.ChangedCells == 0 {
		t.Fatal("erosion did not change any cells")
	}
	if terrain.ChangedCells >= total {
		t.Fatalf("erosion touched the entire grid: %d of %d cells", terrain.ChangedCells, total)
	}
	changes := terrain.SummarizeChanges()
	if changes.ErodedCells == 0 || changes.DepositedCells == 0 {
		t.Fatalf("expected both erosion and deposition, got %+v", changes)
	}
}

func TestZeroBudgetIsAnExactNoOp(t *testing.T) {
	t.Parallel()
	cfg := smallConfig(99)
	terrain, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	before := append([]float64(nil), terrain.Heights...)
	terrain.ErodeFixed(0)
	if terrain.CompletedIterations != 0 {
		t.Fatalf("zero budget advanced %d iterations", terrain.CompletedIterations)
	}
	for i := range before {
		if before[i] != terrain.Heights[i] {
			t.Fatalf("zero budget changed cell %d", i)
		}
	}
}
