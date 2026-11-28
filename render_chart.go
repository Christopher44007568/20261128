package main

import "image"

// RenderCompareChart draws two stacked panels. Each panel normalizes its own
// metric, so flicker (small) and reference error (large) are both readable.
// Light-switch frames get a vertical red marker.
func RenderCompareChart(res *Result) *image.RGBA {
	const (
		W, H   = 860, 340
		plotL  = 86
		plotR  = 16
		topH   = 30
		panelH = 130
		gap    = 26
	)
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fillRect(img, 0, 0, W, H, colBG)
	drawText(img, 8, 7, 1, "CMP NAIVE VS CACHED "+res.Scenario, colText)

	plotW := W - plotL - plotR

	drawPanel(img, res, plotL, topH, plotW, panelH, "FLICKER PX",
		colNaive, colCached,
		func(m FrameMetrics) int { return m.NaiveFlicker },
		func(m FrameMetrics) int { return m.CachedFlicker })

	drawPanel(img, res, plotL, topH+panelH+gap, plotW, panelH, "REF ERROR",
		colErrN, colErrC,
		func(m FrameMetrics) int { return m.NaiveRefError },
		func(m FrameMetrics) int { return m.CachedRefError })

	// Shared legend at the bottom.
	ly := H - 14
	items := []struct {
		name string
		col  RGBA
	}{
		{"NAIVE", colNaive}, {"CACHED", colCached},
		{"NAIVE ERR", colErrN}, {"CACHED ERR", colErrC},
		{"SWITCH", colNaive},
	}
	lx := plotL
	for i, it := range items {
		fillRect(img, lx, ly, 9, 9, it.col)
		drawText(img, lx+12, ly+1, 1, it.name, colText)
		lx += textWidth(it.name, 1) + (26 - i)
	}
	return img
}

func drawPanel(img *image.RGBA, res *Result, x, y, w, h int, label string,
	colA, colB RGBA, getA, getB func(FrameMetrics) int) {
	drawText(img, 4, y+2, 1, label, colMuted)

	maxV := 1
	for _, m := range res.Metrics {
		maxV = maxInt(maxV, maxInt(getA(m), getB(m)))
	}

	for b := 0; b <= 2; b++ {
		gy := y + h*b/2
		drawLine(img, x, gy, x+w, gy, colPanel)
		val := maxV * (2 - b) / 2
		drawText(img, 6, gy-3, 1, compactNum(val), colMuted)
	}

	for _, sw := range res.ScenarioDef.Switches {
		sx := x + w*sw.Frame/(frameCount-1)
		for yy := y; yy < y+h; yy++ {
			img.Set(sx, yy, colNaive.color())
		}
	}

	plotSeries(img, res.Metrics, x, y, w, h, maxV, colA, getA)
	plotSeries(img, res.Metrics, x, y, w, h, maxV, colB, getB)
	rectBorder(img, x, y, w, h, colPanel)
}

func plotSeries(img *image.RGBA, ms []FrameMetrics, x, y, w, h, maxV int,
	col RGBA, get func(FrameMetrics) int) {
	var px, py int
	for i, m := range ms {
		cx := x + w*i/(frameCount-1)
		cy := y + h - h*get(m)/maxV
		if i > 0 {
			drawLine(img, px, py, cx, cy, col)
		}
		px, py = cx, cy
	}
}

func compactNum(v int) string {
	switch {
	case v >= 1000:
		return itoa(v/1000) + "k"
	default:
		return itoa(v)
	}
}
