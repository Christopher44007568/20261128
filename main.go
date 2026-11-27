package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"halfres-upscale/internal/render"
	"halfres-upscale/internal/scene"
	"halfres-upscale/upscale"
)

func main() {
	outDir := flag.String("out", "out", "directory for generated PNGs and report")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	reference := scene.Reference()
	lowRes := scene.Downsample(reference, scene.Scale)
	bilinear := upscale.Bilinear(lowRes, scene.Scale)
	depthGuided := upscale.DepthGuided(lowRes, scene.Scale, upscale.DefaultDepthConfig())
	neighborhood := upscale.NeighborhoodWeighted(lowRes, scene.Scale, upscale.DefaultNeighborhoodConfig())

	bilinearErr := upscale.Compare(bilinear, reference)
	depthErr := upscale.Compare(depthGuided, reference)
	neighborhoodErr := upscale.Compare(neighborhood, reference)

	edgeHeatmap := upscale.ErrorHeatmap(depthErr, 7.5)
	bilinearHeatmap := upscale.ErrorHeatmap(bilinearErr, 7.5)
	neighborhoodHeatmap := upscale.ErrorHeatmap(neighborhoodErr, 7.5)
	collage := render.Comparison(lowRes, []render.AlgorithmResult{
		{
			Title:  "BILINEAR",
			Frame:  bilinear,
			Error:  bilinearErr,
			Accent: upscale.Color{R: 0.34, G: 0.74, B: 0.92, A: 1},
		},
		{
			Title:  "DEPTH-GUIDED",
			Frame:  depthGuided,
			Error:  depthErr,
			Accent: upscale.Color{R: 0.98, G: 0.69, B: 0.28, A: 1},
		},
		{
			Title:  "NEIGHBORHOOD",
			Frame:  neighborhood,
			Error:  neighborhoodErr,
			Accent: upscale.Color{R: 0.42, G: 0.84, B: 0.63, A: 1},
		},
		{
			Title:   "EDGE ERROR - DEPTH",
			Frame:   edgeHeatmap,
			Error:   depthErr,
			Accent:  upscale.Color{R: 0.94, G: 0.43, B: 0.30, A: 1},
			Heatmap: true,
		},
	})

	files := []struct {
		name  string
		frame *upscale.Frame
	}{
		{"reference.png", reference},
		{"input_lowres.png", lowRes},
		{"bilinear.png", bilinear},
		{"depth_guided.png", depthGuided},
		{"neighborhood.png", neighborhood},
		{"edge_error.png", edgeHeatmap},
		{"edge_error_bilinear.png", bilinearHeatmap},
		{"edge_error_depth_guided.png", edgeHeatmap},
		{"edge_error_neighborhood.png", neighborhoodHeatmap},
		{"comparison.png", collage},
	}
	for _, file := range files {
		if err := writePNG(filepath.Join(*outDir, file.name), file.frame); err != nil {
			log.Fatal(err)
		}
	}

	report := fmt.Sprintf(
		"half-resolution upsampling report\n"+
			"reference: %dx%d, source: %dx%d, scale: %dx\n\n"+
			"%-15s mean=%.6f  edge=%.6f  p95=%.6f  coverage-error=%.4f%%\n"+
			"%-15s mean=%.6f  edge=%.6f  p95=%.6f  coverage-error=%.4f%%\n"+
			"%-15s mean=%.6f  edge=%.6f  p95=%.6f  coverage-error=%.4f%%\n\n"+
			"Alpha is filtered as coverage. RGB is accumulated premultiplied and\n"+
			"unpremultiplied once, so transparent texels cannot darken edges.\n",
		reference.Width, reference.Height, lowRes.Width, lowRes.Height, scene.Scale,
		"bilinear", bilinearErr.Mean, bilinearErr.EdgeMean, bilinearErr.P95, bilinearErr.CoverageError*100,
		"depth-guided", depthErr.Mean, depthErr.EdgeMean, depthErr.P95, depthErr.CoverageError*100,
		"neighborhood", neighborhoodErr.Mean, neighborhoodErr.EdgeMean, neighborhoodErr.P95, neighborhoodErr.CoverageError*100,
	)
	if err := os.WriteFile(filepath.Join(*outDir, "report.txt"), []byte(report), 0o644); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("wrote %s\n", filepath.Join(*outDir, "comparison.png"))
	fmt.Printf("edge error: bilinear %.4f, depth-guided %.4f, neighborhood %.4f\n",
		bilinearErr.EdgeMean, depthErr.EdgeMean, neighborhoodErr.EdgeMean)
}

func writePNG(path string, frame *upscale.Frame) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, frame.NRGBA())
}
