package rock_test

import (
	"math"
	"testing"

	"rocklod/internal/render"
	"rocklod/internal/rock"
)

func TestBuildSetHasThreeGroundedLODs(t *testing.T) {
	for _, seed := range []uint64{1, 42, 99} {
		set, err := rock.BuildSet(rock.DefaultPrototype(seed))
		if err != nil {
			t.Fatal(err)
		}
		if len(set.Levels) != 3 {
			t.Fatalf("seed %d: expected 3 levels, got %d", seed, len(set.Levels))
		}
		wantTriangles := []int{5120, 1280, 320}
		for i, level := range set.Levels {
			if level.Mesh.TriangleCount() != wantTriangles[i] {
				t.Fatalf("seed %d LOD %d: triangles %d, want %d", seed, i, level.Mesh.TriangleCount(), wantTriangles[i])
			}
			if math.Abs(level.Mesh.Bounds.Min.Y) > 1e-8 {
				t.Fatalf("seed %d LOD %d floats above ground: min y %.12f", seed, i, level.Mesh.Bounds.Min.Y)
			}
			if math.Hypot(level.Mesh.Contact.Center.X, level.Mesh.Contact.Center.Z) > 1e-8 {
				t.Fatalf("seed %d LOD %d contact drifted: %v", seed, i, level.Mesh.Contact.Center)
			}
			for _, vertex := range level.Mesh.Vertices {
				if vertex.Distance(set.Sphere.Center) > set.Sphere.Radius+1e-8 {
					t.Fatalf("seed %d LOD %d vertex outside shared bounding sphere", seed, i)
				}
			}
		}
		if spread := set.ContactSpread(); spread > 1e-8 {
			t.Fatalf("seed %d contact spread %.12f", seed, spread)
		}
	}
}

func TestSilhouetteErrorGrowsWithSimplification(t *testing.T) {
	set, err := rock.BuildSet(rock.DefaultPrototype(42))
	if err != nil {
		t.Fatal(err)
	}
	camera := render.SampleCamera(set.Sphere, 3.8, 0.62, 0.28)
	camera.FOVY = 36
	ref := render.RenderSilhouette(&set.Levels[0].Mesh, camera, 306, 158)
	prev := 0.0
	for i := range set.Levels {
		mask := render.RenderSilhouette(&set.Levels[i].Mesh, camera, 306, 158)
		diff := render.CompareSilhouettes(ref, mask)
		if i == 0 && diff.Error > 1e-12 {
			t.Fatalf("source silhouette compared to itself has error %.12f", diff.Error)
		}
		if i > 0 && diff.Error < prev {
			t.Fatalf("LOD %d error %.5f is below previous LOD error %.5f", i, diff.Error, prev)
		}
		prev = diff.Error
	}
}

func TestSelectorUsesHysteresis(t *testing.T) {
	s := rock.DefaultSelector()
	cases := []struct {
		ratio float64
		want  int
	}{
		{ratio: 3.0, want: 0},
		{ratio: 3.4, want: 1},
		{ratio: 3.2, want: 1},
		{ratio: 2.8, want: 0},
		{ratio: 7.0, want: 1},
		{ratio: 7.0, want: 2},
		{ratio: 6.1, want: 2},
		{ratio: 5.9, want: 1},
	}
	for _, tc := range cases {
		if got := s.Update(tc.ratio, 1); got != tc.want {
			t.Fatalf("ratio %.2f: LOD %d, want %d", tc.ratio, got, tc.want)
		}
	}
}

func TestRendererWritesVisiblePixels(t *testing.T) {
	set, err := rock.BuildSet(rock.DefaultPrototype(42))
	if err != nil {
		t.Fatal(err)
	}
	camera := render.SampleCamera(set.Sphere, 3.4, 0.62, 0.28)
	canvas := render.RenderRock(render.SceneOptions{
		Mesh:          &set.Levels[0].Mesh,
		Bounds:        set.Sphere,
		Camera:        camera,
		Width:         160,
		Height:        120,
		Supersample:   1,
		ShowBounds:    true,
		ShadowEnabled: true,
	})
	if canvas.W != 160 || canvas.H != 120 {
		t.Fatalf("unexpected canvas size %dx%d", canvas.W, canvas.H)
	}
	nonBackground := 0
	for y := 0; y < canvas.H; y++ {
		for x := 0; x < canvas.W; x++ {
			c := canvas.At(x, y)
			if c.R > 35 || c.G > 35 || c.B > 35 {
				nonBackground++
			}
		}
	}
	if nonBackground < 500 {
		t.Fatalf("renderer produced too few visible pixels: %d", nonBackground)
	}
}
