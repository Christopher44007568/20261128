package demo

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestReferenceAndFixedOnlyDifferByQuantization(t *testing.T) {
	scene := DefaultScene()
	reference := RenderReference(scene, DefaultCameraX, 0, DefaultWidth, DefaultHeight)
	fixedImage := RenderFixed(scene, DefaultCameraX, 0, DefaultWidth, DefaultHeight)

	maximum := MaxChannelDifference(reference, fixedImage)
	if maximum > 1e-5 {
		t.Fatalf("max channel difference = %g, want <= 1e-5", maximum)
	}
	if maximum == 0 {
		t.Fatal("expected a small non-zero difference from Q16.16 rounding")
	}
}

func TestSweepBrightnessIsContinuous(t *testing.T) {
	report := RunSweep(
		DefaultScene(), DefaultCameraX, 0,
		DefaultWidth, DefaultHeight,
		DefaultProbeX, DefaultProbeY,
		DefaultSweepFrames, DefaultSweepSpan,
	)
	if report.PermanentScanlineDetected {
		t.Fatal("permanent scanline detected")
	}
	if report.DistinctFixedCoverages != DefaultSweepFrames {
		t.Fatalf("distinct fixed coverages = %d, want %d",
			report.DistinctFixedCoverages, DefaultSweepFrames)
	}
	if report.ReferenceSpan < 0.69 {
		t.Fatalf("reference span = %g, want at least 0.69", report.ReferenceSpan)
	}
	if math.Abs(report.FixedSpan-report.ReferenceSpan) > 2e-5 {
		t.Fatalf("fixed span = %g, reference span = %g",
			report.FixedSpan, report.ReferenceSpan)
	}
	if report.MaxCoverageError > 1e-5 {
		t.Fatalf("max coverage error = %g, want <= 1e-5", report.MaxCoverageError)
	}
	if report.MaxFrameLumaStep > 0.01 {
		t.Fatalf("max frame luma step = %g, want <= 0.01", report.MaxFrameLumaStep)
	}
	for i := 1; i < len(report.Frames); i++ {
		if report.Frames[i].FixedLuma <= report.Frames[i-1].FixedLuma {
			t.Fatalf("frame %d luma did not increase: %g <= %g",
				i, report.Frames[i].FixedLuma, report.Frames[i-1].FixedLuma)
		}
	}
}

func TestTopLeftBoundaryProbes(t *testing.T) {
	probes := TopLeftBoundaryProbes(DefaultScene(), DefaultCameraX, 0)
	if len(probes) != 6 {
		t.Fatalf("got %d probes, want 6", len(probes))
	}
	for _, probe := range probes {
		if !probe.Pass {
			t.Errorf("probe %q: inside = %v, expected %v",
				probe.Name, probe.Inside, probe.Expected)
		}
	}
}

func TestDifferenceHeatmapIsVisibleAndBounded(t *testing.T) {
	scene := DefaultScene()
	reference := RenderReference(scene, DefaultCameraX, 0, DefaultWidth, DefaultHeight)
	fixedImage := RenderFixed(scene, DefaultCameraX, 0, DefaultWidth, DefaultHeight)
	difference := Difference(reference, fixedImage, 1<<20)
	maximum := 0.0
	for _, value := range difference.RGB {
		if value < 0 || value > 1 {
			t.Fatalf("difference channel %g outside [0, 1]", value)
		}
		maximum = math.Max(maximum, value)
	}
	if maximum < 0.5 {
		t.Fatalf("difference heat map max = %g, want at least 0.5", maximum)
	}
}

func TestWritePNG(t *testing.T) {
	image := NewFloatImage(17, 11)
	for i := range image.RGB {
		image.RGB[i] = float64(i%17) / 16
	}
	path := filepath.Join(t.TempDir(), "nested", "image.png")
	if err := WritePNG(path, image); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := decoded.Bounds().Size(); got.X != 17 || got.Y != 11 {
		t.Fatalf("decoded size = %v, want (17, 11)", got)
	}
}
