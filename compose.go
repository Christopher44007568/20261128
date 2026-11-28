package main

import (
	"image"
	"image/color"
	"image/draw"
)

// composeGrid arranges four equal-size panels into one image with a dark gutter.
func composeGrid(panels [4]image.Image, w, h, gutter int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w*2+gutter*3, h*2+gutter*3))
	draw.Draw(out, out.Bounds(), &image.Uniform{C: color.RGBA{18, 20, 26, 255}}, image.Point{}, draw.Src)
	rects := [4]image.Rectangle{
		image.Rect(gutter, gutter, gutter+w, gutter+h),
		image.Rect(w+2*gutter, gutter, 2*w+2*gutter, gutter+h),
		image.Rect(gutter, h+2*gutter, gutter+w, 2*h+2*gutter),
		image.Rect(w+2*gutter, h+2*gutter, 2*w+2*gutter, 2*h+2*gutter),
	}
	for i, p := range panels {
		draw.Draw(out, rects[i], p, image.Point{}, draw.Over)
	}
	return out
}

// drawLegend paints a simple color key strip under a panel without any font SDK.
func drawLegend(img *image.RGBA, x, y int, c color.RGBA) {
	for dy := 0; dy < 10; dy++ {
		for dx := 0; dx < 10; dx++ {
			i := img.PixOffset(x+dx, y+dy)
			img.Pix[i+0] = c.R
			img.Pix[i+1] = c.G
			img.Pix[i+2] = c.B
			img.Pix[i+3] = 255
		}
	}
}
