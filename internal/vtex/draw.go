package vtex

import (
	"image"
	"image/color"
	"math"
)

func blendRect(dst *image.RGBA, rect image.Rectangle, ink color.RGBA, alpha float64) {
	rect = rect.Intersect(dst.Bounds())
	if rect.Empty() {
		return
	}
	alpha = clamp01(alpha)
	srcA := float64(ink.A) / 255
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		off := dst.PixOffset(rect.Min.X, y)
		for x := 0; x < rect.Dx(); x++ {
			i := off + x*4
			a := alpha * srcA
			dst.Pix[i+0] = uint8(float64(dst.Pix[i+0])*(1-a) + float64(ink.R)*a)
			dst.Pix[i+1] = uint8(float64(dst.Pix[i+1])*(1-a) + float64(ink.G)*a)
			dst.Pix[i+2] = uint8(float64(dst.Pix[i+2])*(1-a) + float64(ink.B)*a)
			dst.Pix[i+3] = 255
		}
	}
}

func strokeRect(dst *image.RGBA, rect image.Rectangle, width int, ink color.RGBA) {
	if width < 1 {
		width = 1
	}
	blendRect(dst, image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+width), ink, 1)
	blendRect(dst, image.Rect(rect.Min.X, rect.Max.Y-width, rect.Max.X, rect.Max.Y), ink, 1)
	blendRect(dst, image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+width, rect.Max.Y), ink, 1)
	blendRect(dst, image.Rect(rect.Max.X-width, rect.Min.Y, rect.Max.X, rect.Max.Y), ink, 1)
}

func blendPixel(dst *image.RGBA, x, y int, ink color.RGBA, alpha float64) {
	if !(image.Point{X: x, Y: y}).In(dst.Bounds()) {
		return
	}
	blendRect(dst, image.Rect(x, y, x+1, y+1), ink, alpha)
}

func scaleColor(c color.RGBA, gain float64) color.RGBA {
	return color.RGBA{
		R: uint8(clamp01(float64(c.R)/255*gain) * 255),
		G: uint8(clamp01(float64(c.G)/255*gain) * 255),
		B: uint8(clamp01(float64(c.B)/255*gain) * 255),
		A: 255,
	}
}

func drawLine(dst *image.RGBA, x0, y0, x1, y1 int, ink color.RGBA) {
	dx := absInt(x1 - x0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -absInt(y1 - y0)
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		blendPixel(dst, x0, y0, ink, 1)
		if x0 == x1 && y0 == y1 {
			break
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

func drawDashedLine(dst *image.RGBA, x0, y0, x1, y1, dash, gap int, ink color.RGBA) {
	length := int(math.Hypot(float64(x1-x0), float64(y1-y0)))
	if length == 0 {
		return
	}
	for pos := 0; pos <= length; pos += dash + gap {
		a := float64(pos) / float64(length)
		b := float64(minInt(pos+dash, length)) / float64(length)
		ax := int(float64(x0) + float64(x1-x0)*a)
		ay := int(float64(y0) + float64(y1-y0)*a)
		bx := int(float64(x0) + float64(x1-x0)*b)
		by := int(float64(y0) + float64(y1-y0)*b)
		drawLine(dst, ax, ay, bx, by, ink)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
