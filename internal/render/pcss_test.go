package render

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestPenumbraGrowsWithBlockerDistance(t *testing.T) {
	nearContact := PenumbraWorld(10, 9, 3.2)
	farFromReceiver := PenumbraWorld(10, 5, 3.2)
	if !(nearContact < farFromReceiver) {
		t.Fatalf("penumbra did not grow: contact=%g far=%g", nearContact, farFromReceiver)
	}
	if got := PenumbraWorld(10, 10, 3.2); got != 0 {
		t.Fatalf("contact penumbra = %g, want 0", got)
	}
}

func TestPoissonKernelIsDistributedAndRotatable(t *testing.T) {
	kernel := PoissonDisk(64, 1234)
	if len(kernel) != 64 {
		t.Fatalf("kernel length = %d, want 64", len(kernel))
	}
	minDist := math.Inf(1)
	for i, p := range kernel {
		if r := math.Hypot(p.X, p.Y); r > 1.000001 {
			t.Fatalf("sample %d outside unit disk: r=%g", i, r)
		}
		for j := 0; j < i; j++ {
			d := math.Hypot(p.X-kernel[j].X, p.Y-kernel[j].Y)
			minDist = math.Min(minDist, d)
		}
	}
	if minDist < 0.02 {
		t.Fatalf("kernel samples are too clustered: min distance=%g", minDist)
	}
	a := rotateSample(kernel[10], 0.4)
	b := rotateSample(kernel[10], 1.1)
	if math.Hypot(a.X-b.X, a.Y-b.Y) < 1e-6 {
		t.Fatal("rotation did not change the sample")
	}
	if sampleAngle(7) == sampleAngle(8) {
		t.Fatal("per-pixel rotation hashes collided for test seeds")
	}
}

func TestBlockerSearchSamplesDepthMap(t *testing.T) {
	sm := &ShadowMap{Res: 64, Extent: 8}
	sm.Depth = make([]float64, sm.Res*sm.Res)
	for i := range sm.Depth {
		sm.Depth[i] = math.Inf(1)
	}
	for y := 16; y < 48; y++ {
		for x := 16; x < 48; x++ {
			sm.Depth[y*sm.Res+x] = 5
		}
	}
	avg, count := sm.blockerSearch(0.5, 0.5, 10, 0.12, 0.3, 0.01)
	if count != len(blockerKernel) {
		t.Fatalf("blockers = %d, want %d", count, len(blockerKernel))
	}
	if math.Abs(avg-5) > 1e-9 {
		t.Fatalf("average blocker depth = %g, want 5", avg)
	}
}

func TestPCSSProducesPenumbraWhereHardLightIsBinary(t *testing.T) {
	scene := Scene{
		Boxes:    []Box{box(-1, 0, -1, 1, 2, 1, Color{0.5, 0.5, 0.5})},
		LightDir: V3{0.53, -1, 0.37}.Normalize(), LightRadius: 3.2,
	}
	sm := NewShadowMap(V3{0, 1, 0}, scene.LightDir, 256, 10)
	sm.BuildParallel(scene)
	hard := DefaultShadowSettings(HardShadow)
	soft := DefaultShadowSettings(PCSSShadow)
	var softPartial, hardPartial int
	for i := 0; i < 220; i++ {
		x := -3.5 + 7*float64(i)/219
		p := V3{x, 0, 1.0}
		n := V3{0, 1, 0}
		h := sm.Visibility(scene, p, n, hard, uint32(i+1))
		s := sm.Visibility(scene, p, n, soft, uint32(i+1))
		if h > 0.01 && h < 0.99 {
			hardPartial++
		}
		if s > 0.01 && s < 0.99 {
			softPartial++
		}
	}
	if hardPartial != 0 {
		t.Fatalf("analytic hard light produced %d partial edge samples", hardPartial)
	}
	if softPartial < 8 {
		t.Fatalf("PCSS produced only %d partial penumbra samples", softPartial)
	}
}

func TestContactShadowHasNoLitHoles(t *testing.T) {
	scene := Scene{
		Boxes:    []Box{box(-2, 0, -2, 2, 2, 2, Color{0.5, 0.5, 0.5})},
		LightDir: V3{0.4, -1, 0.3}.Normalize(), LightRadius: 2.0,
	}
	sm := NewShadowMap(V3{0, 1, 0}, scene.LightDir, 192, 9)
	sm.BuildParallel(scene)
	cfg := DefaultShadowSettings(PCSSShadow)
	for i := 0; i < 48; i++ {
		x := -1.7 + 3.4*float64(i)/47
		p := V3{x, 0, 0}
		if v := sm.Visibility(scene, p, V3{0, 1, 0}, cfg, uint32(i*7+3)); v > 1e-9 {
			t.Fatalf("lit hole at contact sample x=%g: visibility=%g", x, v)
		}
	}
}

func TestBuildResultsWritesThreeGroups(t *testing.T) {
	dir := t.TempDir()
	results, err := BuildResults(ResultOptions{
		OutputDir: dir, Width: 128, Height: 80, ShadowRes: 96, Samples: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if results.Hard.Bounds().Dx() != 128 || results.Soft.Bounds().Dx() != 128 {
		t.Fatal("hard/soft output dimensions are wrong")
	}
	if len(results.Motion) != 4 {
		t.Fatalf("motion frame count = %d, want 4", len(results.Motion))
	}
	for _, name := range []string{"hard_light.png", "soft_light.png", "occluder_motion.png"} {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.Decode(f); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}
}
