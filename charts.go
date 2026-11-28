package main

import (
	"image"
	"image/color"
	"sort"
)

const panelW, panelH = 560, 350

// timingChart draws per-tier pixel-time heatmaps and a total-time bar chart.
func timingChart(frames []*frame) *image.RGBA {
	gap, pad, header := 18, 24, 46
	n := len(frames)
	W := pad*2 + n*panelW + (n-1)*gap
	H := pad + header + panelH + 90
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fill(img, colorRGB(24, 27, 34))

	allNS := make([]float64, 0)
	for _, fr := range frames {
		allNS = append(allNS, fr.ns...)
	}
	// Percentile scaling prevents a handful of GC/noisy pixels from
	// flattening the whole heatmap; bars still use raw total time.
	sort.Float64s(allNS)
	maxNS := allNS[int(float64(len(allNS))*0.99)]

	drawText(img, pad, pad, 2, "PER-PIXEL TIME (NS) AND TOTAL RENDER TIME", 235, 238, 245)

	for i, fr := range frames {
		ox := pad + i*(panelW+gap)
		oy := pad + header
		// Log-ish normalization keeps fringe differences visible while
		// retaining one shared scale across all three tiers.
		drawHeatmap(img, ox, oy, panelW, panelH-60, fr, maxNS)
		label := upper(fr.q.name)
		drawText(img, ox, oy-16, 2, label, 230, 230, 235)
		total := ms(fr.elapsed)
		txt := label + " " + ftoa(total, 2) + " MS"
		drawText(img, ox, oy+panelH-50, 2, txt, 200, 215, 235)
		drawBar(img, ox, oy+panelH-26, panelW, 14, total/maxTotal(frames), heatColor(float64(i)/float64(n-1)))
	}
	return img
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

func drawHeatmap(img *image.RGBA, ox, oy, w, h int, fr *frame, maxNS float64) {
	for y := 0; y < h; y++ {
		sy := y * fr.q.height / h
		for x := 0; x < w; x++ {
			sx := x * fr.q.width / w
			v := fr.ns[sy*fr.q.width+sx] / maxNS
			img.Set(ox+x, oy+y, heatColor(v))
		}
	}
	frameRect(img, ox, oy, w, h, colorRGB(60, 66, 78))
}

func drawBar(img *image.RGBA, x, y, w, h int, frac float64, c color.Color) {
	fillRect(img, x, y, w, h, colorRGB(45, 50, 60))
	fw := int(float64(w) * clamp01(frac))
	fillRect(img, x, y, fw, h, c)
}

func frameRect(img *image.RGBA, x, y, w, h int, c color.Color) {
	for i := 0; i < w; i++ {
		img.Set(x+i, y, c)
		img.Set(x+i, y+h-1, c)
	}
	for i := 0; i < h; i++ {
		img.Set(x, y+i, c)
		img.Set(x+w-1, y+i, c)
	}
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.Color) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			img.Set(x+dx, y+dy, c)
		}
	}
}

func fill(img *image.RGBA, c color.Color) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

func maxTotal(frames []*frame) float64 {
	m := 0.0
	for _, fr := range frames {
		if v := ms(fr.elapsed); v > m {
			m = v
		}
	}
	return m
}
