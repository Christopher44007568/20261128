package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"time"
)

func main() {
	width := flag.Int("width", 960, "output width in pixels")
	height := flag.Int("height", 540, "output height in pixels")
	samples := flag.Int("samples", 4, "samples per pixel")
	outDir := flag.String("out", "renders", "output directory")
	flag.Parse()

	if *width < 16 || *height < 16 {
		log.Fatal("width and height must be at least 16")
	}
	if *samples < 1 {
		log.Fatal("samples must be positive")
	}

	scene := buildScene()
	atmosphere := defaultAtmosphere()
	atmosphere.validate()
	renders := []struct {
		name     string
		mode     RenderMode
		exposure float64
	}{
		{name: "no_fog.png", mode: ModeNoFog, exposure: 1.18},
		{name: "layered_fog.png", mode: ModeLayeredFog, exposure: 1.22},
		{name: "light_pillars_occluded.png", mode: ModeLightPillars, exposure: 1.20},
	}

	for _, item := range renders {
		started := time.Now()
		im := Render(scene, RenderOptions{
			Width: *width, Height: *height, Samples: *samples,
			Mode: item.mode, Atmosphere: atmosphere,
		})
		path := filepath.Join(*outDir, item.name)
		if err := writePNG(path, im, item.exposure); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s  %dx%d  %s\n", path, *width, *height, time.Since(started).Round(time.Millisecond))
	}
}
