package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// imageRGBA is a thin wrapper around image.RGBA working in linear radiance.
type imageRGBA struct {
	W, H  int
	Pix   []float64 // W*H*4 linear RGBA, channel values in [0,1]
	Alpha []float64
}

func newImageRGBA(w, h int) *imageRGBA {
	return &imageRGBA{W: w, H: h, Pix: make([]float64, w*h*4), Alpha: make([]float64, w*h)}
}

func (im *imageRGBA) set(x, y int, c Color) {
	i := (y*im.W + x) * 4
	im.Pix[i] = Clamp(c.X, 0, 1)
	im.Pix[i+1] = Clamp(c.Y, 0, 1)
	im.Pix[i+2] = Clamp(c.Z, 0, 1)
	im.Pix[i+3] = Clamp(c.A, 0, 1)
	im.Alpha[y*im.W+x] = c.A
}

// linearToSRGB applies the standard sRGB transfer curve for display.
func linearToSRGB(c float64) uint8 {
	var v float64
	if c <= 0.0031308 {
		v = 12.92 * c
	} else {
		v = 1.055*math.Pow(c, 1/2.4) - 0.055
	}
	return uint8(Clamp(v*255+0.5, 0, 255))
}

// SavePNG encodes the linear buffer to an 8-bit sRGB PNG.
func (im *imageRGBA) SavePNG(path string) error {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for i := 0; i < im.W*im.H; i++ {
		src := i * 4
		dst := i * 4
		out.Pix[dst] = linearToSRGB(im.Pix[src])
		out.Pix[dst+1] = linearToSRGB(im.Pix[src+1])
		out.Pix[dst+2] = linearToSRGB(im.Pix[src+2])
		out.Pix[dst+3] = 255
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

// Canvas supports 2D primitives on a linear RGBA buffer for plots and panels.
type Canvas struct {
	*imageRGBA
}

func NewCanvas(w, h int) Canvas {
	return Canvas{imageRGBA: newImageRGBA(w, h)}
}

func (c Canvas) Fill(rgb Vec3) {
	for i := 0; i < c.W*c.H; i++ {
		j := i * 4
		c.Pix[j], c.Pix[j+1], c.Pix[j+2], c.Pix[j+3] = rgb.X, rgb.Y, rgb.Z, 1
	}
}

func (c Canvas) SetPixel(x, y int, rgb Vec3) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	j := (y*c.W + x) * 4
	c.Pix[j], c.Pix[j+1], c.Pix[j+2], c.Pix[j+3] = rgb.X, rgb.Y, rgb.Z, 1
}

func (c Canvas) Line(x0, y0, x1, y1 int, rgb Vec3) {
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
		c.SetPixel(x0, y0, rgb)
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

func (c Canvas) Rect(x0, y0, x1, y1 int, rgb Vec3) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.SetPixel(x, y, rgb)
		}
	}
}

// Blend writes rgb with coverage a (in [0,1]) over the existing content.
func (c Canvas) Blend(x, y int, rgb Vec3, a float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	j := (y*c.W + x) * 4
	c.Pix[j] = c.Pix[j]*(1-a) + rgb.X*a
	c.Pix[j+1] = c.Pix[j+1]*(1-a) + rgb.Y*a
	c.Pix[j+2] = c.Pix[j+2]*(1-a) + rgb.Z*a
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// DrawText renders a string with the built-in 5x7 bitmap font; scale is pixel size.
func (c Canvas) DrawText(x, y, scale int, s string, rgb Vec3) {
	for _, r := range s {
		glyph, ok := font5x7[upByte(byte(r))]
		if !ok {
			glyph = font5x7[' ']
		}
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				if glyph[row][col] == '1' {
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							c.SetPixel(x+col*scale+dx, y+row*scale+dy, rgb)
						}
					}
				}
			}
		}
		x += 6 * scale
	}
}

func upByte(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - 32
	}
	return b
}

var _ color.Color = color.RGBA{}
