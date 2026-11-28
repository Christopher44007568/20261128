package vtex

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
)

type MemoryReportData struct {
	Samples   []Sample
	Frames    []FrameReport
	Capacity  int
	Evictions []Eviction
}

func RenderMemoryCurve(data MemoryReportData) *image.RGBA {
	const w, h = 1280, 720
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	drawReportBackground(img)
	DrawTextShadow(img, 34, 24, "CACHE MEMORY CURVE", 3,
		color.RGBA{R: 228, G: 247, B: 242, A: 255}, color.RGBA{A: 255})
	DrawText(img, 36, 58,
		"RESIDENT / REFERENCED / PINNED / STALE / PENDING BY LOAD AND EVICTION EVENT",
		2, color.RGBA{R: 126, G: 178, B: 181, A: 255})

	peak, final := 0, 0
	for _, sample := range data.Samples {
		if sample.ResidentBytes > peak {
			peak = sample.ResidentBytes
		}
		if sample.Label == "end" {
			final = sample.ResidentBytes
		}
	}
	summary := fmt.Sprintf("CAPACITY %d KB    PEAK %d KB    FINAL %d KB    EVICTIONS %02d",
		data.Capacity/1024, peak/1024, final/1024, len(data.Evictions))
	DrawText(img, 36, 90, summary, 2, color.RGBA{R: 222, G: 216, B: 167, A: 255})

	plot := image.Rect(84, 144, 1228, 552)
	blendRect(img, plot, color.RGBA{R: 4, G: 12, B: 17, A: 255}, 0.64)
	strokeRect(img, plot, 1, color.RGBA{R: 45, G: 73, B: 81, A: 255})

	yMaxBytes := maxInt(peak, data.Capacity)
	for _, sample := range data.Samples {
		yMaxBytes = maxInt(yMaxBytes, sample.PendingBytes)
	}
	yMaxKB := int(math.Ceil(float64(yMaxBytes)/1024/128.0)) * 128
	if yMaxKB < 256 {
		yMaxKB = 256
	}
	drawYAxis(img, plot, yMaxKB)
	drawFrameBands(img, plot, data.Samples)
	drawMemorySeries(img, plot, yMaxKB, data.Samples)
	drawCapacityLine(img, plot, yMaxKB, data.Capacity)
	drawEvictionMarks(img, plot, yMaxKB, data.Samples)
	drawMemoryLegend(img)
	drawFrameLabels(img, plot, data.Samples)
	return img
}

func drawYAxis(img *image.RGBA, plot image.Rectangle, yMaxKB int) {
	grid := color.RGBA{R: 27, G: 50, B: 58, A: 255}
	axis := color.RGBA{R: 112, G: 141, B: 149, A: 255}
	steps := 8
	for i := 0; i <= steps; i++ {
		y := plot.Max.Y - int(float64(plot.Dy())*float64(i)/float64(steps))
		drawLine(img, plot.Min.X, y, plot.Max.X, y, grid)
		label := fmt.Sprintf("%d", yMaxKB*i/steps)
		DrawText(img, 18, y-3, label, 1, axis)
	}
	DrawText(img, 18, plot.Min.Y-20, "KB", 1, axis)
	drawLine(img, plot.Min.X, plot.Min.Y, plot.Min.X, plot.Max.Y, axis)
	drawLine(img, plot.Min.X, plot.Max.Y, plot.Max.X, plot.Max.Y, axis)
}

func drawFrameBands(img *image.RGBA, plot image.Rectangle, samples []Sample) {
	if len(samples) < 2 {
		return
	}
	seen := map[int]bool{}
	order := []int{}
	for _, sample := range samples {
		if !seen[sample.Frame] {
			seen[sample.Frame] = true
			order = append(order, sample.Frame)
		}
	}
	for i, frame := range order {
		start, end := sampleIndexRange(samples, frame)
		x0 := sampleX(plot, len(samples), start)
		x1 := sampleX(plot, len(samples), end)
		fill := color.RGBA{R: 13, G: 30, B: 37, A: 255}
		if frame == 1 {
			fill = color.RGBA{R: 38, G: 30, B: 19, A: 255}
		}
		if i%2 == 0 && frame >= 0 {
			blendRect(img, image.Rect(x0, plot.Min.Y+1, x1, plot.Max.Y), fill, 0.20)
		}
		if i > 0 {
			drawDashedLine(img, x0, plot.Min.Y, x0, plot.Max.Y, 3, 4,
				color.RGBA{R: 47, G: 69, B: 75, A: 255})
		}
	}
}

func drawMemorySeries(img *image.RGBA, plot image.Rectangle, yMaxKB int, samples []Sample) {
	if len(samples) < 2 {
		return
	}
	series := []struct {
		color color.RGBA
		value func(Sample) int
		width int
	}{
		{color.RGBA{R: 117, G: 225, B: 208, A: 255}, func(s Sample) int { return s.ResidentBytes }, 2},
		{color.RGBA{R: 72, G: 206, B: 145, A: 255}, func(s Sample) int { return s.ReferencedBytes }, 2},
		{color.RGBA{R: 219, G: 175, B: 78, A: 255}, func(s Sample) int { return s.PinnedBytes }, 1},
		{color.RGBA{R: 77, G: 151, B: 198, A: 255}, func(s Sample) int { return s.UnreferencedBytes }, 1},
	}
	for _, item := range series {
		drawValueSeries(img, plot, yMaxKB, samples, item.color, item.width, item.value)
	}
	drawValueSeries(img, plot, yMaxKB, samples,
		color.RGBA{R: 244, G: 176, B: 64, A: 255}, 1,
		func(s Sample) int { return s.PendingBytes })
}

