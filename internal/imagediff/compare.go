package imagediff

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"time"
)

// Compare runs the full multi-resolution comparison between a stored golden
// pyramid and a current screenshot, writes the heatmap (and optional triptych)
// into outDir, and returns a structured report with per-source verdicts.
func Compare(g *Golden, current *image.NRGBA, cfg Config,
	outDir, goldenPath, currentPath string) (*Report, error) {

	t := withDefaultThresholds(cfg.Thresholds)
	cfg.Thresholds = t
	depth := len(g.Levels)
	curLevels := BuildCurrentPyramid(current, depth, cfg.MinLevelDim)
	if len(curLevels) < depth {
		depth = len(curLevels)
	}

	base := g.Levels[0]
	sizeMismatch := base.Bounds().Dx() != current.Bounds().Dx() ||
		base.Bounds().Dy() != current.Bounds().Dy()

	rep := &Report{
		GoldenPath: goldenPath, CurrentPath: currentPath,
		Width: current.Bounds().Dx(), Height: current.Bounds().Dy(),
		GeneratedAt: time.Now().UTC(), SizeMismatch: sizeMismatch,
		Thresholds: t,
	}

	var baseBuf *diffBuffer
	for level := 0; level < depth; level++ {
		buf := classify(g.Levels[level], curLevels[level], t)
		rep.Levels = append(rep.Levels, levelMetrics(level, buf))
		if level == 0 {
			baseBuf = buf
		}
	}

	rep.Regions = labelRegions(baseBuf, cfg.MaxRegions)
	fillVerdicts(rep, baseBuf)

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	heat := RenderHeatmap(base, current, baseBuf, t, rep.Regions)
	rep.HeatmapPath = filepath.Join(outDir, "heatmap.png")
	if err := SavePNG(rep.HeatmapPath, heat); err != nil {
		return nil, err
	}
	if cfg.SaveTriptych {
		panel := RenderTriptych(base, current, heat)
		rep.TriptychPath = filepath.Join(outDir, "triptych.png")
		if err := SavePNG(rep.TriptychPath, panel); err != nil {
			return nil, err
		}
	}
	rep.OverallPass = !sizeMismatch && computeOverallPass(rep)
	return rep, nil
}

func withDefaultThresholds(t Thresholds) Thresholds {
	d := DefaultThresholds()
	if t.PixelThreshold <= 0 {
		t.PixelThreshold = d.PixelThreshold
	}
	if t.EdgeWidth <= 0 {
		t.EdgeWidth = d.EdgeWidth
	}
	if t.AAMaxDiff <= 0 {
		t.AAMaxDiff = d.AAMaxDiff
	}
	if t.TextureVar <= 0 {
		t.TextureVar = d.TextureVar
	}
	if t.TextureWindow <= 0 {
		t.TextureWindow = d.TextureWindow
	}
	if t.BadPctFail <= 0 {
		t.BadPctFail = d.BadPctFail
	}
	if t.CatPctFail == nil {
		t.CatPctFail = d.CatPctFail
	}
	return t
}

func levelMetrics(level int, d *diffBuffer) LevelMetrics {
	n := float64(d.w * d.h)
	names := [3]string{"r", "g", "b"}
	lm := LevelMetrics{Level: level, Width: d.w, Height: d.h}
	var sumRgb float64
	for c := 0; c < 3; c++ {
		var sumAbs, sumSq, sumBias, maxV float64
		bad := 0
		for i, v := range d.chDiff[c] {
			sumAbs += v
			sumSq += v * v
			sumBias += d.chBias[c][i]
			if v > maxV {
				maxV = v
			}
			if d.bad[i] {
				bad++
			}
		}
		lm.Channels[c] = ChannelMetric{
			Channel:  names[c],
			MAE:      sumAbs / n,
			RMSE:     math.Sqrt(sumSq / n),
			Max:      maxV,
			BadPct:   float64(bad) / n * 100,
			MeanBias: sumBias / n,
		}
	}
	badPixels := 0
	for i := range d.dist {
		sumRgb += d.dist[i]
		if d.bad[i] {
			badPixels++
			lm.CatPixels[d.cat[i]]++
		}
	}
	lm.MeanRGB = sumRgb / n
	lm.BadPixels = badPixels
	lm.BadPct = float64(badPixels) / n * 100
	for c := 0; c < 5; c++ {
		lm.CatPct[c] = float64(lm.CatPixels[c]) / n * 100
	}
	return lm
}

func fillVerdicts(rep *Report, d *diffBuffer) {
	n := float64(d.w * d.h)
	regionCount := map[Category]int{}
	for _, r := range rep.Regions {
		regionCount[r.Category]++
	}
	for c := CatGeometry; c <= CatColor; c++ {
		pct := float64(d.catCount(c)) / n * 100
		limit := rep.Thresholds.CatPctFail[c.String()]
		rep.Category[c] = CategoryVerdict{
			Category: c.String(), Pass: pct <= limit,
			Pixels: d.catCount(c), Percent: round2(pct),
			Threshold: limit, Regions: regionCount[c],
		}
	}
}

func (d *diffBuffer) catCount(c Category) int {
	n := 0
	for _, v := range d.cat {
		if v == c {
			n++
		}
	}
	return n
}

func computeOverallPass(rep *Report) bool {
	if rep.Levels[0].BadPct > rep.Thresholds.BadPctFail {
		return false
	}
	for c := CatGeometry; c <= CatColor; c++ {
		if !rep.Category[c].Pass {
			return false
		}
	}
	return true
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
