package main

import (
	"image"
	"image/color"
	"math"
)

type Vec2 struct {
	X, Y float64
}

type WindState struct {
	Angle  float64
	Shear  float64
	Squash float64
}

type ShadowView struct {
	Center Vec2
	Scale  float64
	Wind   WindState
}

// windAt is a deterministic, looping, band-limited deformation. There is
// intentionally no per-frame noise or dither: the same coverage pattern is
// reused in every frame.
func windAt(frame, frames int) WindState {
	phase := 2 * math.Pi * float64(frame) / float64(frames)
	return WindState{
		Angle:  0.019*math.Sin(phase) + 0.0055*math.Sin(3*phase+0.55),
		Shear:  0.022*math.Sin(phase+0.85) + 0.005*math.Sin(3*phase+1.1),
		Squash: 1 + 0.005*math.Cos(2*phase+0.2),
	}
}

func (v ShadowView) inverse(x, y float64) Vec2 {
	dx := (x - v.Center.X) / v.Scale
	dy := (y - v.Center.Y) / v.Scale
	c, s := math.Cos(v.Wind.Angle), math.Sin(v.Wind.Angle)
	wx := c*dx + s*dy
	wy := -s*dx + c*dy
	u := wx - v.Wind.Shear*wy
	squash := v.Wind.Squash
	if squash <= 1e-9 {
		squash = 1
	}
	return Vec2{X: u, Y: wy / squash}
}

// forward maps leaf space back to screen space and is useful for overlays.
func (v ShadowView) forward(u, vv float64) Vec2 {
	wx := u + v.Wind.Shear*vv
	squash := v.Wind.Squash
	if squash <= 1e-9 {
		squash = 1
	}
	wy := vv * squash
	c, s := math.Cos(v.Wind.Angle), math.Sin(v.Wind.Angle)
	return Vec2{
		X: v.Center.X + v.Scale*(c*wx-s*wy),
		Y: v.Center.Y + v.Scale*(s*wx+c*wy),
	}
}

var pattern4 = []Vec2{
	{0.375, 0.125},
	{0.875, 0.375},
	{0.625, 0.875},
	{0.125, 0.625},
}

var pattern8 = []Vec2{
	{0.375, 0.125},
	{0.875, 0.375},
	{0.625, 0.875},
	{0.125, 0.625},
	{0.125, 0.375},
	{0.625, 0.125},
	{0.875, 0.875},
	{0.375, 0.875},
}

func gridPattern(n int) []Vec2 {
	out := make([]Vec2, 0, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			out = append(out, Vec2{
				X: (float64(x) + 0.5) / float64(n),
				Y: (float64(y) + 0.5) / float64(n),
			})
		}
	}
	return out
}

func (v ShadowView) alphaAt(px, py float64, pattern []Vec2) float64 {
	sum := 0.0
	for _, p := range pattern {
		q := v.inverse(px+p.X, py+p.Y)
		sum += sampleLeaf(q.X, q.Y).Alpha
	}
	return sum / float64(len(pattern))
}

func resolveCoverage(alphaSamples []float64) float64 {
	if len(alphaSamples) == 0 {
		return 0
	}
	sum := 0.0
	for _, a := range alphaSamples {
		sum += clamp(a, 0, 1)
	}
	return sum / float64(len(alphaSamples))
}

func (v ShadowView) clipAt(px, py float64) float64 {
	q := v.inverse(px+0.5, py+0.5)
	if sampleLeaf(q.X, q.Y).Alpha >= clipAlpha {
		return 1
	}
	return 0
}

func renderCoverage(view ShadowView, w, h int, mode string) []float64 {
	cov := make([]float64, w*h)
	var pattern []Vec2
	switch mode {
	case "a2c4":
		pattern = pattern4
	case "a2c8":
		pattern = pattern8
	case "truth":
		pattern = gridPattern(12)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var value float64
			switch mode {
			case "clip":
				value = view.clipAt(float64(x), float64(y))
			case "a2c4":
				value = view.alphaAt(float64(x), float64(y), pattern)
			case "a2c8":
				value = view.alphaAt(float64(x), float64(y), pattern)
			case "truth":
				value = view.alphaAt(float64(x), float64(y), pattern)
			default:
				value = view.alphaAt(float64(x), float64(y), pattern8)
			}
			cov[y*w+x] = value
		}
	}
	return cov
}

var (
	groundColor = color.RGBA{226, 214, 188, 255}
	shadowTint  = color.RGBA{25, 30, 18, 255}
)

func shadowPixel(coverage float64) color.RGBA {
	// Coverage is optical thickness here. A short ambient/subsurface term
	// keeps dense veins from turning into a flat black cut-out.
	t := clamp(coverage, 0, 1)
	occlusion := 0.70 * t
	ambient := 0.035 * t * t
	return color.RGBA{
		R: uint8(clamp(float64(groundColor.R)*(1-occlusion)+float64(shadowTint.R)*ambient+9*ambient, 0, 255)),
		G: uint8(clamp(float64(groundColor.G)*(1-occlusion)+float64(shadowTint.G)*ambient+13*ambient, 0, 255)),
		B: uint8(clamp(float64(groundColor.B)*(1-occlusion)+float64(shadowTint.B)*ambient+5*ambient, 0, 255)),
		A: 255,
	}
}

func renderCoverageImage(view ShadowView, w, h int, mode string) *image.RGBA {
	return coverageImage(renderCoverage(view, w, h, mode), w, h)
}

func coverageImage(cov []float64, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, c := range cov {
		x, y := i%w, i/w
		img.SetRGBA(x, y, shadowPixel(c))
	}
	return img
}
