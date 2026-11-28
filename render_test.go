package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderModesProduceImages(t *testing.T) {
	tree := BuildDemoScene(5)
	camera := DefaultCamera()
	for _, mode := range []RenderMode{ModeSolid, ModeCutaway, ModeHeatmap} {
		result := RenderImage(tree, camera, 96, 72, mode)
		if result.Stats.Hits == 0 {
			t.Fatalf("%s render had no hits", mode)
		}
		if result.Stats.NodesVisited == 0 || result.Stats.EmptySkips == 0 {
			t.Fatalf("%s render did not exercise sparse traversal: %+v", mode, result.Stats)
		}
		colors := map[RGB]struct{}{}
		for _, pixel := range result.Image.Pixels {
			colors[pixel] = struct{}{}
		}
		if len(colors) < 8 {
			t.Fatalf("%s render lacks visual variation: %d colors", mode, len(colors))
		}
	}
}

func TestPPMOutput(t *testing.T) {
	image := NewImage(4, 3)
	for i := range image.Pixels {
		image.Pixels[i] = RGB{R: uint8(i), G: 200, B: 255}
	}
	path := filepath.Join(t.TempDir(), "sample.ppm")
	if err := image.WritePPM(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data[:11]) != "P6\n4 3\n255\n" {
		t.Fatalf("unexpected PPM header: %q", string(data[:11]))
	}
	if len(data) != 11+len(image.Pixels)*3 {
		t.Fatalf("unexpected PPM size: %d", len(data))
	}
}
