// Package demo renders the subpixel comparison scene.
package demo

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"subpixel/internal/fixed"
	"subpixel/internal/raster"
)

const (
	DefaultWidth   = 384
	DefaultHeight  = 240
	DefaultCameraX = 0.371337
)

// Scene contains world-space geometry. The camera translates all geometry.
type Scene struct {
	Panel raster.FloatRect
}

// DefaultScene places a warm panel over a dark background.
func DefaultScene() Scene {
	return Scene{
		Panel: raster.FloatRect{
			MinX: 112.0,
			MinY: 32.0,
			MaxX: 270.0,
			MaxY: 208.0,
		},
	}
}

// FloatImage stores linear RGB values in the range [0, 1].
type FloatImage struct {
	Width  int
	Height int
	RGB    []float64
}

// NewFloatImage allocates a black image.
func NewFloatImage(width, height int) *FloatImage {
	return &FloatImage{
		Width:  width,
		Height: height,
		RGB:    make([]float64, width*height*3),
	}
}

// At returns the RGB value at pixel (x, y).
func (img *FloatImage) At(x, y int) [3]float64 {
	i := (y*img.Width + x) * 3
	return [3]float64{img.RGB[i], img.RGB[i+1], img.RGB[i+2]}
}

func (img *FloatImage) set(x, y int, rgb [3]float64) {
	i := (y*img.Width + x) * 3
	img.RGB[i] = clamp01(rgb[0])
	img.RGB[i+1] = clamp01(rgb[1])
	img.RGB[i+2] = clamp01(rgb[2])
}

// RenderReference renders exact float-geometry, box-filtered coverage.
func RenderReference(scene Scene, cameraX, cameraY float64, width, height int) *FloatImage {
	panel := scene.Panel.Translate(cameraX, cameraY)
	img := NewFloatImage(width, height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			coverage := panel.PixelCoverage(x, y)
			img.set(x, y, shade(x, y, width, height, coverage))
		}
	}
	return img
}

// RenderFixed converts the translated panel corners to Q16.16 and computes
// pixel coverage from the resulting integer intervals.
func RenderFixed(scene Scene, cameraX, cameraY float64, width, height int) *FloatImage {
	panel := scene.Panel.Translate(cameraX, cameraY)
	quantized := raster.NewRect(
		fixed.FromFloat(panel.MinX), fixed.FromFloat(panel.MinY),
		fixed.FromFloat(panel.MaxX), fixed.FromFloat(panel.MaxY),
	)
	img := NewFloatImage(width, height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			coverage := quantized.PixelCoverage(x, y)
			img.set(x, y, shade(x, y, width, height, coverage))
		}
	}
	return img
}

func shade(x, y, width, height int, coverage float64) [3]float64 {
	bg := background(x, y, width, height)
	fg := panelColor(x, y, width, height)
	return [3]float64{
		bg[0] + (fg[0]-bg[0])*coverage,
		bg[1] + (fg[1]-bg[1])*coverage,
		bg[2] + (fg[2]-bg[2])*coverage,
	}
}

func background(x, y, width, height int) [3]float64 {
	fx := float64(x) / float64(maxInt(width-1, 1))
	fy := float64(y) / float64(maxInt(height-1, 1))
	return [3]float64{
		0.012 + 0.018*fx,
		0.024 + 0.028*fy,
		0.075 + 0.065*(1-fx),
	}
}

func panelColor(x, y, width, height int) [3]float64 {
	fx := float64(x) / float64(maxInt(width-1, 1))
	fy := float64(y) / float64(maxInt(height-1, 1))
	return [3]float64{
		0.98 - 0.10*fy,
		0.66 + 0.16*(1-fx),
		0.16 + 0.12*fy,
	}
}

// Difference returns an amplified heat map of the largest per-channel error.
// gain is applied to the raw [0, 1] error before color mapping.
func Difference(reference, result *FloatImage, gain float64) *FloatImage {
	out := NewFloatImage(reference.Width, reference.Height)
	for i := 0; i < len(reference.RGB); i += 3 {
		d := math.Abs(reference.RGB[i] - result.RGB[i])
		d = math.Max(d, math.Abs(reference.RGB[i+1]-result.RGB[i+1]))
		d = math.Max(d, math.Abs(reference.RGB[i+2]-result.RGB[i+2]))
		t := clamp01(d * gain)
		out.RGB[i] = clamp01(1.85 * t)
		out.RGB[i+1] = clamp01(1.10 * t * t)
		out.RGB[i+2] = clamp01(0.08 + 0.55*t)
	}
	return out
}

// MaxChannelDifference reports the largest raw per-channel difference.
func MaxChannelDifference(a, b *FloatImage) float64 {
	maximum := 0.0
	for i := range a.RGB {
		maximum = math.Max(maximum, math.Abs(a.RGB[i]-b.RGB[i]))
	}
	return maximum
}

// WritePNG writes a float image as an 8-bit RGB PNG.
func WritePNG(path string, img *FloatImage) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	rgba := image.NewRGBA(image.Rect(0, 0, img.Width, img.Height))
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			rgb := img.At(x, y)
			rgba.SetRGBA(x, y, color.RGBA{
				R: toByte(rgb[0]),
				G: toByte(rgb[1]),
				B: toByte(rgb[2]),
				A: 255,
			})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer file.Close()
	if err := png.Encode(file, rgba); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return nil
}

func toByte(v float64) uint8 {
	return uint8(math.Round(clamp01(v) * 255))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
