package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// tonemap applies Reinhard per channel and a gamma-2.2 encode so the
// HDR buffer can be viewed as an 8-bit PNG.
func tonemap(v float32) uint8 {
	t := v / (1 + v)
	g := float32(math.Pow(float64(clampf(t, 0, 1)), 1.0/2.2))
	return uint8(clampf(g*255+0.5, 0, 255))
}

// SavePNG tonemaps the HDR image and writes it to path.
func SavePNG(im *Image, path string) error {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			si := (y*im.W + x) * 3
			out.SetRGBA(x, y, color.RGBA{
				R: tonemap(im.Pix[si]),
				G: tonemap(im.Pix[si+1]),
				B: tonemap(im.Pix[si+2]),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

// SaveHeatPNG renders a scalar field (already normalized 0..1) as a
// black->red->yellow heat map for the energy error visualization.
func SaveHeatPNG(field *Image, path string) error {
	out := image.NewRGBA(image.Rect(0, 0, field.W, field.H))
	for y := 0; y < field.H; y++ {
		for x := 0; x < field.W; x++ {
			si := (y*field.W + x) * 3
			v := clampf(field.Pix[si], 0, 1)
			r := clampf(2*v, 0, 1)
			g := clampf(2*v-1, 0, 1)
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(r*255 + 0.5),
				G: uint8(g*255 + 0.5),
				B: 0,
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}
