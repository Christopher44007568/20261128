package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"subpixel/internal/demo"
)

func main() {
	outDir := flag.String("out", "out", "output directory")
	width := flag.Int("width", demo.DefaultWidth, "image width")
	height := flag.Int("height", demo.DefaultHeight, "image height")
	cameraX := flag.Float64("camera-x", demo.DefaultCameraX, "camera translation in x")
	cameraY := flag.Float64("camera-y", 0, "camera translation in y")
	probeX := flag.Int("probe-x", demo.DefaultProbeX, "sweep probe pixel x")
	probeY := flag.Int("probe-y", demo.DefaultProbeY, "sweep probe pixel y")
	frames := flag.Int("frames", demo.DefaultSweepFrames, "camera sweep frame count")
	span := flag.Float64("span", demo.DefaultSweepSpan, "camera sweep distance in pixels")
	diffGain := flag.Float64("diff-gain", 1<<20, "difference heat-map gain")
	flag.Parse()

	if *width <= 0 || *height <= 0 {
		fatal("-width and -height must be positive")
	}
	if *probeX < 0 || *probeX >= *width || *probeY < 0 || *probeY >= *height {
		fatal("-probe-x and -probe-y must be inside the image")
	}
	if *frames < 2 {
		fatal("-frames must be at least 2")
	}
	if *span <= 0 {
		fatal("-span must be positive")
	}
	if *diffGain <= 0 {
		fatal("-diff-gain must be positive")
	}

	scene := demo.DefaultScene()
	reference := demo.RenderReference(scene, *cameraX, *cameraY, *width, *height)
	fixedImage := demo.RenderFixed(scene, *cameraX, *cameraY, *width, *height)
	difference := demo.Difference(reference, fixedImage, *diffGain)

	outputs := map[string]string{
		"float_reference": filepath.Join(*outDir, "float_reference.png"),
		"fixed_result":    filepath.Join(*outDir, "fixed_result.png"),
		"difference":      filepath.Join(*outDir, "difference.png"),
		"probe_csv":       filepath.Join(*outDir, "boundary_probe.csv"),
		"report_json":     filepath.Join(*outDir, "report.json"),
	}
	if err := demo.WritePNG(outputs["float_reference"], reference); err != nil {
		fatal(err.Error())
	}
	if err := demo.WritePNG(outputs["fixed_result"], fixedImage); err != nil {
		fatal(err.Error())
	}
	if err := demo.WritePNG(outputs["difference"], difference); err != nil {
		fatal(err.Error())
	}

	sweep := demo.RunSweep(
		scene, *cameraX, *cameraY,
		*width, *height, *probeX, *probeY, *frames, *span,
	)
	if err := demo.WriteSweepCSV(outputs["probe_csv"], sweep); err != nil {
		fatal(err.Error())
	}

	probes := demo.TopLeftBoundaryProbes(scene, *cameraX, *cameraY)
	allProbesPass := true
	for _, probe := range probes {
		allProbesPass = allProbesPass && probe.Pass
	}
	report := demo.Report{
		CoordinateFormat:        "Q16.16",
		TopLeftRule:             "left/top inclusive; right/bottom exclusive",
		MaxRawChannelDifference: demo.MaxChannelDifference(reference, fixedImage),
		AllBoundaryProbesPass:   allProbesPass,
		BoundaryProbes:          probes,
		Sweep:                   sweep,
		Outputs: []string{
			outputs["float_reference"],
			outputs["fixed_result"],
			outputs["difference"],
			outputs["probe_csv"],
			outputs["report_json"],
		},
		Scene: demo.SceneReport{
			Width:    *width,
			Height:   *height,
			MinX:     scene.Panel.MinX,
			MinY:     scene.Panel.MinY,
			MaxX:     scene.Panel.MaxX,
			MaxY:     scene.Panel.MaxY,
			CameraX:  *cameraX,
			CameraY:  *cameraY,
			DiffGain: *diffGain,
		},
	}
	if err := demo.WriteReport(outputs["report_json"], report); err != nil {
		fatal(err.Error())
	}

	fmt.Printf("float reference: %s\n", outputs["float_reference"])
	fmt.Printf("fixed result:    %s\n", outputs["fixed_result"])
	fmt.Printf("difference:      %s\n", outputs["difference"])
	fmt.Printf("probe CSV:       %s\n", outputs["probe_csv"])
	fmt.Printf("report:          %s\n", outputs["report_json"])
	fmt.Printf("max raw channel difference: %.9g\n", report.MaxRawChannelDifference)
	fmt.Printf("max sweep coverage error:   %.9g\n", sweep.MaxCoverageError)
	fmt.Printf("max frame luminance step:   %.9g\n", sweep.MaxFrameLumaStep)
	fmt.Printf("permanent scanline:         %v\n", sweep.PermanentScanlineDetected)
	fmt.Printf("boundary probes pass:       %v\n", allProbesPass)
	if !allProbesPass || sweep.PermanentScanlineDetected {
		os.Exit(1)
	}
}

func fatal(message string) {
	fmt.Fprintln(os.Stderr, "subpixel:", message)
	os.Exit(2)
}
