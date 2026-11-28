package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

type RGB struct {
	R uint8
	G uint8
	B uint8
}

type Image struct {
	Width  int
	Height int
	Pixels []RGB
}

func NewImage(width, height int) *Image {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return &Image{
		Width:  width,
		Height: height,
		Pixels: make([]RGB, width*height),
	}
}

func (img *Image) Set(x, y int, color RGB) {
	if x < 0 || x >= img.Width || y < 0 || y >= img.Height {
		return
	}
	img.Pixels[y*img.Width+x] = color
}

func (img *Image) At(x, y int) RGB {
	if x < 0 || x >= img.Width || y < 0 || y >= img.Height {
		return RGB{}
	}
	return img.Pixels[y*img.Width+x]
}

func (img *Image) WritePPM(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	if _, err := fmt.Fprintf(writer, "P6\n%d %d\n255\n", img.Width, img.Height); err != nil {
		return err
	}
	for _, pixel := range img.Pixels {
		if err := writer.WriteByte(pixel.R); err != nil {
			return err
		}
		if err := writer.WriteByte(pixel.G); err != nil {
			return err
		}
		if err := writer.WriteByte(pixel.B); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func scaleColor(color Vec3) RGB {
	color = color.Clamp(0, 1)
	return RGB{
		R: uint8(color.X*255 + 0.5),
		G: uint8(color.Y*255 + 0.5),
		B: uint8(color.Z*255 + 0.5),
	}
}

func materialColor(material Material) Vec3 {
	return V(float64(material.R)/255, float64(material.G)/255, float64(material.B)/255)
}

func mixColor(a, b Vec3, t float64) Vec3 {
	t = mathClamp(t, 0, 1)
	return a.Add(b.Sub(a).Mul(t))
}

func heatColor(t float64) Vec3 {
	t = mathClamp(t, 0, 1)
	stops := [...]Vec3{
		V(0.05, 0.03, 0.22),
		V(0.00, 0.42, 0.80),
		V(0.00, 0.80, 0.62),
		V(0.92, 0.82, 0.16),
		V(0.92, 0.22, 0.10),
	}
	scaled := t * float64(len(stops)-1)
	index := int(scaled)
	if index >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	return mixColor(stops[index], stops[index+1], scaled-float64(index))
}

func mathClamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
