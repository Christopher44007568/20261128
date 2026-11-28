// Command weather generates a cabinet mesh, evaluates world-space wear, rain
// streak and curvature chipping masks, and renders clean/aged/mask images plus
// UV-space bakes. It uses only the Go standard library.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"weathering/internal/math32"
	"weathering/internal/mesh"
	"weathering/internal/render"
	"weathering/internal/weathering"
)

func main() {
	outDir := flag.String("out", "artifacts", "output directory for PNG files")
	size := flag.Int("size", 800, "render resolution in pixels")
	bakeSize := flag.Int("bake", 512, "UV bake resolution in pixels")
	seed := flag.Float64("seed", 1337, "deterministic random seed")
	flag.Parse()

	if err := run(*outDir, *size, *bakeSize, float32(*seed)); err != nil {
		fmt.Fprintln(os.Stderr, "weather:", err)
		os.Exit(1)
	}
}

func run(outDir string, size, bakeSize int, seed float32) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	cabinet := mesh.NewCabinet(2.0, 3.2, 1.6, 12)
	cfg := weathering.DefaultConfig()
	cfg.Seed = seed
	sampler := weathering.NewSampler(cabinet, cfg)

	camera := render.Camera{
		Position: math32.Vec3{X: 4.2, Y: 3.0, Z: 5.4},
		Target:   math32.Vec3{X: 0, Y: 1.5, Z: 0},
		Up:       math32.Vec3{Y: 1},
		FovY:     math32.PiOver2 * 0.62,
	}
	lightDir := math32.Normalize(math32.Vec3{X: -0.4, Y: 1, Z: 0.6})

	scenes := []struct {
		name string
		mode render.RenderMode
	}{
		{"model_clean.png", render.ModeClean},
		{"model_aged.png", render.ModeAged},
		{"mask_wear.png", render.ModeMasks},
	}
	for _, sc := range scenes {
		scene := &render.Scene{
			Mesh: cabinet, Camera: camera, Sampler: sampler,
			LightDir: lightDir, Mode: sc.mode,
		}
		fb := scene.Render(size, size)
		if err := writePNG(filepath.Join(outDir, sc.name), fb.Image()); err != nil {
			return err
		}
		fmt.Println("wrote", sc.name)
	}

	bakes := []struct {
		name    string
		channel render.BakeChannel
	}{
		{"uv_mask_worldspace.png", render.BakeTotal},
		{"uv_mask_wear.png", render.BakeWear},
		{"uv_mask_rain.png", render.BakeRain},
		{"uv_mask_chipping.png", render.BakeChipping},
	}
	for _, bk := range bakes {
		img := render.BakeUVMasks(cabinet, sampler, bakeSize, bk.channel)
		if err := writePNG(filepath.Join(outDir, bk.name), img); err != nil {
			return err
		}
		fmt.Println("wrote", bk.name)
	}

	// Reference bake from a UV-local noise function to document why naive
	// per-island sampling breaks at seams.
	naive := render.BakeNaiveUV(cabinet, bakeSize)
	if err := writePNG(filepath.Join(outDir, "uv_mask_naive_reference.png"), naive); err != nil {
		return err
	}
	fmt.Println("wrote uv_mask_naive_reference.png")

	fmt.Printf("mesh: %d welded vertices, %d triangles\n",
		len(cabinet.Positions), cabinet.TriCount())
	return nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
