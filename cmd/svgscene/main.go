package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"svgscene/internal/svgscene"
)

func main() {
	input := flag.String("in", "examples/scene.svg", "input SVG file")
	outDir := flag.String("out", "artifacts/scene", "output directory")
	samples := flag.Int("samples", 4, "supersampling factor per axis")
	flag.Parse()

	src, err := os.Open(*input)
	if err != nil {
		log.Fatal(err)
	}
	parsed, err := svgscene.Parse(src)
	src.Close()
	if err != nil {
		log.Fatal(err)
	}
	converted, err := svgscene.Convert(parsed)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	originalImage := svgscene.RenderOriginal(converted, svgscene.RenderOptions{SuperSample: *samples})
	convertedImage := svgscene.Render(converted, svgscene.RenderOptions{SuperSample: *samples})
	structure := svgscene.StructuralDiff(converted)
	pixels := svgscene.CompareImages(originalImage, convertedImage, structure.Errors)

	writePNG(filepath.Join(*outDir, "original.png"), originalImage)
	writePNG(filepath.Join(*outDir, "converted.png"), convertedImage)
	writePNG(filepath.Join(*outDir, "pixel-diff.png"), svgscene.DiffImage(originalImage, convertedImage))
	writeFile(filepath.Join(*outDir, "structural-diff.md"), []byte(structure.Markdown()))
	writeFile(filepath.Join(*outDir, "pixel-diff.md"), []byte(pixels.Markdown()))
	writeJSON(filepath.Join(*outDir, "converted.json"), converted)

	fmt.Printf("rendered %dx%d, shapes=%d gradients=%d clips=%d texts=%d\n",
		converted.Width, converted.Height, len(converted.Shapes),
		len(converted.Gradients), len(converted.ClipPaths), len(converted.Texts))
	fmt.Printf("pixel diff: %d/%d differing, max delta=%d\n",
		pixels.Differing, pixels.Compared, pixels.MaxDelta)
	if structure.Errors {
		os.Exit(1)
	}
}

func writePNG(path string, im *svgscene.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := im.EncodePNG(f); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(path string, v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	data = append(data, '\n')
	writeFile(path, data)
}

func writeFile(path string, data []byte) {
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Fatal(err)
	}
}
