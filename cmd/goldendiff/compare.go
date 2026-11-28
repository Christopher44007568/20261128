package main

import (
	"encoding/json"
	"flag"
	"fmt"

	"goldendiff/internal/imagediff"
)

func cmdCompare(args []string) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	goldenDir := fs.String("golden", "", "stored golden directory")
	curPath := fs.String("cur", "", "current screenshot PNG")
	out := fs.String("out", "report-out", "report output directory")

	pixel := fs.Float64("pixel-threshold", 0, "RGB distance counting as different")
	edgeWidth := fs.Int("edge-width", 0, "edge dilation radius in pixels")
	aaMax := fs.Float64("aa-max-diff", 0, "edge diff below = AA, above = geometry")
	texVar := fs.Float64("texture-var", 0, "local variance marking texture")
	badFail := fs.Float64("bad-pct-fail", 0, "failing overall bad-pixel percent")
	maxRegions := fs.Int("max-regions", 20, "regions kept in the report")
	noTriptych := fs.Bool("no-triptych", false, "skip the triptych PNG")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *goldenDir == "" || *curPath == "" {
		return fmt.Errorf("compare requires -golden and -cur")
	}

	g, err := imagediff.LoadGolden(*goldenDir)
	if err != nil {
		return err
	}
	cur, err := imagediff.LoadPNG(*curPath)
	if err != nil {
		return err
	}

	cfg := imagediff.DefaultConfig()
	cfg.MaxRegions = *maxRegions
	cfg.SaveTriptych = !*noTriptych
	t := imagediff.DefaultThresholds()
	if *pixel > 0 {
		t.PixelThreshold = *pixel
	}
	if *edgeWidth > 0 {
		t.EdgeWidth = *edgeWidth
	}
	if *aaMax > 0 {
		t.AAMaxDiff = *aaMax
	}
	if *texVar > 0 {
		t.TextureVar = *texVar
	}
	if *badFail > 0 {
		t.BadPctFail = *badFail
	}
	cfg.Thresholds = t

	rep, err := imagediff.Compare(g, cur, cfg, *out, *goldenDir, *curPath)
	if err != nil {
		return err
	}
	if err := writeReport(rep, *out+"/report.json"); err != nil {
		return err
	}
	printSummary(rep)
	if !rep.OverallPass {
		return &failError{}
	}
	return nil
}

func writeReport(rep *imagediff.Report, path string) error {
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(path, data); err != nil {
		return err
	}
	printSummary(rep)
	fmt.Println("report written:", path)
	return nil
}

func printSummary(rep *imagediff.Report) {
	base := rep.Levels[0]
	fmt.Printf("image %dx%d  bad=%.2f%%  pass=%v  sizeMismatch=%v\n",
		rep.Width, rep.Height, base.BadPct, rep.OverallPass, rep.SizeMismatch)
	for c := imagediff.CatGeometry; c <= imagediff.CatColor; c++ {
		v := rep.Category[c]
		fmt.Printf("  %-12s pass=%-5v pixels=%6d (%5.2f%%) regions=%d\n",
			v.Category, v.Pass, v.Pixels, v.Percent, v.Regions)
	}
	for _, lv := range rep.Levels {
		fmt.Printf("  level %d %dx%d rgbDist=%6.2f  R mae=%5.2f G mae=%5.2f B mae=%5.2f\n",
			lv.Level, lv.Width, lv.Height, lv.MeanRGB,
			lv.Channels[0].MAE, lv.Channels[1].MAE, lv.Channels[2].MAE)
	}
}

// failError makes the process exit non-zero on a failed comparison while
// still having written the full report.
type failError struct{}

func (*failError) Error() string { return "comparison failed thresholds" }
