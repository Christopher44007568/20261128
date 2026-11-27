package render

import (
	"fmt"

	"halfres-upscale/upscale"
)

const (
	margin       = 32
	panelW       = 512
	panelH       = 320
	headerH      = 42
	gap          = 26
	cols         = 3
	bottomSpace  = 70
	footerHeight = 38
)

// AlgorithmResult is one reconstructed panel in the comparison collage.
type AlgorithmResult struct {
	Title   string
	Frame   *upscale.Frame
	Error   *upscale.ErrorMap
	Accent  upscale.Color
	Heatmap bool
}

// Comparison lays out the low-resolution source, up to three algorithm
// results, and an edge-error heatmap on a fixed six-panel canvas.
func Comparison(low *upscale.Frame, results []AlgorithmResult) *upscale.Frame {
	if len(results) > 4 {
		results = results[:4]
	}
	width := margin*2 + cols*panelW + (cols-1)*gap
	rows := 2
	height := margin*2 + rows*(headerH+panelH) + gap + bottomSpace
	out := upscale.NewFrame(width, height)
	fillRect(out, 0, 0, width, height, rgb(0.025, 0.035, 0.065))
	drawBackdrop(out)

	panelX := func(col int) int { return margin + col*(panelW+gap) }
	panelY := func(row int) int { return margin + row*(headerH+panelH+gap) }

	lowAccent := rgb(0.48, 0.56, 0.68)
	drawHeader(out, panelX(0), panelY(0), "LOW-RES INPUT", "256X160 / NEAREST", lowAccent)
	drawFrameRegion(out, panelX(0), panelY(0)+headerH, low, true)

	accent := []upscale.Color{
		rgb(0.34, 0.74, 0.92),
		rgb(0.98, 0.69, 0.28),
		rgb(0.42, 0.84, 0.63),
		rgb(0.78, 0.64, 0.96),
	}
	for i, result := range results {
		x := panelX((i + 1) % cols)
		y := panelY((i + 1) / cols)
		note := metricNote(result.Error)
		drawHeader(out, x, y, result.Title, note, accent[i])
		if result.Heatmap {
			drawFrameRegion(out, x, y+headerH, result.Frame, false)
		} else {
			drawFrameRegion(out, x, y+headerH, result.Frame, false)
		}
	}

	drawMetricsPanel(out, panelX(2), panelY(1), results)
	drawFooter(out)
	return out
}

func drawBackdrop(dst *upscale.Frame) {
	for y := 0; y < dst.Height; y++ {
		for x := 0; x < dst.Width; x++ {
			v := 0.012 * float64(x) / float64(dst.Width)
			c := rgb(0.025+v, 0.035+v, 0.065+v*0.5)
			dst.Set(x, y, c)
		}
	}
}

func drawHeader(dst *upscale.Frame, x, y int, title, note string, accent upscale.Color) {
	fillRect(dst, x, y, x+panelW, y+headerH, rgb(0.075, 0.095, 0.145))
	fillRect(dst, x, y, x+panelW, y+3, accent)
	drawText(dst, x+14, y+13, title, 2, rgb(0.91, 0.92, 0.89))
	if note != "" {
		nx := x + panelW - 14 - textWidth(note, 1)
		drawText(dst, nx, y+17, note, 1, accent)
	}
}

func drawFrameRegion(dst *upscale.Frame, px, py int, src *upscale.Frame, nearest bool) {
	for y := 0; y < panelH; y++ {
		for x := 0; x < panelW; x++ {
			sx := x * src.Width / panelW
			sy := y * src.Height / panelH
			if nearest {
				sx = min(src.Width-1, x*src.Width/panelW)
				sy = min(src.Height-1, y*src.Height/panelH)
			}
			c := src.At(sx, sy)
			bg := checkerColor(px+x, py+y)
			dst.Set(px+x, py+y, over(c, bg))
		}
	}
	for y := 0; y < panelH; y++ {
		dst.Set(px, py+y, rgb(0.12, 0.15, 0.21))
		dst.Set(px+panelW-1, py+y, rgb(0.12, 0.15, 0.21))
	}
	for x := 0; x < panelW; x++ {
		dst.Set(px+x, py, rgb(0.12, 0.15, 0.21))
		dst.Set(px+x, py+panelH-1, rgb(0.12, 0.15, 0.21))
	}
}

