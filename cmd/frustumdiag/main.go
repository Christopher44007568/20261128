package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"frustumdiag/internal/report"
	"frustumdiag/internal/sim"
)

func main() {
	outDir := flag.String("out", "reports", "directory for generated artifacts")
	margin := flag.Float64("margin", 0.35, "conservative guard-band margin in world units")
	flag.Parse()

	if err := run(*outDir, *margin); err != nil {
		fmt.Fprintln(os.Stderr, "frustumdiag:", err)
		os.Exit(1)
	}
}

func run(outDir string, margin float64) error {
	params := sim.DefaultParams()
	params.GuardMargin = margin

	objects := sim.BuildScene()
	result := sim.Run(objects, params)

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	if err := writeFile(filepath.Join(outDir, "frame_metrics.csv"), func(f *os.File) error {
		return report.WriteTimeSeries(f, result)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "error_objects.csv"), func(f *os.File) error {
		return report.WriteErrors(f, result)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "object_summary.csv"), func(f *os.File) error {
		return report.WriteObjectSummary(f, result)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "overlay_chart.svg"), func(f *os.File) error {
		return report.WriteOverlayChart(f, result)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "path_continuity.svg"), func(f *os.File) error {
		return report.WritePathChart(f, result)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "frame_view.svg"), func(f *os.File) error {
		return report.WriteFrameView(f, result, report.WorstNaiveFrame(result))
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "report.html"), func(f *os.File) error {
		return report.WriteHTML(f, result)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(outDir, "report.md"), func(f *os.File) error {
		return report.WriteMarkdown(f, result)
	}); err != nil {
		return err
	}

	printSummary(result, outDir)
	return nil
}

func writeFile(path string, fn func(*os.File) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return fn(f)
}

func printSummary(r sim.Result, outDir string) {
	naiveEvents, consEvents := 0, 0
	naiveHole, consHole := 0.0, 0.0
	for _, f := range r.Frames {
		naiveEvents += f.Naive.FalseCulled
		consEvents += f.Conservative.FalseCulled
		naiveHole += f.Naive.HoleCoverage
		consHole += f.Conservative.HoleCoverage
	}
	n := float64(len(r.Frames))
	fmt.Println("frustum culling diagnostic complete")
	fmt.Printf("  frames=%d objects=%d\n", r.Params.Frames, len(r.Objects))
	fmt.Printf("  naive:        false-culls=%d avg-hole=%.4f\n", naiveEvents, naiveHole/n)
	fmt.Printf("  conservative: false-culls=%d avg-hole=%.4f (boundary boxes retained)\n", consEvents, consHole/n)
	fmt.Println("  artifacts written to", outDir)
}
