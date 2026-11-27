package scene

import (
	"math"

	"halfres-upscale/upscale"
)

const (
	// Width and Height are the dimensions of the synthetic reference image.
	Width  = 512
	Height = 320
	// Scale is the logical half-resolution factor.
	Scale = 2

	depthForeground = 1.0
	depthBackground = 6.0
	depthFar        = 20.0
)

// Reference renders the full-resolution scene used both as the 2x reference
// and, after box downsampling, as the source of the low-resolution input.
// Text and railing deliberately include near-horizontal/vertical as well as
// sub-pixel-wide oblique strokes.
func Reference() *upscale.Frame {
	f := upscale.NewFrame(Width, Height)
	for i := range f.Depth {
		f.Depth[i] = depthFar
	}

	plate := newMask(Width, Height)
	plate.roundedBox(256, 160, 238, 142, 24, -0.025)
	composite(f, plate, plateColor, 0.93, depthBackground, 0.01)

	details := backgroundDetails()
	composite(f, details, detailColor, 0.30, depthBackground, 0.01)

	rail := railing()
	composite(f, rail, railColor, 1, depthForeground, 0.015)

	text := textMask()
	composite(f, text, textColor, 1, depthForeground, 0.015)

	return f
}

func plateColor(x, y int) upscale.Color {
	fx := float64(x) / float64(Width)
	fy := float64(y) / float64(Height)
	band := math.Mod(float64(x)+0.42*float64(y), 54)
	if band < 0 {
		band += 54
	}
	light := 0.0
	if band < 2.2 {
		light = 0.020
	}
	return upscale.Color{
		R: clamp(0.030+0.035*fy+light, 0, 1),
		G: clamp(0.045+0.042*fy+light*0.8, 0, 1),
		B: clamp(0.085+0.065*(1-fx)+light*0.45, 0, 1),
		A: 1,
	}
}

func detailColor(x, y int) upscale.Color {
	glow := clamp(1-absFloat(float64(x)-395)/210, 0, 1)
	return upscale.Color{
		R: 0.12 + 0.13*glow,
		G: 0.27 + 0.10*glow,
		B: 0.34,
		A: 1,
	}
}

func textColor(x, y int) upscale.Color {
	shade := 0.94 - 0.035*float64(y)/float64(Height)
	return upscale.Color{R: shade, G: shade - 0.035, B: shade - 0.13, A: 1}
}

func railColor(x, y int) upscale.Color {
	warm := 0.91 + 0.06*float64(Width-x)/float64(Width)
	return upscale.Color{R: warm, G: warm * 0.68, B: warm * 0.28, A: 1}
}

func backgroundDetails() *mask {
	m := newMask(Width, Height)
	for i := 0; i < 7; i++ {
		x := 38.0 + float64(i)*70
		m.stroke(x, 18, x-40, 306, 9)
	}
	m.stroke(24, 284, 488, 236, 1.2)
	return m
}

func railing() *mask {
	m := newMask(Width, Height)

	// Three long rails establish the diagonal silhouette.
	m.stroke(338, 85, 487, 226, 2.25)
	m.stroke(350, 66, 497, 207, 1.55)
	m.stroke(326, 106, 468, 251, 1.35)

	// Thin, closely spaced balusters make half-resolution aliasing obvious.
	for i := 0; i < 9; i++ {
		x := 339.0 + float64(i)*18
		y0 := 62.0 + float64(i)*3.0
		m.stroke(x, y0, x+76, 248, 1.35)
	}
	m.stroke(334, 246, 486, 238, 1.30)
	return m
}

func textMask() *mask {
	m := newMask(Width, Height)

	// R
	m.stroke(57, 88, 57, 210, 7.0)
	m.stroke(57, 91, 104, 91, 6.8)
	m.stroke(104, 91, 104, 144, 6.8)
	m.stroke(104, 144, 58, 144, 6.5)
	m.stroke(100, 144, 58, 210, 6.6)

	// A
	m.stroke(147, 210, 177, 88, 7.0)
	m.stroke(177, 88, 207, 210, 7.0)
	m.stroke(158, 165, 197, 165, 5.8)

	// I
	m.stroke(238, 88, 238, 210, 7.0)
	m.stroke(224, 88, 252, 88, 5.5)
	m.stroke(224, 210, 252, 210, 5.5)

	// L
	m.stroke(279, 88, 279, 209, 7.0)
	m.stroke(279, 207, 332, 207, 7.0)

	return m
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
