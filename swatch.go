package tonecurve

import (
	"image"
	"image/color"
)

// swatchColors is a fixed palette spanning primary/secondary hues plus
// neutrals, used to eyeball hue preservation.
var swatchColors = []color.RGBA{
	{R: 220, G: 40, B: 40, A: 255},
	{R: 220, G: 150, B: 40, A: 255},
	{R: 200, G: 210, B: 40, A: 255},
	{R: 40, G: 180, B: 60, A: 255},
	{R: 40, G: 180, B: 200, A: 255},
	{R: 40, G: 70, B: 210, A: 255},
	{R: 150, G: 40, B: 200, A: 255},
	{R: 30, G: 30, B: 30, A: 255},
	{R: 128, G: 128, B: 128, A: 255},
	{R: 235, G: 235, B: 235, A: 255},
}

// RenderColorSwatch draws the palette as one solid bar per color.
func RenderColorSwatch(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	n := len(swatchColors)
	for i, c := range swatchColors {
		x0 := i * width / n
		x1 := (i + 1) * width / n
		for x := x0; x < x1; x++ {
			for y := 0; y < height; y++ {
				img.SetRGBA(x, y, c)
			}
		}
	}
	return img
}

// ApplyToImage runs the hue-preserving curve over every pixel.
func ApplyToImage(curve *Curve, src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := src.RGBAAt(x, y)
			r, g, bl := AdjustRGB(curve,
				float64(p.R)/255, float64(p.G)/255, float64(p.B)/255)
			out.SetRGBA(x, y, color.RGBA{R: to8(r), G: to8(g), B: to8(bl), A: p.A})
		}
	}
	return out
}

// PlotCurve renders the mapping y = curve(x) inside a square canvas, with the
// identity diagonal drawn faintly for reference. No graphics SDK is used:
// lines are rasterized directly into the RGBA buffer.
func PlotCurve(curve *Curve, size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	fill(img, color.RGBA{R: 245, G: 245, B: 245, A: 255})

	// Frame and identity diagonal.
	frame := color.RGBA{R: 200, G: 200, B: 200, A: 255}
	drawLine(img, 0, 0, size-1, 0, frame)
	drawLine(img, 0, size-1, size-1, size-1, frame)
	drawLine(img, 0, 0, 0, size-1, frame)
	drawLine(img, size-1, 0, size-1, size-1, frame)
	drawLine(img, pad, size-1-pad, size-1-pad, pad,
		color.RGBA{R: 170, G: 170, B: 170, A: 255})

	// The tone curve itself, sampled densely so spline curvature is smooth.
	lineColor := color.RGBA{R: 20, G: 90, B: 200, A: 255}
	prevX, prevY := -1, -1
	for i := 0; i <= size*2; i++ {
		x := float64(i) / float64(size*2)
		y := curve.Apply(x)
		px := pad + int(x*(float64(size)-2*pad))
		py := size - 1 - pad - int(y*(float64(size)-2*pad))
		if prevX >= 0 {
			drawLine(img, prevX, prevY, px, py, lineColor)
		}
		prevX, prevY = px, py
	}
	return img
}

const pad = 12

func fill(img *image.RGBA, c color.RGBA) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

// drawLine rasterizes a segment with an integer Bresenham algorithm.
func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		if inBounds(img, x0, y0) {
			img.SetRGBA(x0, y0, c)
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func inBounds(img *image.RGBA, x, y int) bool {
	b := img.Bounds()
	return x >= b.Min.X && x < b.Max.X && y >= b.Min.Y && y < b.Max.Y
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
