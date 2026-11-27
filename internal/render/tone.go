package render

import (
	"image"
	"math"

	"lensflare/internal/vec"
)

// acesFilm is the Narkowicz ACES filmic approximation, applied per channel in
// linear light. It compresses the bright lamp and flare HDR while keeping
// ordinary wall albedos in a mid-tone range instead of clipping to white.
func acesFilm(x float64) float64 {
	const a = 2.51
	const b = 0.03
	const c = 2.43
	const d = 0.59
	const e = 0.14
	return vec.Clamp01((x * (a*x + b)) / (x*(c*x+d) + e))
}

func linearToSRGB(x float64) float64 {
	if x <= 0.0031308 {
		return 12.92 * x
	}
	return 1.055*math.Pow(x, 1/2.4) - 0.055
}

// EncodeImage tone maps the HDR frame into an 8-bit sRGB image.
func EncodeImage(f *Frame) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	for i, c := range f.Color {
		r := linearToSRGB(acesFilm(c.X))
		g := linearToSRGB(acesFilm(c.Y))
		b := linearToSRGB(acesFilm(c.Z))
		o := img.PixOffset(i%f.W, i/f.W)
		img.Pix[o+0] = uint8(vec.Clamp01(r) * 255)
		img.Pix[o+1] = uint8(vec.Clamp01(g) * 255)
		img.Pix[o+2] = uint8(vec.Clamp01(b) * 255)
		img.Pix[o+3] = 255
	}
	return img
}