func checkerColor(x, y int) upscale.Color {
	const tile = 18
	if ((x/tile)+(y/tile))%2 == 0 {
		return rgb(0.085, 0.095, 0.115)
	}
	return rgb(0.125, 0.135, 0.155)
}

func over(src, bg upscale.Color) upscale.Color {
	a := src.A + bg.A*(1-src.A)
	if a <= 1e-12 {
		return upscale.Color{}
	}
	return upscale.Color{
		R: (src.R*src.A + bg.R*bg.A*(1-src.A)) / a,
		G: (src.G*src.A + bg.G*bg.A*(1-src.A)) / a,
		B: (src.B*src.A + bg.B*bg.A*(1-src.A)) / a,
		A: a,
	}
}

func metricNote(e *upscale.ErrorMap) string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("EDGE %.4f", e.EdgeMean)
}

func drawMetricsPanel(dst *upscale.Frame, x, y int, results []AlgorithmResult) {
	drawHeader(dst, x, y, "METRICS", "LOWER IS BETTER", rgb(0.56, 0.67, 0.96))
	fillRect(dst, x, y+headerH, x+panelW, y+headerH+panelH, rgb(0.045, 0.060, 0.095))
	drawText(dst, x+16, y+headerH+14, "PREMULTIPLIED RGBA ERROR", 1, rgb(0.50, 0.57, 0.70))
	drawText(dst, x+16, y+headerH+29, "REFERENCE VS 2X RECONSTRUCTION", 1, rgb(0.38, 0.44, 0.56))

	colW := 164
	column := 0
	for _, result := range results {
		if result.Heatmap {
			continue
		}
		i := column
		column++
		cx := x + 16 + i*colW
		cy := y + headerH + 58
		drawText(dst, cx, cy, result.Title, 1, result.Accent)
		if result.Error == nil {
			continue
		}
		stats := [][2]string{
			{"MEAN", fmt.Sprintf("%.4f", result.Error.Mean)},
			{"EDGE", fmt.Sprintf("%.4f", result.Error.EdgeMean)},
			{"P95", fmt.Sprintf("%.4f", result.Error.P95)},
			{"COVER", fmt.Sprintf("%.2f%%", result.Error.CoverageError*100)},
		}
		for j, stat := range stats {
			rowY := cy + 18 + j*18
			drawText(dst, cx, rowY, stat[0], 1, rgb(0.42, 0.48, 0.60))
			drawText(dst, cx+52, rowY, stat[1], 1, rgb(0.86, 0.88, 0.86))
		}
	}

	legendY := y + headerH + panelH - 54
	drawText(dst, x+16, legendY-14, "HEATMAP SCALE", 1, rgb(0.42, 0.48, 0.60))
	for i := 0; i < 240; i++ {
		t := float64(i) / 239
		c := heatGradient(t)
		fillRect(dst, x+16+i, legendY, x+16+i+1, legendY+10, c)
	}
	drawText(dst, x+16, legendY+15, "0", 1, rgb(0.55, 0.60, 0.70))
	drawText(dst, x+246, legendY+15, "MAX", 1, rgb(0.55, 0.60, 0.70))
}

func heatGradient(t float64) upscale.Color {
	if t < 0.33 {
		u := t / 0.33
		return rgb(0.015+0.42*u, 0.025+0.09*u, 0.045+0.015*u)
	}
	if t < 0.70 {
		u := (t - 0.33) / 0.37
		return rgb(0.435+0.50*u, 0.115+0.43*u, 0.06+0.02*u)
	}
	u := (t - 0.70) / 0.30
	return rgb(0.935+0.065*u, 0.545+0.40*u, 0.08+0.78*u)
}

func drawFooter(dst *upscale.Frame) {
	y := dst.Height - 34
	fillRect(dst, margin, y-10, dst.Width-margin, y-9, rgb(0.15, 0.19, 0.28))
	drawText(dst, margin, y, "HALF-RES EDGE RECOVERY - DEPTH GUIDE - FRACTIONAL COVERAGE", 1, rgb(0.48, 0.54, 0.66))
}

func rgb(r, g, b float64) upscale.Color {
	return upscale.Color{R: r, G: g, B: b, A: 1}
}
