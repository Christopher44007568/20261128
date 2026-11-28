package scatter_test

import (
	"math"
	"testing"

	"vegscatter/internal/road"
	"vegscatter/internal/scatter"
	"vegscatter/internal/terrain"
)

const size = 512.0

func buildRoad(offset float64) *road.Road {
	return road.New(7, 6,
		[2]float64{size * 0.05, size * 0.30 + offset},
		[2]float64{size * 0.35, size * 0.42 + offset},
		[2]float64{size * 0.60, size * 0.38 + offset},
		[2]float64{size * 0.80, size * 0.55 + offset},
		[2]float64{size * 0.96, size * 0.62 + offset},
	)
}

func newScatterer(seed int64, rd *road.Road) *scatter.Scatterer {
	return scatter.New(seed, terrain.New(seed), rd, scatter.DefaultParams())
}

// Trees must never land on water or on the road.
func TestPlacementRules(t *testing.T) {
	sc := newScatterer(42, buildRoad(0))
	insts := sc.Instances(size)
	if len(insts) == 0 {
		t.Fatal("no instances scattered")
	}
	for _, in := range insts {
		if sc.Ter.IsWater(in.X, in.Y) {
			t.Fatalf("instance on water at (%.1f, %.1f)", in.X, in.Y)
		}
		if sc.Road.OnRoad(in.X, in.Y) {
			t.Fatalf("instance on road at (%.1f, %.1f)", in.X, in.Y)
		}
	}
}

// The same seed must reproduce identical output.
func TestDeterministic(t *testing.T) {
	a := newScatterer(7, buildRoad(0)).Instances(size)
	b := newScatterer(7, buildRoad(0)).Instances(size)
	if len(a) != len(b) {
		t.Fatalf("instance count differs: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("instance %d differs: %+v vs %+v", i, a[i], b[i])
		}
	}
}

// Moving the road must recompute only affected chunks and leave every
// instance in untouched chunks bit-identical.
func TestIncrementalRoadMove(t *testing.T) {
	seed := int64(42)
	sc := newScatterer(seed, buildRoad(0))
	before := sc.Instances(size)
	total := sc.Recomputed

	cs := sc.Params.ChunkSize
	chunkOf := func(x, y float64) [2]int {
		return [2]int{int(math.Floor(x / cs)), int(math.Floor(y / cs))}
	}
	beforeByChunk := map[[2]int][]scatter.Instance{}
	for _, in := range before {
		k := chunkOf(in.X, in.Y)
		beforeByChunk[k] = append(beforeByChunk[k], in)
	}

	newRoad := buildRoad(size * 0.14)
	affected := sc.Road.AffectedChunks(cs)
	for k := range newRoad.AffectedChunks(cs) {
		affected[k] = struct{}{}
	}
	invalidated := sc.MoveRoad(newRoad)
	if invalidated != len(affected) {
		t.Fatalf("invalidated %d chunks, want %d", invalidated, len(affected))
	}

	after := sc.Instances(size)
	if sc.Recomputed != invalidated {
		t.Fatalf("recomputed %d chunks, want %d", sc.Recomputed, invalidated)
	}
	if sc.Recomputed >= total {
		t.Fatalf("recomputed %d chunks, full recompute is %d", sc.Recomputed, total)
	}
	for _, in := range after {
		k := chunkOf(in.X, in.Y)
		if _, touched := affected[k]; touched {
			continue
		}
		found := false
		for _, old := range beforeByChunk[k] {
			if old == in {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("instance at (%.1f, %.1f) changed in untouched chunk %v", in.X, in.Y, k)
		}
	}
	for _, in := range after {
		if sc.Ter.IsWater(in.X, in.Y) || sc.Road.OnRoad(in.X, in.Y) {
			t.Fatalf("placement violation after move at (%.1f, %.1f)", in.X, in.Y)
		}
	}
}

// Steep terrain must produce some floating-root flags so the error map
// has something to show, but most instances should be healthy.
func TestFloatingRootDetection(t *testing.T) {
	sc := newScatterer(42, buildRoad(0))
	insts := sc.Instances(size)
	bad := 0
	for _, in := range insts {
		if in.FloatingRoot {
			bad++
			if in.RootDelta <= sc.Params.RootTol {
				t.Fatalf("flagged instance below tolerance: delta=%.2f", in.RootDelta)
			}
		}
	}
	if bad == 0 {
		t.Fatal("no floating-root instances detected on steep terrain")
	}
	if float64(bad) > float64(len(insts))*0.2 {
		t.Fatalf("too many floating-root instances: %d/%d", bad, len(insts))
	}
}
