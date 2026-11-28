package main

import (
	"image"
	"image/color"
)

func putColor(target *image.RGBA, x, y int, value Vec3, exposure float64) {
	mapped := filmicToneMap(value, exposure)
	target.SetRGBA(x, y, color.RGBA{
		R: uint8(clamp(mapped.X, 0, 1)*255 + 0.5),
		G: uint8(clamp(mapped.Y, 0, 1)*255 + 0.5),
		B: uint8(clamp(mapped.Z, 0, 1)*255 + 0.5),
		A: 255,
	})
}

func putRGBA(target *image.RGBA, x, y int, red, green, blue uint8) {
	target.SetRGBA(x, y, color.RGBA{R: red, G: green, B: blue, A: 255})
}
