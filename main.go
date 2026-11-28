package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	outputDir := flag.String("out", "output", "directory for rendered PNG files")
	sceneWidth := flag.Int("width", 900, "scene image width")
	sceneHeight := flag.Int("height", 600, "scene image height")
	mapWidth := flag.Int("map-width", 760, "shadow map width")
	mapHeight := flag.Int("map-height", 560, "shadow map height")
	stepBudget := flag.Int("budget", 160, "maximum transmittance steps per shadow ray")
	seed := flag.Uint("seed", 20261128, "procedural smoke seed")
	antiAliasing := flag.Int("aa", 2, "scene samples per axis (1 disables supersampling)")
	flag.Parse()

	if *stepBudget < 1 {
		log.Fatal("budget must be at least 1")
	}
	if *sceneWidth < 1 || *sceneHeight < 1 || *mapWidth < 1 || *mapHeight < 1 {
		log.Fatal("image dimensions must be positive")
	}
	if *antiAliasing < 1 {
		*antiAliasing = 1
	}

	start := time.Now()
	smoke := NewDefaultSmoke(uint32(*seed))
	volumeBounds := smoke.Bounds

	fmt.Printf("voxelizing smoke (%v)... ", smoke.Bounds.Size())
	volumeGrid := NewVolumeGrid(smoke, volumeBounds, [3]int{88, 96, 88})
	fmt.Println("done")

	shadowMedium := &DensityGridMedium{
		Grid:           volumeGrid,
		ExtinctionTint: smoke.ExtinctionTint,
	}
	shadowConfig := DefaultMarchConfig()
	shadowConfig.BaseStep = 0.105
	shadowConfig.MinStep = 0.026
	shadowConfig.StepBudget = 128
	shadowBounds := volumeBounds
	shadowBounds.Min.X -= 2.8
	shadowBounds.Max.X += 2.8
	shadowBounds.Min.Z -= 2.2
	shadowBounds.Max.Z += 2.2
	shadowBounds.Min.Y = 0.012
	fmt.Print("integrating directional shadow grid... ")
	shadowGrid := BuildShadowGrid(
		shadowMedium,
		shadowBounds,
		[3]int{80, 72, 80},
		smoke.lightDirection,
		shadowConfig,
	)
	fmt.Println("done")

	scene := &Scene{
		Medium: &GridMedium{
			Grid:           volumeGrid,
			ExtinctionTint: smoke.ExtinctionTint,
		},
		ShadowGrid:      shadowGrid,
		Bounds:          volumeBounds,
		LightDirection:  smoke.lightDirection,
		SunRadiance:     Vec3{3.35, 2.72, 1.92},
		ScatterAlbedo:   Vec3{0.72, 0.82, 0.90},
		PhaseAnisotropy: 0.38,
		Camera: Camera{
			Position:          Vec3{4.65, 2.72, 8.05},
			Target:            Vec3{0.02, 1.82, -0.03},
			Up:                Vec3{0, 1, 0},
			VerticalFOVDegree: 42,
		},
		CameraSteps:    72,
		Exposure:       1.08,
		SamplesPerAxis: *antiAliasing,
	}

	fmt.Print("rendering full scene... ")
	sceneImage, sceneStats := scene.Render(*sceneWidth, *sceneHeight)
	fmt.Println("done")

	mapConfig := DefaultMarchConfig()
	mapConfig.StepBudget = *stepBudget
	fmt.Print("integrating transmittance and colored shadow... ")
	maps := RenderShadowMaps(
		shadowMedium,
		volumeBounds,
		smoke.lightDirection,
		mapConfig,
		*mapWidth,
		*mapHeight,
		7.3,
	)
	fmt.Println("done")

	if err := os.MkdirAll(*outputDir, 0o755); err != nil {
		log.Fatalf("create output directory: %v", err)
	}
	files := []struct {
		name  string
		image image.Image
	}{
		{name: "transmittance.png", image: maps.Transmittance},
		{name: "smoke-shadow.png", image: maps.Colorized},
		{name: "unsampled-mask.png", image: maps.UnsampledMask},
		{name: "scene.png", image: sceneImage},
	}
	for _, file := range files {
		path := filepath.Join(*outputDir, file.name)
		if err := writePNG(path, file.image); err != nil {
			log.Fatalf("write %s: %v", path, err)
		}
		fmt.Printf("wrote %s\n", path)
	}

	fmt.Printf(
		"shadow map: avg transmittance %.3f, min %.3f, unsampled %d/%d (budget %d)\n",
		maps.Stats.Average,
		maps.Stats.Min,
		maps.Stats.Unsampled,
		maps.Stats.Pixels,
		maps.Stats.BudgetLimit,
	)
	fmt.Printf("scene: shadow-budget-limited pixel taps %d\n", sceneStats.ShadowBudgetSamples)
	fmt.Printf("elapsed %s\n", time.Since(start).Round(time.Millisecond))
}

func writePNG(path string, target image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, target)
}
