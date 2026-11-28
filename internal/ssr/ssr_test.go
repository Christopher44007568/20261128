package ssr

import (
	"math"
	"testing"
)

func testFrame(t *testing.T, w, h int, cam *Camera, opts RenderOptions) *Frame {
	t.Helper()
	scene := DefaultScene()
	return RenderFrame(scene, cam, w, h, opts)
}

func heroTestCam() *Camera {
	hero := HeroCamera()
	return NewCamera(hero.Eye, hero.Target, 1.05, 880.0/550.0)
}

// TestThicknessGuardFires verifies that the thickness guard rejects rays
// which would otherwise snap onto the thin foreground slab. Relaxing the
// thickness tolerance must reduce the guard-rejection count and admit more
// hits in the slab's screen region.
func TestThicknessGuardFires(t *testing.T) {
	cam := heroTestCam()
	cfg := DefaultMarchConfig()

	strict := testFrame(t, 320, 200, cam, RenderOptions{EnableSSR: true, Cfg: cfg})
	looseCfg := cfg
	looseCfg.Thickness = 6.0
	loose := testFrame(t, 320, 200, cam, RenderOptions{EnableSSR: true, Cfg: looseCfg})

	strictStats := ComputeStats(strict)
	looseStats := ComputeStats(loose)

	if strictStats.GuardRejects == 0 {
		t.Fatalf("expected thickness guard rejections with tolerance %.2f, got 0", cfg.Thickness)
	}
	if looseStats.GuardRejects >= strictStats.GuardRejects {
		t.Fatalf("loose thickness should reduce guard rejects: strict=%d loose=%d",
			strictStats.GuardRejects, looseStats.GuardRejects)
	}
	if looseStats.Hits <= strictStats.Hits {
		t.Fatalf("loose thickness should admit more hits: strict=%d loose=%d",
			strictStats.Hits, looseStats.Hits)
	}
}

// TestOffScreenFallback ensures rays that leave the screen are classified as
// FallbackOffScreen rather than silently dropped, and still shade via env.
func TestOffScreenFallback(t *testing.T) {
	cam := heroTestCam()
	f := testFrame(t, 320, 200, cam, RenderOptions{EnableSSR: true, Cfg: DefaultMarchConfig()})
	st := ComputeStats(f)
	if st.OffScreen == 0 {
		t.Fatalf("expected off-screen fallback pixels in a reflective floor scene")
	}
	for i, reason := range f.MaskReason {
		if reason == FallbackOffScreen {
			if f.Composite[i].Len() == 0 {
				t.Fatalf("off-screen pixel %d produced black composite", i)
			}
			return
		}
	}
}

// TestEnvReflectionIndependentOfSSR checks that disabling SSR never produces
// black reflections and does not depend on screen-space buffers: every
// reflective pixel still gets a finite, non-zero environment contribution.
func TestEnvReflectionIndependentOfSSR(t *testing.T) {
	cam := heroTestCam()
	cfg := DefaultMarchConfig()
	on := testFrame(t, 320, 200, cam, RenderOptions{EnableSSR: true, Cfg: cfg})
	off := testFrame(t, 320, 200, cam, RenderOptions{EnableSSR: false, Cfg: cfg})

	for i := range off.EnvOnly {
		for _, v := range []float64{off.EnvOnly[i].X, off.EnvOnly[i].Y, off.EnvOnly[i].Z} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("env-only pixel %d contains non-finite value", i)
			}
		}
		if !off.GBuffer.Hit[i] {
			continue
		}
		if off.EnvOnly[i].Len() == 0 {
			t.Fatalf("env-only reflective pixel %d is black with SSR off", i)
		}
		// With SSR off the composite must equal the environment-only path.
		if off.Composite[i] != off.EnvOnly[i] {
			t.Fatalf("SSR-off composite diverged from env-only at pixel %d", i)
		}
	}

	// Env-only images must be identical between the two render options.
	diff := 0
	for i := range off.EnvOnly {
		if on.EnvOnly[i] != off.EnvOnly[i] {
			diff++
		}
	}
	if diff != 0 {
		t.Fatalf("env-only path changed when SSR was toggled: %d differing pixels", diff)
	}
}

// TestDeterministicOutput guards against frame-to-frame randomness leaking
// into the marching results for a fixed frame index.
func TestDeterministicOutput(t *testing.T) {
	cam := heroTestCam()
	cfg := DefaultMarchConfig()
	a := testFrame(t, 256, 160, cam, RenderOptions{EnableSSR: true, Frame: 3, Cfg: cfg})
	b := testFrame(t, 256, 160, cam, RenderOptions{EnableSSR: true, Frame: 3, Cfg: cfg})
	for i := range a.Composite {
		if a.Composite[i] != b.Composite[i] || a.MaskReason[i] != b.MaskReason[i] {
			t.Fatalf("non-deterministic output at pixel %d", i)
		}
	}
}

// TestMarchReasonCoverage exercises every fallback category at least once.
func TestMarchReasonCoverage(t *testing.T) {
	cam := heroTestCam()
	f := testFrame(t, 320, 200, cam, RenderOptions{EnableSSR: true, Cfg: DefaultMarchConfig()})
	seen := map[int]bool{}
	for _, reason := range f.MaskReason {
		seen[reason] = true
	}
	required := []int{FallbackNone, FallbackOffScreen, FallbackMaxSteps, FallbackNonReflect}
	for _, r := range required {
		if !seen[r] {
			t.Fatalf("expected fallback category %d to occur in the frame", r)
		}
	}
}
