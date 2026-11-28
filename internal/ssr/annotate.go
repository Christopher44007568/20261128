package ssr

import (
	"image"
	"image/color"
)

// LegendEntry is one colored row in a diagram legend.
type LegendEntry struct {
	Label string
	Color color.RGBA
}

// DrawPanel draws a semi-transparent panel with a title and legend rows.
func DrawPanel(img *image.RGBA, x, y, width, rows int, title string, entries []LegendEntry) {
	scale := 2
	rowH := 22
	height := 34 + len(entries)*rowH + 8
	fillRect(img, x, y, x+width, y+height, darkPanel)
	DrawText(img, x+10, y+8, scale, title, white)
	for i, e := range entries {
		ry := y + 34 + i*rowH
		fillRect(img, x+10, ry, x+10+16, ry+12, e.Color)
		DrawText(img, x+34, ry-2, scale-1, e.Label, white)
	}
}

// FallbackStats counts reflective pixels per fallback category.
type FallbackStats struct {
	TotalReflective int
	Hits            int
	OffScreen       int
	Thickness       int
	MaxSteps        int
	BehindCam       int
	GuardRejects    int
}

func ComputeStats(f *Frame) FallbackStats {
	s := FallbackStats{}
	for i, reason := range f.MaskReason {
		if reason == FallbackNonReflect {
			continue
		}
		s.TotalReflective++
		switch reason {
		case FallbackNone:
			s.Hits++
		case FallbackOffScreen:
			s.OffScreen++
		case FallbackThickness:
			s.Thickness++
		case FallbackMaxSteps:
			s.MaxSteps++
		case FallbackBehindCam:
			s.BehindCam++
		}
		if f.GuardPixels[i] {
			s.GuardRejects++
		}
	}
	return s
}

// MaskLegend is the shared fallback-mask legend.
func MaskLegend() (string, []LegendEntry) {
	return "FALLBACK MASK", []LegendEntry{
		{"SSR HIT", maskHit},
		{"OFF SCREEN", maskOffScreen},
		{"THICKNESS GUARD", maskThickness},
		{"GUARD MARK", maskGuardMark},
		{"RAY BUDGET", maskMaxSteps},
		{"BEHIND CAMERA", maskBehind},
		{"NOT REFLECTIVE", maskNonRefl},
	}
}

// AnnotateMask adds the legend to a mask image.
func AnnotateMask(img *image.RGBA) {
	title, entries := MaskLegend()
	DrawPanel(img, 12, 12, 250, len(entries), title, entries)
}

// AnnotateConfidence adds the heat scale legend.
func AnnotateConfidence(img *image.RGBA) {
	entries := []LegendEntry{
		{"HIGH 1.0", heatColor(1)},
		{"0.75", heatColor(0.75)},
		{"0.5", heatColor(0.5)},
		{"0.25", heatColor(0.25)},
		{"LOW 0.0", heatColor(0.01)},
	}
	DrawPanel(img, 12, 12, 200, len(entries), "CONFIDENCE", entries)
}

// AnnotateComposite adds the fallback-range legend to a composite image.
func AnnotateComposite(img *image.RGBA, f *Frame) {
	entries := []LegendEntry{
		{"HATCH: ENV FALLBACK", maskOffScreen},
		{"GUARD REJECT", maskGuardMark},
		{"SSR HIT", maskHit},
		{"THICKNESS GUARD", maskThickness},
		{"RAY BUDGET", maskMaxSteps},
	}
	DrawPanel(img, 12, 12, 250, len(entries), "SSR RANGE", entries)

	s := ComputeStats(f)
	scale := 2
	label := percentLine("SSR HIT", s.Hits, s.TotalReflective)
	DrawText(img, 12, img.Bounds().Dy()-26, scale, label, white)
}

func percentLine(prefix string, part, total int) string {
	if total == 0 {
		return prefix + " 0%"
	}
	pct := int(100 * float64(part) / float64(total))
	return prefix + " " + itoa(pct) + "%"
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [16]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// White exposes the shared light text color for external diagram helpers.
func White() color.RGBA { return white }

// DarkText is the dark label color for use on light label bands.
func DarkText() color.RGBA { return color.RGBA{24, 27, 33, 255} }
