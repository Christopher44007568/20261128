package icecrack

import (
	"bytes"
	"math"
	"testing"
)

func TestLakeGeometry(t *testing.T) {
	rng := NewRng(11)
	lake := GenLake(120, rng)
	if lake.InsideCt == 0 {
		t.Fatal("lake rasterized to no cells")
	}
	// Every inside cell must have a finite shore distance and be reachable.
	for k := 0; k < lake.N*lake.N; k++ {
		if lake.Inside[k] && lake.Dist[k] < 0 {
			t.Fatalf("inside cell %d unreachable from shore", k)
		}
		if !lake.Inside[k] && lake.Dist[k] != -2 {
			t.Fatalf("outside cell %d marked with distance", k)
		}
	}
	shoreCells := 0
	for k := range lake.Shore {
		if lake.Shore[k] {
			shoreCells++
		}
	}
	if shoreCells == 0 {
		t.Fatal("no shore cells detected")
	}
}

func TestNetworkInvariants(t *testing.T) {
	for _, seed := range []uint64{1, 2, 7, 42, 99, 12345} {
		w := NewWorld(160, seed)
		if err := w.Validate(); err != nil {
			t.Fatalf("seed %d validation: %v", seed, err)
		}

		for k := 0; k < w.N*w.N; k++ {
			if w.Crack[k] && !w.Lake.Inside[k] {
				t.Fatalf("seed %d: crack crosses shore at %d", seed, k)
			}
			if w.Crack[k] && (w.Depth[k] <= 0 || w.Depth[k] > 1) {
				t.Fatalf("seed %d: bad depth %v at %d", seed, w.Depth[k], k)
			}
			if w.Through[k] && w.Depth[k] < 1 {
				t.Fatalf("seed %d: through cell without full depth at %d", seed, k)
			}
		}

		coll := w.CollidableSurface()
		if !coll.Connected || coll.Count == 0 {
			t.Fatalf("seed %d: collidable surface invalid", seed)
		}
		// Every through-thickness cell must be non-collidable.
		for k := 0; k < w.N*w.N; k++ {
			if w.Through[k] && coll.Mask[k] {
				t.Fatalf("seed %d: penetrated cell still collidable at %d", seed, k)
			}
		}
	}
}

func TestCracksRespectShoreAndTerminate(t *testing.T) {
	for _, seed := range []uint64{42, 7, 99, 12345} {
		w := NewWorld(200, seed)
		shoreHits := 0
		for k := 0; k < w.N*w.N; k++ {
			if w.Crack[k] {
				if !w.Lake.Inside[k] {
					t.Fatalf("seed %d: crack escaped the lake at %d", seed, k)
				}
				if w.Lake.Shore[k] {
					shoreHits++
				}
			}
		}
		if shoreHits == 0 {
			t.Fatalf("seed %d: no crack terminates at the shore", seed)
		}
	}
}

func TestDepthProfile(t *testing.T) {
	w := NewWorld(180, 42)
	shallow, deep := 0, 0
	for k := 0; k < w.N*w.N; k++ {
		if !w.Crack[k] {
			continue
		}
		if w.Depth[k] < 0.5 {
			shallow++
		}
		if w.Depth[k] >= 1 {
			deep++
		}
	}
	if shallow == 0 {
		t.Fatal("expected a population of shallow cracks")
	}
	if deep >= w.CrackCells/2 {
		t.Fatalf("too many full-penetration cells: %d/%d", deep, w.CrackCells)
	}
}

func TestDeterminismAndRegeneration(t *testing.T) {
	a := NewWorld(140, 42)
	b := NewWorld(140, 42)
	c := NewWorld(140, 43)

	same := true
	different := false
	for k := 0; k < a.N*a.N; k++ {
		if a.Crack[k] != b.Crack[k] || a.Depth[k] != b.Depth[k] {
			same = false
		}
		if a.Crack[k] != c.Crack[k] {
			different = true
		}
	}
	if !same {
		t.Fatal("same seed produced different networks")
	}
	if !different {
		t.Fatal("different seed produced an identical network")
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("regenerated world invalid: %v", err)
	}
}

func TestStressField(t *testing.T) {
	w := NewWorld(120, 5)
	for k := 0; k < w.N*w.N; k++ {
		if !w.Lake.Inside[k] {
			continue
		}
		if w.Stress.Angle[k] < 0 || w.Stress.Angle[k] >= 2*math.Pi {
			t.Fatalf("angle out of range at %d: %v", k, w.Stress.Angle[k])
		}
		if w.Stress.Magnitude[k] <= 0 || w.Stress.Magnitude[k] > 1 {
			t.Fatalf("magnitude out of range at %d: %v", k, w.Stress.Magnitude[k])
		}
	}
}

func TestRenderersProduceContent(t *testing.T) {
	w := NewWorld(100, 21)
	r := NewRenderer(w)
	surface := r.RenderSurface()
	depth := r.RenderDepthMap()
	fracture := r.RenderFracture(20)
	collision := r.RenderCollision(w.CollidableSurface())
	if surface.Bounds().Dx() != w.N || depth.Bounds().Dy() != w.N {
		t.Fatal("renderer has wrong dimensions")
	}
	if fracture.Bounds().Dx() != 41 {
		t.Fatalf("fracture zoom size = %d, want 41", fracture.Bounds().Dx())
	}
	if collision.Bounds().Dx() != w.N {
		t.Fatal("collision render has wrong dimensions")
	}
	var buf bytes.Buffer
	if err := WritePNG(&buf, surface); err != nil || buf.Len() == 0 {
		t.Fatalf("PNG encoding failed: %v", err)
	}
}
