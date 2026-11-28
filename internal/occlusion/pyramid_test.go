package occlusion

import (
	"math"
	"testing"

	"occlusiondemo/internal/render"
)

func TestPyramidKeepsFarthestDepthPerTile(t *testing.T) {
	depth := []float32{1, 4, 2, 3, 8, 7, 6, 5, 9, 10, 11, 12, 13, 14, 15, 16}
	pyramid := BuildPyramid(depth, 4, 4)
	if got, want := pyramid.Levels[0].Data[1], float32(4); got != want {
		t.Fatalf("level 0 copy = %v, want %v", got, want)
	}
	if got, want := pyramid.Levels[1].Data[0], float32(8); got != want {
		t.Fatalf("level 1 tile max = %v, want %v", got, want)
	}
	if got, want := pyramid.Levels[2].Data[0], float32(16); got != want {
		t.Fatalf("level 2 tile max = %v, want %v", got, want)
	}
}

func TestOpaqueTileCullsFullyCoveredBox(t *testing.T) {
	width, height := 16, 16
	depth := make([]float32, width*height)
	for i := range depth {
		depth[i] = 5
	}
	pyramid := BuildPyramid(depth, width, height)
	candidates := []Candidate{{
		ID:     1,
		Bounds: render.ScreenBox{MinX: 4, MinY: 4, MaxX: 11, MaxY: 11, NearZ: 10},
		NearZ:  10,
	}}
	results, stats := pyramid.CullBatch(candidates, 0)
	if !results[0].Culled {
		t.Fatalf("expected fully covered candidate to be culled: %+v", results[0])
	}
	if stats.TileSamples == 0 {
		t.Fatal("expected depth tile samples")
	}
}

func TestThinPoleCannotCullBoxBehindIt(t *testing.T) {
	width, height := 24, 24
	depth := make([]float32, width*height)
	for i := range depth {
		depth[i] = 80
	}
	for y := 0; y < height; y++ {
		depth[y*width+11] = 3
	}
	pyramid := BuildPyramid(depth, width, height)

	// The object projects entirely onto the pole before screen-space padding.
	candidates := []Candidate{{
		ID:     7,
		Bounds: render.ScreenBox{MinX: 11, MinY: 9, MaxX: 11, MaxY: 14, NearZ: 12},
		NearZ:  12,
	}}
	results, _ := pyramid.CullBatch(candidates, 0)
	if results[0].Culled {
		t.Fatal("thin pole must not cull the object behind it")
	}
}

func TestBatchSharesTileDepthReads(t *testing.T) {
	width, height := 32, 32
	depth := make([]float32, width*height)
	for i := range depth {
		depth[i] = float32(math.Inf(1))
	}
	pyramid := BuildPyramid(depth, width, height)
	const count = 64
	candidates := make([]Candidate, count)
	for i := range candidates {
		candidates[i] = Candidate{
			ID:     i,
			Bounds: render.ScreenBox{MinX: 8, MinY: 8, MaxX: 15, MaxY: 15, NearZ: 10},
			NearZ:  10,
		}
	}
	_, stats := pyramid.CullBatch(candidates, 0)
	if stats.CellChecks != count*stats.TileSamples {
		t.Fatalf("cell checks = %d, want one per candidate per shared tile (%d)",
			stats.CellChecks, count*stats.TileSamples)
	}
	if stats.TileSamples >= stats.CellChecks {
		t.Fatal("batch did not share tile depth reads")
	}
}
