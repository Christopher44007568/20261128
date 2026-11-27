package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

func main() {
	outDir := flag.String("out", "out", "output directory")
	frames := flag.Int("frames", 3, "number of dynamic-highlight frames")
	grain := flag.Bool("grain", true, "enable film grain effect")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	scene := makeScene(280)

	// Clean reference: grain disabled must be pixel-identical to source.
	clean := applyGrain(scene, nil, false)
	savePNG(filepath.Join(*outDir, "clean.png"), clean)
	fmt.Println("clean toggle restores original:", equalPix(clean, scene))

	if *grain {
		gf0 := newGrainField(sceneW, sceneH, 0)

		// Static frame with grain.
		savePNG(filepath.Join(*outDir, "static.png"), applyGrain(scene, gf0, true))

		// Dynamic highlight: the blob moves, grain stays temporally coherent.
		for f := 0; f < *frames; f++ {
			hx := 180 + float64(f)*220
			frameImg := makeScene(hx)
			gf := newGrainField(sceneW, sceneH, f)
			name := fmt.Sprintf("highlight_f%02d.png", f)
			savePNG(filepath.Join(*outDir, name), applyGrain(frameImg, gf, true))
		}

		// Shadow zoom: grain applied at native resolution, then magnified 4x.
		grained := applyGrain(scene, gf0, true)
		savePNG(filepath.Join(*outDir, "shadow_zoom.png"),
			scaleNearest(cropImg(grained, shadowRect), 4))
		savePNG(filepath.Join(*outDir, "shadow_zoom_clean.png"),
			scaleNearest(cropImg(clean, shadowRect), 4))
	}

	reportTemporal()
	fmt.Println("output written to", *outDir)
}

// reportTemporal prints a numeric comparison of temporally correlated
// seeds versus independent per-frame seeds on a static grain field.
func reportTemporal() {
	const s = 256
	f0 := newGrainField(s, s, 0)
	f1 := newGrainField(s, s, 1)
	far := newGrainField(s, s, grainHold) // independent draw
	meanC, corrC := fieldDiff(f0, f1)
	meanI, corrI := fieldDiff(f0, far)
	fmt.Printf("temporal coherence (%dx%d field, static content):\n", s, s)
	fmt.Printf("  correlated seed : mean|delta|=%.4f corr=%.3f (frame 0 vs 1)\n", meanC, corrC)
	fmt.Printf("  independent seed: mean|delta|=%.4f corr=%.3f (frame 0 vs %d)\n", meanI, corrI, grainHold)
}

// fieldDiff returns mean absolute difference and correlation between two
// grain fields, averaged over the three color channels.
func fieldDiff(a, b *grainField) (meanAbs, corr float64) {
	for ch := 0; ch < 3; ch++ {
		var sum float64
		for i := range a.data[ch] {
			d := a.data[ch][i] - b.data[ch][i]
			if d < 0 {
				d = -d
			}
			sum += d
		}
		meanAbs += sum / float64(len(a.data[ch]))
		corr += correlation(a.data[ch], b.data[ch])
	}
	return meanAbs / 3, corr / 3
}

func equalPix(a, b *image.RGBA) bool {
	if !a.Bounds().Eq(b.Bounds()) {
		return false
	}
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func savePNG(path string, img *image.RGBA) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
