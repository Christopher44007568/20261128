package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

type Metrics struct {
	ClipMAE, ClipRMSE float64
	A2C4MAE, A2C4RMSE float64
	A2C8MAE, A2C8RMSE float64
	FarClipMAE        float64
	FarA2CMAE         float64
	EdgeClipMass      float64
	EdgeA2CMass       float64
	EdgeTruthMass     float64
	VeinClipMass      float64
	VeinA2CMass       float64
	VeinTruthMass     float64
	HoleClip          float64
	HoleA2C           float64
	HoleTruth         float64
	RimClip           float64
	RimA2C            float64
	RimTruth          float64
	ClipVariance      float64
	A2CVariance       float64
	ClipHardFlip      float64
	A2CHardFlip       float64
	ClipThresholdFlip float64
	A2CThresholdFlip  float64
	FrameAvgClipMAE   float64
	FrameAvgA2CMAE    float64
}

func staticMetrics(s *Scene) Metrics {
	truth := s.Coverage["truth"]
	m := Metrics{}
	m.ClipMAE = mae(s.Coverage["clip"], truth)
	m.ClipRMSE = rmse(s.Coverage["clip"], truth)
	m.A2C4MAE = mae(s.Coverage["a2c4"], truth)
	m.A2C4RMSE = rmse(s.Coverage["a2c4"], truth)
	m.A2C8MAE = mae(s.Coverage["a2c8"], truth)
	m.A2C8RMSE = rmse(s.Coverage["a2c8"], truth)

	edgeMask := func(_ int, v float64) bool { return v > 0.045 && v < 0.50 }
	veinMask := func(_ int, v float64) bool { return v > 0.65 }
	m.EdgeTruthMass = coverageMass(truth, edgeMask)
	m.EdgeClipMass = coverageMass(s.Coverage["clip"], edgeMask)
	m.EdgeA2CMass = coverageMass(s.Coverage["a2c8"], edgeMask)
	m.VeinTruthMass = coverageMass(truth, veinMask)
	m.VeinClipMass = coverageMass(s.Coverage["clip"], veinMask)
	m.VeinA2CMass = coverageMass(s.Coverage["a2c8"], veinMask)

	view := shadowView()
	holeU, holeV := -0.285, -0.245
	rimU, rimV := holeU+0.118*1.04, holeV
	m.HoleClip = 1 - coverageAtScreen(view, holeU, holeV, "clip")
	m.HoleA2C = 1 - coverageAtScreen(view, holeU, holeV, "a2c8")
	m.HoleTruth = 1 - coverageAtScreen(view, holeU, holeV, "truth")
	m.RimClip = 1 - coverageAtScreen(view, rimU, rimV, "clip")
	m.RimA2C = 1 - coverageAtScreen(view, rimU, rimV, "a2c8")
	m.RimTruth = 1 - coverageAtScreen(view, rimU, rimV, "truth")
	return m
}

func coverageAtScreen(view ShadowView, u, v float64, mode string) float64 {
	p := view.forward(u, v)
	switch mode {
	case "clip":
		return view.clipAt(float64(int(p.X)), float64(int(p.Y)))
	case "a2c4":
		return view.alphaAt(float64(int(p.X)), float64(int(p.Y)), pattern4)
	case "truth":
		return view.alphaAt(float64(int(p.X)), float64(int(p.Y)), gridPattern(12))
	default:
		return view.alphaAt(float64(int(p.X)), float64(int(p.Y)), pattern8)
	}
}

func generateErrorHeatmap(s *Scene, m Metrics) error {
	maxErr := 0.72
	clipDiff := coverageDiff(s.Coverage["clip"], s.Coverage["truth"])
	a2cDiff := coverageDiff(s.Coverage["a2c8"], s.Coverage["truth"])
	panels := []Panel{
		{Title: fmt.Sprintf("CLIP ERROR / MAE %.3f", m.ClipMAE), Image: heatImage(clipDiff, 320, 320, maxErr)},
		{Title: fmt.Sprintf("A2C 8X ERROR / MAE %.3f", m.A2C8MAE), Image: heatImage(a2cDiff, 320, 320, maxErr)},
	}
	return savePNG("artifacts/08_error_heatmap.png", composePanels(panels, 320, 320, 30, 12, 6))
}

