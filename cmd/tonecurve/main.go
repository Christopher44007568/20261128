package main

import (
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"

	tonecurve "tonecurve"
)

const (
	rampWidth  = 512
	rampHeight = 128
	diffGain   = 8.0
	outDir     = "artifacts"
)

func main() {
	// Independent zone control points. Shadows are lifted, midtones get a
	// gentle S, highlights roll off to keep detail below clipping.
	shadow := []tonecurve.Point{
		{X: 0, Y: 0}, {X: 0.2, Y: 0.34}, {X: 0.45, Y: 0.58},
		{X: 0.75, Y: 0.82}, {X: 1, Y: 1},
	}
	mid := []tonecurve.Point{
		{X: 0, Y: 0}, {X: 0.3, Y: 0.24}, {X: 0.5, Y: 0.46},
		{X: 0.7, Y: 0.68}, {X: 1, Y: 1},
	}
	highlight := []tonecurve.Point{
		{X: 0, Y: 0}, {X: 0.3, Y: 0.27}, {X: 0.6, Y: 0.56},
		{X: 0.85, Y: 0.8}, {X: 1, Y: 0.94},
	}

	curve, err := tonecurve.NewCurve(
		shadow, mid, highlight,
		tonecurve.NewWeights(0.32, 0.68), 1024,
	)
	if err != nil {
		log.Fatalf("build curve: %v", err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	original := tonecurve.RenderGrayGradient(rampWidth, rampHeight)
	adjusted := tonecurve.RenderCurveOnGradient(curve, rampWidth, rampHeight)
	diff := tonecurve.RenderDifference(original, adjusted, diffGain)

	mustWrite(filepath.Join(outDir, "ramp_original.png"), original)
	mustWrite(filepath.Join(outDir, "ramp_adjusted.png"), adjusted)
	mustWrite(filepath.Join(outDir, "ramp_diff_gain8.png"), diff)
	mustWrite(filepath.Join(outDir, "ramp_diff_float_gain8.png"),
		tonecurve.RenderDifferenceFloat(curve, rampWidth, rampHeight, diffGain))

	swatch := tonecurve.RenderColorSwatch(rampWidth, rampHeight)
	mustWrite(filepath.Join(outDir, "swatch_original.png"), swatch)
	mustWrite(filepath.Join(outDir, "swatch_adjusted.png"),
		tonecurve.ApplyToImage(curve, swatch))

	mustWrite(filepath.Join(outDir, "curve_plot.png"),
		tonecurve.PlotCurve(curve, 360))

	reportMetrics(curve)
}

func mustWrite(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := tonecurve.WritePNG(f, img); err != nil {
		log.Fatal(err)
	}
}

func reportMetrics(curve *tonecurve.Curve) {
	maxDelta := 0.0
	monotone := true
	prev := -1.0
	for i := 0; i <= 4096; i++ {
		x := float64(i) / 4096
		y := curve.Apply(x)
		if d := y - x; d > maxDelta {
			maxDelta = d
		} else if -d > maxDelta {
			maxDelta = -d
		}
		if y < prev {
			monotone = false
		}
		prev = y
	}
	fmt.Printf("artifacts written to %s/\n", outDir)
	fmt.Printf("diff visualization gain: %.0fx\n", diffGain)
	fmt.Printf("max |curve(x)-x|: %.4f\n", maxDelta)
	fmt.Printf("monotone mapping: %v\n", monotone)
}
