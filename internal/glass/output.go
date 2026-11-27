package glass

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const errorGain = 5.0

type OutputFiles struct {
	Accumulated string
	LayerCount  string
	SingleLayer string
	Error       string
	Comparison  string
}

func WriteOutputs(dir string, frame *Render) (OutputFiles, error) {
	if frame == nil {
		return OutputFiles{}, fmt.Errorf("frame is nil")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return OutputFiles{}, fmt.Errorf("create output directory: %w", err)
	}
	files := OutputFiles{
		Accumulated: filepath.Join(dir, "shadow_accumulated.png"),
		LayerCount:  filepath.Join(dir, "layer_count.png"),
		SingleLayer: filepath.Join(dir, "shadow_single_layer.png"),
		Error:       filepath.Join(dir, "error_amplified.png"),
		Comparison:  filepath.Join(dir, "comparison.png"),
	}
	writers := []struct {
		path  string
		write func(string) error
	}{
		{files.Accumulated, func(path string) error { return writeAccumulated(path, frame) }},
		{files.LayerCount, func(path string) error { return writeLayerCount(path, frame) }},
		{files.SingleLayer, func(path string) error { return writeSingleLayer(path, frame) }},
		{files.Error, func(path string) error { return writeError(path, frame) }},
		{files.Comparison, func(path string) error { return writeComparison(path, frame) }},
	}
	for _, writer := range writers {
		if err := writer.write(writer.path); err != nil {
			return OutputFiles{}, err
		}
	}
	return files, nil
}

func writeAccumulated(path string, frame *Render) error {
	return writePNG(path, frame.Width, frame.Height, func(x, y int) color.RGBA {
		return toSRGBA(frame.Pixels[y*frame.Width+x].Color)
	})
}

func writeSingleLayer(path string, frame *Render) error {
	return writePNG(path, frame.Width, frame.Height, func(x, y int) color.RGBA {
		return toSRGBA(frame.Pixels[y*frame.Width+x].SingleLayer)
	})
}

func writeError(path string, frame *Render) error {
	return writePNG(path, frame.Width, frame.Height, func(x, y int) color.RGBA {
		pixel := frame.Pixels[y*frame.Width+x]
		diff := pixel.Color.Sub(pixel.SingleLayer).Abs().Scale(errorGain)
		return toSRGBA(diff)
	})
}

var layerPalette = [][3]uint8{
	{10, 13, 19},
	{47, 112, 235},
	{45, 190, 142},
	{239, 171, 53},
	{235, 73, 92},
	{230, 230, 235},
}

func writeLayerCount(path string, frame *Render) error {
	return writePNG(path, frame.Width, frame.Height, func(x, y int) color.RGBA {
		count := frame.Pixels[y*frame.Width+x].Count
		rgb := layerPalette[len(layerPalette)-1]
		if count >= 0 && count < len(layerPalette) {
			rgb = layerPalette[count]
		}
		return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
	})
}

func writeComparison(path string, frame *Render) error {
	const gap = 10
	const border = 10
	width := frame.Width*3 + gap*2 + border*2
	height := frame.Height + border*2
	comparison := image.NewRGBA(image.Rect(0, 0, width, height))
	background := color.RGBA{R: 18, G: 21, B: 28, A: 255}
	fillRect(comparison, image.Rect(0, 0, width, height), background)

	panels := []func(x, y int) color.RGBA{
		func(x, y int) color.RGBA {
			return toSRGBA(frame.Pixels[y*frame.Width+x].Color)
		},
		func(x, y int) color.RGBA {
			return toSRGBA(frame.Pixels[y*frame.Width+x].SingleLayer)
		},
		func(x, y int) color.RGBA {
			pixel := frame.Pixels[y*frame.Width+x]
			return toSRGBA(pixel.Color.Sub(pixel.SingleLayer).Abs().Scale(errorGain))
		},
	}
	for panelIndex, panel := range panels {
		offsetX := border + panelIndex*(frame.Width+gap)
		for y := 0; y < frame.Height; y++ {
			for x := 0; x < frame.Width; x++ {
				comparison.SetRGBA(offsetX+x, border+y, panel(x, y))
			}
		}
	}
	return writeImage(path, comparison)
}

func fillRect(img *image.RGBA, rect image.Rectangle, c color.RGBA) {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func writePNG(path string, width, height int, pixelAt func(x, y int) color.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, pixelAt(x, y))
		}
	}
	return writeImage(path, img)
}

func writeImage(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	encodeErr := encoder.Encode(file, img)
	closeErr := file.Close()
	if encodeErr != nil {
		return fmt.Errorf("encode %s: %w", path, encodeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close %s: %w", path, closeErr)
	}
	return nil
}

func toSRGBA(linear RGB) color.RGBA {
	return color.RGBA{
		R: encodeSRGB(linear.R),
		G: encodeSRGB(linear.G),
		B: encodeSRGB(linear.B),
		A: 255,
	}
}

func encodeSRGB(linear float64) uint8 {
	value := clamp01(linear)
	encoded := 12.92 * value
	if value > 0.0031308 {
		encoded = 1.055*math.Pow(value, 1/2.4) - 0.055
	}
	return uint8(math.Round(encoded * 255))
}
