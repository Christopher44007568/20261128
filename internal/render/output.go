package render

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// Grid lays images out row-major with a thin dark gutter.
func Grid(cols, gap int, bg Color, images ...image.Image) *image.RGBA {
	if cols < 1 || len(images) == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	cellW, cellH := images[0].Bounds().Dx(), images[0].Bounds().Dy()
	rows := (len(images) + cols - 1) / cols
	w := cols*cellW + (cols+1)*gap
	h := rows*cellH + (rows+1)*gap
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	r, g, b, a := bg.RGBA8()
	draw.Draw(out, out.Bounds(), &image.Uniform{C: color.RGBA{R: r, G: g, B: b, A: a}}, image.Point{}, draw.Src)
	for i, img := range images {
		x := gap + (i%cols)*(cellW+gap)
		y := gap + (i/cols)*(cellH+gap)
		draw.Draw(out, image.Rect(x, y, x+cellW, y+cellH), img, img.Bounds().Min, draw.Src)
	}
	return out
}
