package report

import (
	"fmt"
	"io"

	"frustumdiag/internal/sim"
)

const (
	chartW = 960
	chartH = 460
	margin = 56
)

var seriesColors = map[string]string{
	"candidates":     "#e6edf3",
	"ground_visible": "#3fb950",
	"naive_false":    "#f85149",
	"cons_false":     "#a371f7",
	"truth_coverage": "#58a6ff",
	"naive_hole":     "#ff7b72",
}

// WriteOverlayChart draws candidate count, ground-truth visibility, false
// culls and screen coverage on a single shared frame axis.
func WriteOverlayChart(w io.Writer, r sim.Result) error {
	cw := newSVGWriter(w, chartW, chartH)
	cw.open()

	plotW := chartW - 2*margin
	plotH := chartH - 2*margin
	frames := r.Params.Frames
	maxCount := 1
	for _, f := range r.Frames {
		if f.Candidates > maxCount {
			maxCount = f.Candidates
		}
	}

	cw.background()
	cw.grid(plotW, plotH, maxCount)
	cw.axes(plotW, plotH, maxCount)

	x := func(frame int) float64 {
		return margin + float64(frame)/float64(frames-1)*float64(plotW)
	}
	yCount := func(v int) float64 {
		return margin + float64(plotH) - float64(v)/float64(maxCount)*float64(plotH)
	}
	yFrac := func(v float64) float64 {
		return margin + float64(plotH) - v*float64(plotH)
	}

	// Count-based series on the left axis.
	cw.line(frames, x, func(i int) float64 { return yCount(r.Frames[i].GroundVisible) }, seriesColors["ground_visible"], 2)
	cw.line(frames, x, func(i int) float64 { return yCount(r.Frames[i].Naive.FalseCulled) }, seriesColors["naive_false"], 2)
	cw.line(frames, x, func(i int) float64 { return yCount(r.Frames[i].Conservative.FalseCulled) }, seriesColors["cons_false"], 2)

	// Fraction-based coverage series on the right 0..1 axis.
	cw.line(frames, x, func(i int) float64 { return yFrac(r.Frames[i].TruthCoverage) }, seriesColors["truth_coverage"], 2)
	cw.line(frames, x, func(i int) float64 { return yFrac(r.Frames[i].Naive.HoleCoverage) }, seriesColors["naive_hole"], 2)
	// Candidate count is constant at the top; draw it last with a bright
	// thin trace so it remains visible rather than hiding behind other lines.
	cw.line(frames, x, func(i int) float64 { return yCount(r.Frames[i].Candidates) }, seriesColors["candidates"], 1.6)

	cw.legend()
	cw.title("Per-frame overlay: candidates, visibility, false culls, screen coverage")
	return cw.err
}

// WritePathChart draws the top-down camera path with the worst false-cull
// frames highlighted, exposing where continuity breaks cluster.
func WritePathChart(w io.Writer, r sim.Result) error {
	cw := newSVGWriter(w, chartW, chartH)
	cw.open()

	minX, maxX, minZ, maxZ := bounds(r)
	toX := func(v float64) float64 {
		return margin + (v-minX)/(maxX-minX)*(chartW-2*margin)
	}
	toY := func(v float64) float64 {
		return margin + (v-minZ)/(maxZ-minZ)*(chartH-2*margin)
	}

	cw.background()

	// Camera path as connected filled dots (rasterizer-safe).
	for _, p := range r.Path {
		cw.raw(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="2.2" fill="#58a6ff"/>`,
			toX(p.Eye.X), toY(p.Eye.Z)))
	}

	// Mark frames with naive false culls along the path.
	badFrames := map[int]int{}
	for _, e := range r.Events {
		if e.Strategy == sim.Naive {
			badFrames[e.Frame]++
		}
	}
	for frame, weight := range badFrames {
		p := r.Path[frame]
		radius := 2.5 + float64(weight)*0.3
		if radius > 9 {
			radius = 9
		}
		cw.raw(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#f85149" fill-opacity="0.75"/>`,
			toX(p.Eye.X), toY(p.Eye.Z), radius))
	}

	cw.raw(`<rect x="56" y="408" width="12" height="12" fill="#f85149" fill-opacity="0.75"/><text x="74" y="418" fill="#c9d1d9" font-size="12">frames with false culls</text>`)
	cw.raw(`<rect x="238" y="413" width="32" height="5" fill="#58a6ff"/><text x="276" y="420" fill="#c9d1d9" font-size="12">camera path</text>`)
	cw.title("Camera path (top view) with naive false-cull frames")
	return cw.err
}

func bounds(r sim.Result) (minX, maxX, minZ, maxZ float64) {
	minX, maxX = r.Path[0].Eye.X, r.Path[0].Eye.X
	minZ, maxZ = r.Path[0].Eye.Z, r.Path[0].Eye.Z
	for _, p := range r.Path[1:] {
		minX = min(minX, p.Eye.X)
		maxX = max(maxX, p.Eye.X)
		minZ = min(minZ, p.Eye.Z)
		maxZ = max(maxZ, p.Eye.Z)
	}
	padX := (maxX - minX) * 0.1
	padZ := (maxZ - minZ) * 0.05
	return minX - padX, maxX + padX, minZ - padZ, maxZ + padZ
}
