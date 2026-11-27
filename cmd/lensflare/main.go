package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"lensflare/internal/render"
	"lensflare/internal/scene"
	"lensflare/internal/vec"
)

func main() {
	outDir := flag.String("out", "out", "output directory")
	frames := flag.Int("frames", 25, "number of animation frames")
	width := flag.Int("width", 480, "frame width in pixels")
	height := flag.Int("height", 270, "frame height in pixels")
	flag.Parse()

	frameDir := filepath.Join(*outDir, "frames")
	if err := os.MkdirAll(frameDir, 0o755); err != nil {
		fatal(err)
	}

	cfg := render.DefaultFlareConfig()
	state := &render.FlareState{}
	metrics := make([]render.LightSample, 0, *frames)

	for i := 0; i < *frames; i++ {
		t := float64(i) / float64(*frames-1)
		pillarX := vec.Lerp(2.6, -2.6, t)

		s := scene.New()
		s.SetPillarX(pillarX)

		f := render.NewFrame(*width, *height)
		render.Render(s, f)

		cam := render.NewCamera(s)
		ls := render.ApplyFlare(s, f, cam, cfg, state)
		metrics = append(metrics, ls)

		img := render.EncodeImage(f)
		name := filepath.Join(frameDir, fmt.Sprintf("frame_%03d.png", i))
		if err := writePNG(name, img); err != nil {
			fatal(err)
		}
		fmt.Printf("frame %02d  pillarX=%+.2f  visibility=%.3f  intensity=%.3f  screen=(%.0f,%.0f)\n",
			i, pillarX, ls.Visibility, ls.Intensity, ls.X, ls.Y)
	}

	if err := writeCSV(filepath.Join(*outDir, "metrics.csv"), metrics); err != nil {
		fatal(err)
	}
	if err := writeContactSheet(frameDir, filepath.Join(*outDir, "contact_sheet.png"), *frames, *width, *height); err != nil {
		fatal(err)
	}
	fmt.Println("wrote frames, metrics.csv and contact_sheet.png under", *outDir)
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
