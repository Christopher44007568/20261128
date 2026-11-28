package ssr

import (
	"image"
	"image/color"
	"math"
)

// ACES-ish filmic tone map followed by gamma 2.2.
func toneMap(v Vec3) Vec3 {
	f := func(x float64) float64 {
		x = math.Max(0, x)
		a := 2.51
		b := 0.03
		c := 2.43
		d := 0.59
		e := 0.14
		return Clamp01((x * (a*x + b)) / (x*(c*x+d) + e))
	}
	return Vec3{f(v.X), f(v.Y), f(v.Z)}
}

func vecToColor(v Vec3) color.RGBA {
	m := toneMap(v)
	return color.RGBA{
		R: uint8(math.Round(Clamp01(m.X) * 255)),
		G: uint8(math.Round(Clamp01(m.Y) * 255)),
		B: uint8(math.Round(Clamp01(m.Z) * 255)),
		A: 255,
	}
}

// ImageFromBuffer converts a linear color buffer into an 8-bit RGBA image.
func ImageFromBuffer(buf []Vec3, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, v := range buf {
		img.SetRGBA(i%w, i/w, vecToColor(v))
	}
	return img
}

func setPx(img *image.RGBA, x, y int, c color.RGBA) {
	if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
		return
	}
	img.SetRGBA(x, y, c)
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			setPx(img, x, y, c)
		}
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		setPx(img, x0, y0, c)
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

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// FillBand paints a horizontal label band used by comparison strips.
func FillBand(img *image.RGBA, x, y, w, h int) {
	fillRect(img, x, y, x+w, y+h, color.RGBA{245, 247, 250, 255})
}
