package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

func writePNG(path string, im *Image, exposure float64) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	rgba := image.NewRGBA(image.Rect(0, 0, im.Width, im.Height))
	for y := 0; y < im.Height; y++ {
		for x := 0; x < im.Width; x++ {
			c := im.Encoded(x, y, exposure)
			rgba.SetRGBA(x, y, color.RGBA{
				R: uint8(clamp(c.R, 0, 1)*255 + 0.5),
				G: uint8(clamp(c.G, 0, 1)*255 + 0.5),
				B: uint8(clamp(c.B, 0, 1)*255 + 0.5),
				A: 255,
			})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, rgba)
}
