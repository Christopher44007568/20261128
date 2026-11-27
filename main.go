package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"glassshadow/internal/glass"
)

func main() {
	outDir := flag.String("out", "out", "output directory")
	width := flag.Int("width", 768, "output width in pixels")
	height := flag.Int("height", 512, "output height in pixels")
	samples := flag.Int("samples", 4, "subsamples per axis for anti-aliasing")
	flag.Parse()

	if err := run(*outDir, *width, *height, *samples); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(outDir string, width, height, samples int) error {
	opts := glass.RenderOptions{
		Width:   width,
		Height:  height,
		Samples: samples,
	}
	if err := opts.Validate(); err != nil {
		return err
	}

	demo := glass.NewDemoScene()
	if err := demo.Scene.Validate(); err != nil {
		return fmt.Errorf("validate scene: %w", err)
	}
	frame, err := glass.RenderScene(demo.Scene, opts)
	if err != nil {
		return fmt.Errorf("render scene: %w", err)
	}
	stats := glass.BuildStats(demo, frame, opts)

	files, err := glass.WriteOutputs(outDir, frame)
	if err != nil {
		return err
	}
	statsPath := filepath.Join(outDir, "stats.json")
	if err := stats.WriteJSON(statsPath); err != nil {
		return err
	}

	fmt.Printf("rendered %dx%d with %dx%d samples\n", width, height, samples, samples)
	fmt.Printf("  accumulated shadow: %s\n", files.Accumulated)
	fmt.Printf("  layer count map:    %s\n", files.LayerCount)
	fmt.Printf("  single-layer model: %s\n", files.SingleLayer)
	fmt.Printf("  amplified error:    %s\n", files.Error)
	fmt.Printf("  side-by-side:       %s\n", files.Comparison)
	fmt.Printf("  statistics:         %s\n", statsPath)
	fmt.Printf(
		"  single-layer mean abs error %.6f, max %.6f, changed pixels %d\n",
		stats.Difference.MeanAbsolute,
		stats.Difference.MaxAbsolute,
		stats.Difference.ChangedPixels,
	)
	for _, check := range stats.Checks {
		status := "PASS"
		if !check.Pass {
			status = "FAIL"
		}
		fmt.Printf("  [%s] %s: %s\n", status, check.Name, check.Detail)
	}
	if !stats.AllChecksPass() {
		return fmt.Errorf("self-check failed")
	}
	return nil
}
