package terrain

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestRendersInitialErodedAndDropHeatmap(t *testing.T) {
	t.Parallel()
	cfg := smallConfig(31415)
	cfg.Iterations = 3
	terrain, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	initialPath := filepath.Join(dir, "initial.png")
	erodedPath := filepath.Join(dir, "eroded.png")
	heatmapPath := filepath.Join(dir, "drop.png")
	if err := terrain.RenderInitial(initialPath); err != nil {
		t.Fatal(err)
	}
	terrain.ErodeFixed(cfg.Iterations)
	if err := terrain.RenderEroded(erodedPath); err != nil {
		t.Fatal(err)
	}
	if err := terrain.RenderDropHeatmap(heatmapPath); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{initialPath, erodedPath, heatmapPath} {
		checkPNG(t, path, cfg.Width, cfg.Height)
	}
}

func checkPNG(t *testing.T, path string, wantWidth, wantHeight int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	b := img.Bounds()
	if b.Dx() != wantWidth || b.Dy() != wantHeight {
		t.Fatalf("%s is %dx%d, want %dx%d", path, b.Dx(), b.Dy(), wantWidth, wantHeight)
	}
}
