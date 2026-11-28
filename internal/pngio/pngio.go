package pngio

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"taa/internal/mathutil"
)

func WriteLinear(path string, width, height int, pixels []mathutil.Vec3) error {
	if len(pixels) != width*height {
		return fmt.Errorf("pixel count %d does not match %dx%d", len(pixels), width, height)
	}
	return write(path, width, height, func(x, y int) color.NRGBA {
		return color.NRGBA(tonemap(pixels[y*width+x]))
	})
}

func WriteGray(path string, width, height int, values []uint8) error {
	if len(values) != width*height {
		return fmt.Errorf("pixel count %d does not match %dx%d", len(values), width, height)
	}
	return write(path, width, height, func(x, y int) color.NRGBA {
		v := values[y*width+x]
		return color.NRGBA{R: v, G: v, B: v, A: 255}
	})
}

func WriteMaskColors(path string, width, height int, colors []mathutil.Vec3) error {
	return WriteLinear(path, width, height, colors)
}

func write(path string, width, height int, pixel func(x, y int) color.NRGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetNRGBA(x, y, pixel(x, y))
		}
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}

func tonemap(c mathutil.Vec3) color.NRGBA {
	// ACES fit in linear space, followed by the sRGB transfer function.
	x := math.Max(0, c.X) * 1.08
	y := math.Max(0, c.Y) * 1.08
	z := math.Max(0, c.Z) * 1.08
	x = (x * (2.51*x + 0.03)) / (x*(2.43*x+0.59) + 0.14)
	y = (y * (2.51*y + 0.03)) / (y*(2.43*y+0.59) + 0.14)
	z = (z * (2.51*z + 0.03)) / (z*(2.43*z+0.59) + 0.14)
	return color.NRGBA{
		R: encodeSRGB(x),
		G: encodeSRGB(y),
		B: encodeSRGB(z),
		A: 255,
	}
}

func encodeSRGB(v float64) uint8 {
	v = mathutil.Clamp(v, 0, 1)
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(v * 255))
}
