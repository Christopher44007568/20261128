package report

import (
	"fmt"
	"io"
	"math"
)

type svgWriter struct {
	w   io.Writer
	err error
}

func newSVGWriter(w io.Writer, width, height int) *svgWriter {
	s := &svgWriter{w: w}
	s.raw(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="Verdana, sans-serif">`,
		width, height, width, height))
	return s
}

func (s *svgWriter) open() {
	s.raw(`<rect width="100%" height="100%" fill="#0d1117"/>`)
}

func (s *svgWriter) raw(svg string) {
	if s.err != nil {
		return
	}
	_, s.err = fmt.Fprintln(s.w, svg)
}

func (s *svgWriter) background() {
	s.raw(fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" fill="#161b22" stroke="#30363d"/>`,
		margin, margin, chartW-2*margin, chartH-2*margin))
}

func (s *svgWriter) grid(plotW, plotH, maxCount int) {
	for i := 0; i <= 4; i++ {
		y := margin + float64(plotH)*float64(i)/4
		s.raw(fmt.Sprintf(`<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#21262d" stroke-width="1"/>`,
			margin, y, chartW-margin, y))
		countLabel := maxCount * (4 - i) / 4
		fracLabel := float64(4-i) / 4
		s.raw(fmt.Sprintf(`<text x="%d" y="%.1f" fill="#8b949e" font-size="11" text-anchor="end">%d</text>`,
			margin-6, y+4, countLabel))
		s.raw(fmt.Sprintf(`<text x="%d" y="%.1f" fill="#8b949e" font-size="11">%.2f</text>`,
			chartW-margin+6, y+4, fracLabel))
	}
	for i := 0; i <= 6; i++ {
		x := margin + float64(plotW)*float64(i)/6
		s.raw(fmt.Sprintf(`<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#21262d" stroke-width="1"/>`,
			x, margin, x, chartH-margin))
	}
	s.raw(fmt.Sprintf(`<text x="%d" y="%d" fill="#c9d1d9" font-size="12" text-anchor="middle">frame</text>`,
		chartW/2, chartH-12))
}

func (s *svgWriter) axes(plotW, plotH, maxCount int) {
	s.raw(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#8b949e"/>`,
		margin, chartH-margin, chartW-margin, chartH-margin))
	s.raw(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#8b949e"/>`,
		margin, margin, margin, chartH-margin))
	_ = plotW
	_ = maxCount
}

// line draws a series as filled quadrilateral segments. Filled polygons
// render in every SVG rasterizer, including minimal ones that ignore
// stroke-based lines and transform attributes.
func (s *svgWriter) line(frames int, x func(int) float64, y func(int) float64, color string, width float64) {
	for i := 1; i < frames; i++ {
		x0, y0 := x(i-1), y(i-1)
		x1, y1 := x(i), y(i)
		dx, dy := x1-x0, y1-y0
		length := math.Hypot(dx, dy)
		if length < 0.5 {
			continue
		}
		// Unit perpendicular to the segment, scaled to half the line width.
		px := -dy / length * width / 2
		py := dx / length * width / 2
		s.raw(fmt.Sprintf(
			`<polygon points="%.2f,%.2f %.2f,%.2f %.2f,%.2f %.2f,%.2f" fill="%s"/>`,
			x0+px, y0+py, x1+px, y1+py, x1-px, y1-py, x0-px, y0-py, color))
	}
}

func (s *svgWriter) legend() {
	items := []struct {
		label, color string
	}{
		{"candidates", seriesColors["candidates"]},
		{"ground-truth visible", seriesColors["ground_visible"]},
		{"naive false culls", seriesColors["naive_false"]},
		{"conservative false culls", seriesColors["cons_false"]},
		{"truth screen coverage", seriesColors["truth_coverage"]},
		{"naive hole coverage", seriesColors["naive_hole"]},
	}
	colW := 150
	startX := margin
	for i, item := range items {
		col := i % 3
		row := i / 3
		x := startX + col*colW*2
		y := 34 + row*16
		s.raw(fmt.Sprintf(`<rect x="%d" y="%d" width="22" height="4" fill="%s"/>`,
			x, y-3, item.color))
		s.raw(fmt.Sprintf(`<text x="%d" y="%d" fill="#c9d1d9" font-size="12">%s</text>`,
			x+28, y+4, item.label))
	}
}

func (s *svgWriter) title(text string) {
	s.raw(fmt.Sprintf(`<text x="%d" y="%d" fill="#e6edf3" font-size="15" font-weight="bold" text-anchor="middle">%s</text>`,
		chartW/2, 20, text))
	s.raw(`</svg>`)
}
