package main

import (
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

func main() {
	out := "artifacts"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}

	scenarios := []Scenario{
		{
			Name: "serpentine",
			Path: serpentinePath,
			Switches: []LightSwitch{
				{Frame: 30, Angle: 2.4, Elevation: 0.3},
				{Frame: 60, Angle: -0.6, Elevation: 0.7},
				{Frame: 90, Angle: 1.2, Elevation: 0.45},
			},
		},
		{
			Name:     "revisit",
			Path:     revisitPath,
			Switches: nil,
		},
	}

	var results []*Result
	for _, sc := range scenarios {
		// Independent world per scenario so generations reset cleanly.
		w := newWorld(makeTrees(int64(len(sc.Name)*7919 + 17)))
		res := Run(sc, w)
		results = append(results, res)

		dir := filepath.Join(out, sc.Name)
		must(ensureDir(filepath.Join(dir, "frames")))
		must(ensureDir(filepath.Join(dir, "diagrams")))

		must(writeCSV(filepath.Join(dir, "metrics.csv"), res))
		for f := 0; f < res.Frames; f++ {
			savePNG(filepath.Join(dir, "frames", frameName(f)), RenderFrame(res, f))
		}
		savePNG(filepath.Join(dir, "diagrams", "strip_naive.png"), RenderStrip(res, false))
		savePNG(filepath.Join(dir, "diagrams", "strip_cached.png"), RenderStrip(res, true))
		savePNG(filepath.Join(dir, "diagrams", "residency_grid_naive.png"), RenderResidencyGrid(res, false))
		savePNG(filepath.Join(dir, "diagrams", "residency_grid_cached.png"), RenderResidencyGrid(res, true))
		savePNG(filepath.Join(dir, "diagrams", "residency_timeline_naive.png"), RenderResidencyTimeline(res, false))
		savePNG(filepath.Join(dir, "diagrams", "residency_timeline_cached.png"), RenderResidencyTimeline(res, true))
		savePNG(filepath.Join(dir, "diagrams", "compare_chart.png"), RenderCompareChart(res))
		log.Printf("scenario %s done", sc.Name)
	}

	must(writeSummary(filepath.Join(out, "summary.txt"), results))
	log.Println("all artifacts written under", out)
}

func frameName(f int) string {
	const digits = "0123456789"
	b := []byte("frame_000.png")
	b[6] = digits[(f/100)%10]
	b[7] = digits[(f/10)%10]
	b[8] = digits[f%10]
	return string(b)
}

func savePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
