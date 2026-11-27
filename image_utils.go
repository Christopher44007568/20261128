package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func writePNG(path string, img image.Image) error {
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

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	for y := y0; y < y1; y += 1 {
		for x := x0; x < x1; x += 1 {
			img.Set(x, y, c)
		}
	}
}

func drawFallbackFrame(img *image.RGBA) {
	amber := color.RGBA{255, 176, 28, 255}
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	fillRect(img, 0, 0, width, 18, amber)
	fillRect(img, 0, height-18, width, height, amber)
	fillRect(img, 0, 0, 18, height, amber)
	fillRect(img, width-18, 0, width, height, amber)
}

func drawWarning(img *image.RGBA, message string) {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	amber := color.RGBA{255, 176, 28, 255}
	dark := color.RGBA{38, 25, 8, 255}
	barY := height - 74
	fillRect(img, 28, barY, width-28, barY+46, amber)
	drawText(img, 42, barY+18, 2, message, dark)
}

func renderFaceZoom(cube CubeMap, faceIndex, size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scale := size / cube.Size
	for y := 0; y < cube.Size; y += 1 {
		for x := 0; x < cube.Size; x += 1 {
			c := depthColor(cube.Faces[faceIndex][y*cube.Size+x], cube.maxDepth())
			fillRect(img, x*scale, y*scale, (x+1)*scale, (y+1)*scale, c)
		}
	}
	border := faceBorderColor(faceIndex)
	fillRect(img, 0, 0, size, 8, border)
	fillRect(img, 0, size-8, size, size, border)
	fillRect(img, 0, 0, 8, size, border)
	fillRect(img, size-8, 0, size, size, border)
	drawText(img, 14, 14, 3, cubeFaces[faceIndex].Name, color.RGBA{12, 14, 18, 255})
	return img
}

func renderCubeAtlas(cube CubeMap, tileSize int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, tileSize*3, tileSize*2))
	for faceIndex := range cube.Faces {
		column := faceIndex % 3
		row := faceIndex / 3
		tile := renderFaceZoom(cube, faceIndex, tileSize)
		for y := 0; y < tileSize; y += 1 {
			for x := 0; x < tileSize; x += 1 {
				img.Set(column*tileSize+x, row*tileSize+y, tile.At(x, y))
			}
		}
	}
	return img
}

func renderSeamHeatmap(cube CubeMap, tileSize int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, tileSize*3, tileSize*2))
	for faceIndex := range cube.Faces {
		column := faceIndex % 3
		row := faceIndex / 3
		originX := column * tileSize
		originY := row * tileSize
		scale := tileSize / cube.Size
		for y := 0; y < cube.Size; y += 1 {
			for x := 0; x < cube.Size; x += 1 {
				stress := cube.seamStress(faceIndex, x, y)
				fillRect(img, originX+x*scale, originY+y*scale,
					originX+(x+1)*scale, originY+(y+1)*scale, heatColor(stress))
			}
		}
		fillRect(img, originX, originY, originX+tileSize, originY+5, faceBorderColor(faceIndex))
		fillRect(img, originX, originY+tileSize-5, originX+tileSize, originY+tileSize, faceBorderColor(faceIndex))
		drawText(img, originX+10, originY+10, 2, cubeFaces[faceIndex].Name, color.RGBA{12, 14, 18, 255})
	}
	return img
}

func (cube CubeMap) maxDepth() float64 {
	maxDepth := 0.0
	for _, face := range cube.Faces {
		for _, depth := range face {
			if !math.IsInf(depth, 1) && depth > maxDepth {
				maxDepth = depth
			}
		}
	}
	return maxDepth
}

func depthColor(depth, maxDepth float64) color.RGBA {
	if math.IsInf(depth, 1) {
		return color.RGBA{10, 12, 18, 255}
	}
	value := 1 - clampFloat(depth/maxDepth, 0, 1)
	channel := uint8(math.Round(255 * math.Pow(value, 0.72)))
	return color.RGBA{channel, channel, channel, 255}
}

func heatColor(stress float64) color.RGBA {
	stress = clampFloat(stress, 0, 1)
	return color.RGBA{
		R: uint8(math.Round(255 * clampFloat(1.8*stress, 0, 1))),
		G: uint8(math.Round(255 * clampFloat(0.35+0.5*(1-stress), 0, 1))),
		B: uint8(math.Round(255 * clampFloat(1.2*(1-stress), 0, 1))),
		A: 255,
	}
}

func faceBorderColor(faceIndex int) color.RGBA {
	colors := [6]color.RGBA{
		{231, 87, 87, 255},
		{92, 147, 246, 255},
		{171, 220, 92, 255},
		{242, 190, 74, 255},
		{181, 111, 235, 255},
		{85, 211, 194, 255},
	}
	return colors[faceIndex]
}