func generateZoom(s *Scene, roi image.Rectangle) error {
	panels := renderZoomPanels(s, roi)
	img := composePanels(panels, 300, 300, 30, 12, 6)
	// Mark the magnified region in the overview at the top-right of panel one.
	drawText(img, 1050, 10, 1, "64X ROI / 4.7X ZOOM", headerDim)
	return savePNG("artifacts/09_zoom_edge_vein.png", img)
}

func generateSampleMasks() error {
	panels := []Panel{
		{Title: "8X ROTATED SAMPLE GRID", Image: drawSampleFootprint(228, 150, pattern8, "")},
		{Title: "4X ROTATED SAMPLE GRID", Image: drawSampleFootprint(228, 150, pattern4, "")},
	}
	img := composePanels(panels, 228, 150, 30, 8, 6)
	drawText(img, 6, 8, 1, "FIXED SAMPLES - NO PER-FRAME DITHER", headerDim)
	return savePNG("artifacts/10_sample_mask.png", img)
}

func generateCoverageParse(s *Scene) error {
	cov := s.Coverage["a2c8"]
	covImg := heatImage(cov, 320, 320, 1.0)
	panels := []Panel{
		{Title: "CONTINUOUS ALPHA", Image: s.Alpha320},
		{Title: "8X COVERAGE PARSE", Image: covImg},
		{Title: "PARSED SHADOW", Image: s.Shadow["a2c8"]},
		{Title: "REFERENCE TRUTH", Image: s.Shadow["truth"]},
	}
	return savePNG("artifacts/11_coverage_parse.png", composePanels(panels, 320, 320, 30, 12, 6))
}

func generateFarScene() (Metrics, error) {
	const w, h = 320, 320
	view := ShadowView{
		Center: Vec2{160, 160},
		Scale:  shadowScale * 0.38,
		Wind:   WindState{Squash: 1},
	}
	clip := renderCoverage(view, w, h, "clip")
	a2c := renderCoverage(view, w, h, "a2c8")
	truth := renderCoverage(view, w, h, "truth")
	m := Metrics{
		FarClipMAE: mae(clip, truth),
		FarA2CMAE:  mae(a2c, truth),
	}
	panels := []Panel{
		{Title: "FAR CLIP MINIFIED", Image: coverageImage(clip, w, h)},
		{Title: "FAR A2C 8X", Image: coverageImage(a2c, w, h)},
		{Title: "FAR TRUTH 12X SS", Image: coverageImage(truth, w, h)},
	}
	return m, savePNG("artifacts/14_far_minified.png", composePanels(panels, w, h, 30, 12, 6))
}

func generateFlickerHeatmap(clipFrames, a2cFrames [][]float64, m Metrics, w, h int) error {
	clipVar, clipAvg := varianceMap(clipFrames, w, h)
	a2cVar, a2cAvg := varianceMap(a2cFrames, w, h)
	m.ClipVariance = clipAvg
	m.A2CVariance = a2cAvg
	maxVar := max(clipAvg, a2cAvg) * 1.15
	panels := []Panel{
		{Title: fmt.Sprintf("CLIP VARIANCE / %.4f", clipAvg), Image: heatImage(clipVar, w, h, maxVar)},
		{Title: fmt.Sprintf("A2C 8X VARIANCE / %.4f", a2cAvg), Image: heatImage(a2cVar, w, h, maxVar)},
	}
	return savePNG("artifacts/12_flicker_heatmap.png", composePanels(panels, w, h, 30, 12, 6))
}

func overlayLabel(img *image.RGBA, x, y int, text string, scale int, ink color.RGBA) {
	draw.Draw(img, image.Rect(x-3, y-2, x+textWidth(text, scale)+3, y+7*scale+2),
		&image.Uniform{C: color.RGBA{20, 20, 23, 235}}, image.Point{}, draw.Src)
	drawText(img, x, y, scale, text, ink)
}
