package glass

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestRenderPreservesDepthStackAndCumulativeColor(t *testing.T) {
	cover := NewRotatedRect(Vec2{X: 0.5, Y: 0.5}, 2, 2, 0)
	scene := Scene{Layers: []Layer{
		{
			Name:       "blue",
			Shape:      cover,
			ZNear:      0.2,
			ZFar:       0.3,
			Absorption: RGB{R: 2, G: 0.5, B: 0.1},
		},
		{
			Name:       "green",
			Shape:      cover,
			ZNear:      0.6,
			ZFar:       0.7,
			Absorption: RGB{R: 1.5, G: 0.1, B: 1.2},
		},
	}}
	opts := RenderOptions{Width: 16, Height: 12, Samples: 2}
	frame, err := RenderScene(&scene, opts)
	if err != nil {
		t.Fatal(err)
	}
	want := RGB{R: 2*0.1 + 1.5*0.1, G: 0.5*0.1 + 0.1*0.1, B: 0.1*0.1 + 1.2*0.1}.ExpNeg()
	for i, pixel := range frame.Pixels {
		if pixel.Count != 2 {
			t.Fatalf("pixel %d layer count=%d, want 2", i, pixel.Count)
		}
		if diff := maxChannelDiff(pixel.Color, want); diff > 1e-12 {
			t.Fatalf("pixel %d cumulative color differs by %.3g", i, diff)
		}
		if maxChannelDiff(pixel.Color, pixel.SingleLayer) <= 0.01 {
			t.Fatalf("pixel %d single-layer model unexpectedly matches cumulative model", i)
		}
	}
}

func TestThinFilamentSurvivesRasterization(t *testing.T) {
	demo := NewDemoScene()
	opts := RenderOptions{Width: 384, Height: 256, Samples: 6}
	frame, err := RenderScene(demo.Scene, opts)
	if err != nil {
		t.Fatal(err)
	}
	coverage, err := MeasureLayerCoverage(demo.Scene, demo.ThinLayer, opts)
	if err != nil {
		t.Fatal(err)
	}
	if coverage.CoveredPixels == 0 || coverage.MaxPixelCoverage < 0.25 {
		t.Fatalf("fine filament vanished from raster: %+v", coverage)
	}
	if int(coverage.AreaCoverage*float64(opts.Width*opts.Height)) < 1 {
		t.Fatalf("fine filament has no raster area: %+v", coverage)
	}

	x := int(demo.FilamentPoint.X * float64(opts.Width))
	y := int(demo.FilamentPoint.Y * float64(opts.Height))
	pixel, ok := frame.PixelAt(x, y)
	if !ok {
		t.Fatal("filament pixel is outside frame")
	}
	if pixel.HitMask&(uint64(1)<<uint(demo.ThinLayer)) == 0 {
		t.Fatal("filament layer did not hit its center pixel")
	}
}

func TestDemoStatsPassAllChecks(t *testing.T) {
	demo := NewDemoScene()
	opts := RenderOptions{Width: 384, Height: 256, Samples: 6}
	frame, err := RenderScene(demo.Scene, opts)
	if err != nil {
		t.Fatal(err)
	}
	stats := BuildStats(demo, frame, opts)
	if !stats.AllChecksPass() {
		for _, check := range stats.Checks {
			if !check.Pass {
				t.Errorf("failed check %s: %s", check.Name, check.Detail)
			}
		}
	}
	if stats.MaxLayerCount < 2 {
		t.Fatalf("layer count map lost overlap: max=%d", stats.MaxLayerCount)
	}
	if stats.Difference.MaxAbsolute <= 0.1 || stats.Difference.ChangedPixels == 0 {
		t.Fatalf("single-layer error was not detected: %+v", stats.Difference)
	}
}

func TestWriteOutputsProducesPNGs(t *testing.T) {
	demo := NewDemoScene()
	opts := RenderOptions{Width: 96, Height: 64, Samples: 2}
	frame, err := RenderScene(demo.Scene, opts)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files, err := WriteOutputs(dir, frame)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{files.Accumulated, files.LayerCount, files.SingleLayer, files.Error, files.Comparison} {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(file)
		closeErr := file.Close()
		if err != nil {
			t.Fatalf("decode %s: %v", filepath.Base(path), err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
		if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
			t.Fatalf("%s has empty bounds", path)
		}
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Fatalf("%s is empty or missing: %v", path, err)
		}
	}

	comparison := files.Comparison
	file, err := os.Open(comparison)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(file)
	_ = file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := img.Bounds().Dx(), opts.Width*3+40; got != want {
		t.Fatalf("comparison width=%d, want %d", got, want)
	}
	if got, want := img.Bounds().Dy(), opts.Height+20; got != want {
		t.Fatalf("comparison height=%d, want %d", got, want)
	}
}
