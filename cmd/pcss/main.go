package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"pcss/internal/render"
)

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	width := flag.Int("width", 960, "image width")
	height := flag.Int("height", 600, "image height")
	shadowRes := flag.Int("shadow-res", 1400, "shadow-map resolution")
	samples := flag.Int("samples", 2, "primary-ray samples per axis")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "create output directory:", err)
		os.Exit(1)
	}
	start := time.Now()
	results, err := render.BuildResults(render.ResultOptions{
		OutputDir: *outDir,
		Width:     *width,
		Height:    *height,
		ShadowRes: *shadowRes,
		Samples:   *samples,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "render:", err)
		os.Exit(1)
	}
	files := []string{"hard_light.png", "soft_light.png", "occluder_motion.png"}
	for _, name := range files {
		fmt.Printf("%s\n", filepath.Join(*outDir, name))
	}
	fmt.Printf("hard=%v soft=%v motion-frames=%d elapsed=%s\n",
		results.Hard.Bounds().Size(), results.Soft.Bounds().Size(),
		len(results.Motion), time.Since(start).Round(time.Millisecond))
}
