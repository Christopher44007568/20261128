package main

import (
	"image"
	"image/png"
	"math"
	"os"
)

// Canvas is a float RGB image used as the compositing target.
type Canvas struct {
	W, H int
	Pix  []Vec3
}

func NewCanvas(w, h int, bg Vec3) *Canvas {
	c := &Canvas{W: w, H: h, Pix: make([]Vec3, w*h)}
	for i := range c.Pix {
		c.Pix[i] = bg
	}
	return c
}

func (c *Canvas) Set(x, y int, col Vec3) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	c.Pix[y*c.W+x] = col
}

func (c *Canvas) FillRect(x, y, w, h int, col Vec3) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			c.Set(xx, yy, col)
		}
	}
}

func (c *Canvas) Blit(src *Canvas, ox, oy int) {
	for y := 0; y < src.H; y++ {
		for x := 0; x < src.W; x++ {
			c.Set(ox+x, oy+y, src.Pix[y*src.W+x])
		}
	}
}

func (c *Canvas) SavePNG(path string) error {
	img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
	for i, v := range c.Pix {
		clamp := func(f float64) uint8 {
			return uint8(math.Max(0, math.Min(255, f*255+0.5)))
		}
		img.Pix[i*4+0] = clamp(v.X)
		img.Pix[i*4+1] = clamp(v.Y)
		img.Pix[i*4+2] = clamp(v.Z)
		img.Pix[i*4+3] = 255
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, img)
}