func drawValueSeries(
	img *image.RGBA,
	plot image.Rectangle,
	yMaxKB int,
	samples []Sample,
	ink color.RGBA,
	width int,
	value func(Sample) int,
) {
	for i := 0; i < len(samples)-1; i++ {
		x0 := sampleX(plot, len(samples), i)
		x1 := sampleX(plot, len(samples), i+1)
		y0 := sampleY(plot, yMaxKB, value(samples[i]))
		y1 := sampleY(plot, yMaxKB, value(samples[i+1]))
		for off := 0; off < width; off++ {
			drawLine(img, x0, y0+off, x1, y1+off, ink)
		}
	}
}

func drawCapacityLine(img *image.RGBA, plot image.Rectangle, yMaxKB, capacity int) {
	y := sampleY(plot, yMaxKB, capacity)
	drawDashedLine(img, plot.Min.X, y, plot.Max.X, y, 8, 5,
		color.RGBA{R: 230, G: 99, B: 103, A: 255})
	label := fmt.Sprintf("CAP %d KB", capacity/1024)
	DrawText(img, plot.Max.X-TextWidth(label, 2)-10, y-18, label, 2,
		color.RGBA{R: 240, G: 137, B: 139, A: 255})
}

func drawEvictionMarks(img *image.RGBA, plot image.Rectangle, yMaxKB int, samples []Sample) {
	for i, sample := range samples {
		if !strings.HasPrefix(sample.Label, "evict ") {
			continue
		}
		x := sampleX(plot, len(samples), i)
		y := sampleY(plot, yMaxKB, sample.ResidentBytes)
		fillRect(img, x-3, y-3, 7, 7, color.RGBA{R: 246, G: 92, B: 99, A: 255})
	}
}

func drawMemoryLegend(img *image.RGBA) {
	type item struct {
		text string
		ink  color.RGBA
	}
	items := []item{
		{"RESIDENT", color.RGBA{R: 117, G: 225, B: 208, A: 255}},
		{"REFERENCED", color.RGBA{R: 72, G: 206, B: 145, A: 255}},
		{"PINNED", color.RGBA{R: 219, G: 175, B: 78, A: 255}},
		{"STALE R0", color.RGBA{R: 77, G: 151, B: 198, A: 255}},
		{"PENDING", color.RGBA{R: 244, G: 176, B: 64, A: 255}},
		{"EVICT MARK", color.RGBA{R: 246, G: 92, B: 99, A: 255}},
	}
	x := 84
	y := 112
	for _, item := range items {
		drawLine(img, x, y+5, x+18, y+5, item.ink)
		if item.text == "PENDING" {
			drawDashedLine(img, x, y+5, x+18, y+5, 4, 3, item.ink)
		}
		DrawText(img, x+24, y, item.text, 1, item.ink)
		x += TextWidth(item.text, 1) + 62
	}
}

func drawFrameLabels(img *image.RGBA, plot image.Rectangle, samples []Sample) {
	if len(samples) == 0 {
		return
	}
	labels := map[int]string{
		-1: "WARM",
		0:  "F0",
		1:  "F1",
		2:  "F2",
	}
	seen := map[int]bool{}
	for _, sample := range samples {
		if seen[sample.Frame] {
			continue
		}
		seen[sample.Frame] = true
		start, end := sampleIndexRange(samples, sample.Frame)
		x := (sampleX(plot, len(samples), start) + sampleX(plot, len(samples), end)) / 2
		label := labels[sample.Frame]
		DrawText(img, x-TextWidth(label, 1)/2, plot.Max.Y+10, label, 1,
			color.RGBA{R: 139, G: 163, B: 170, A: 255})
	}
	DrawText(img, 84, plot.Max.Y+34,
		"F0 CACHED   /   F1 MISS + PARENT MIP   /   F2 ARRIVE + EVICT",
		2, color.RGBA{R: 105, G: 131, B: 139, A: 255})
	DrawText(img, 84, plot.Max.Y+58,
		"LOAD SAMPLES PRECEDE RECLAIM   /   RED DASH = 14-PAGE CAPACITY",
		2, color.RGBA{R: 87, G: 111, B: 119, A: 255})
}

func sampleIndexRange(samples []Sample, frame int) (int, int) {
	start, end := -1, -1
	for i, sample := range samples {
		if sample.Frame != frame {
			continue
		}
		if start < 0 {
			start = i
		}
		end = i
	}
	if start < 0 {
		return 0, 0
	}
	return start, end
}

func sampleX(plot image.Rectangle, sampleCount, index int) int {
	if sampleCount <= 1 {
		return plot.Min.X
	}
	return plot.Min.X + int(float64(index)/float64(sampleCount-1)*float64(plot.Dx()-1))
}

func sampleY(plot image.Rectangle, yMaxKB, bytes int) int {
	kb := float64(bytes) / 1024
	return plot.Max.Y - int(kb/float64(yMaxKB)*float64(plot.Dy()-1))
}
