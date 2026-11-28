package output

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"motionblur/internal/mathx"
)

func WriteRGB(path string, width, height int, pixels []mathx.Vec3) error {
	if width <= 0 || height <= 0 || len(pixels) != width*height {
		return fmt.Errorf("invalid RGB image %dx%d with %d pixels", width, height, len(pixels))
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i, pixel := range pixels {
		x, y := i%width, i/width
		img.SetRGBA(x, y, color.RGBA{
			R: toByte(pixel.X),
			G: toByte(pixel.Y),
			B: toByte(pixel.Z),
			A: 255,
		})
	}
	return encodePNG(path, img)
}

func WriteMask(path string, width, height int, mask []bool, foreground color.RGBA) error {
	if width <= 0 || height <= 0 || len(mask) != width*height {
		return fmt.Errorf("invalid mask %dx%d with %d pixels", width, height, len(mask))
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	background := color.RGBA{R: 8, G: 12, B: 18, A: 255}
	for i, on := range mask {
		c := background
		if on {
			c = foreground
		}
		img.SetRGBA(i%width, i/width, c)
	}
	return encodePNG(path, img)
}

func toByte(v float64) uint8 {
	v = mathx.Clamp(v, 0, 1)
	v = math.Pow(v, 1/2.2)
	return uint8(math.Round(v * 255))
}

func encodePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
