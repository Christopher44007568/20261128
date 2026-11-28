package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const defaultMaxBright = 1e4

func usage() {
	fmt.Fprintf(os.Stderr, `usage:
  pfmtool                 generate scene.pfm and run the full pipeline into out/
  pfmtool gen <out.pfm> [w h]
  pfmtool fix <in.pfm> <outdir> [maxBright]
`)
	os.Exit(2)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		img := GenScene(320, 200, 42)
		must(WritePFM("scene.pfm", img))
		fmt.Println("wrote scene.pfm (320x200 synthetic HDR scene with defects)")
		runFix("scene.pfm", "out", defaultMaxBright)
		return
	}
	switch args[0] {
	case "gen":
		if len(args) < 2 {
			usage()
		}
		w, h := 320, 200
		if len(args) >= 4 {
			fmt.Sscanf(args[2], "%d", &w)
			fmt.Sscanf(args[3], "%d", &h)
		}
		must(WritePFM(args[1], GenScene(w, h, 42)))
		fmt.Printf("wrote %s (%dx%d)\n", args[1], w, h)
	case "fix":
		if len(args) < 3 {
			usage()
		}
		maxBright := float32(defaultMaxBright)
		if len(args) >= 4 {
			var v float64
			fmt.Sscanf(args[3], "%g", &v)
			maxBright = float32(v)
		}
		runFix(args[1], args[2], maxBright)
	default:
		usage()
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func writePNG(path string, img *image.RGBA) {
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	must(png.Encode(f, img))
}

func runFix(inPath, outDir string, maxBright float32) {
	img, err := ReadPFM(inPath)
	must(err)
	fmt.Printf("read %s: %dx%d color=%v\n", inPath, img.Width, img.Height, img.Color)

	mask := DetectBad(img, maxBright)
	counts := CountClasses(mask)
	total := 0
	for cls, n := range counts {
		fmt.Printf("  bad %-12s %d px\n", cls.String()+":", n)
		total += n
	}
	fmt.Printf("  total bad: %d / %d px\n", total, img.Width*img.Height)

	must(os.MkdirAll(outDir, 0o755))

	// Original tone map: anomalies shown in class colors, never
	// silently clamped away.
	writePNG(filepath.Join(outDir, "original.png"), RenderToneMapped(img, 0, mask))

	// Repair a copy; the original buffer stays untouched.
	repaired := img.Clone()
	Repair(repaired, mask, maxBright)
	writePNG(filepath.Join(outDir, "repaired.png"), RenderToneMapped(repaired, 0, nil))

	// Overlay: repaired image with bad pixels marked per class.
	writePNG(filepath.Join(outDir, "overlay.png"), RenderOverlay(repaired, mask, 0))

	// Multi-exposure thumbnail strip of the repaired image.
	thumb := Downscale(repaired, 160)
	evs := []float64{-4, -2, 0, 2, 4}
	writePNG(filepath.Join(outDir, "thumbs.png"), RenderExposureStrip(thumb, evs))
	fmt.Printf("  thumbs.png: EV strip %v at %dx%d\n", evs, thumb.Width, thumb.Height)

	// Write repaired PFM, re-read it, verify bit-exact round trip
	// of every finite pixel.
	outPFM := filepath.Join(outDir, "repaired.pfm")
	must(WritePFM(outPFM, repaired))
	back, err := ReadPFM(outPFM)
	must(err)
	mismatch, checked := 0, 0
	for i, bits := range repaired.Pix {
		f := float64(math.Float32frombits(bits))
		if math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		checked++
		if back.Pix[i] != bits {
			mismatch++
		}
	}
	if mismatch != 0 {
		fmt.Fprintf(os.Stderr, "round trip FAILED: %d/%d finite pixels differ\n", mismatch, checked)
		os.Exit(1)
	}
	fmt.Printf("round trip OK: %d finite pixels bit-identical in %s\n", checked, outPFM)
	fmt.Println("wrote original.png, repaired.png, overlay.png, thumbs.png to", outDir)
}
