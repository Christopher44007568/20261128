package main

import (
	"image"
	"image/png"
	"math"
	"os"
)

// FrameBuffer stores color plus per-pixel cascade id and view distance.
type FrameBuffer struct {
	W, H    int
	Pix     []Vec3
	Cascade []byte
	Depth   []float64
	Vis     []float64 // shadow visibility 0..1, separate from shading color
}

func NewFrameBuffer(w, h int) *FrameBuffer {
	n := w * h
	return &FrameBuffer{W: w, H: h, Pix: make([]Vec3, n), Cascade: make([]byte, n),
		Depth: make([]float64, n), Vis: make([]float64, n)}
}

func (f *FrameBuffer) set(x, y int, c Vec3) {
	f.Pix[y*f.W+x] = c
}

func toByte(v float64) uint8 {
	v = clamp01(v)
	return uint8(v*255 + 0.5)
}

// RGBA converts the linear buffer to an 8-bit image with simple gamma.
func (f *FrameBuffer) RGBA() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	for i, c := range f.Pix {
		g := func(v float64) uint8 { return toByte(pow18(v)) }
		img.Pix[i*4+0] = g(c.X)
		img.Pix[i*4+1] = g(c.Y)
		img.Pix[i*4+2] = g(c.Z)
		img.Pix[i*4+3] = 255
	}
	return img
}

func pow18(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return math.Pow(v, 1.0/2.2)
}

func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
