package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	outDir := "out"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	// One field, one camera, one sun: every tier renders the identical cloud.
	fieldVol := newField()
	cam := newCamera()
	sun := sunDir(0.62, 0.4)

	frames := make([]*frame, len(qualities))
	displayW, displayH := 720, 450
	for i, q := range qualities {
		fr := render(fieldVol, cam, q, sun)
		frames[i] = fr
		path := filepath.Join(outDir, "cloud_"+q.name+".png")
		if err := writePNG(path, upscale(fr, displayW, displayH)); err != nil {
			fatal(err)
		}
		fmt.Printf("%-6s %4dx%-4d %8.2f ms -> %s\n",
			q.name, q.width, q.height, ms(fr.elapsed), path)
	}

	timingPath := filepath.Join(outDir, "timing.png")
	if err := writePNG(timingPath, timingChart(frames)); err != nil {
		fatal(err)
	}

	angles, lit, shade, maxStep := continuitySweep(fieldVol, cam, 32)
	contPath := filepath.Join(outDir, "sun_continuity.png")
	if err := writePNG(contPath, lineChart(angles, lit, shade, maxStep)); err != nil {
		fatal(err)
	}

	fmt.Printf("timing chart    -> %s\n", timingPath)
	fmt.Printf("continuity chart -> %s (max luminance step %.5f)\n",
		contPath, maxStep)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "cloudrender:", err)
	os.Exit(1)
}
