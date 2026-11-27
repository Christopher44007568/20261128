package overlay

import (
	"image"
	"image/color"
	"image/draw"
)

// DrawText renders a string with the built-in 5x7 font. scale enlarges each
// glyph cell; unknown characters render as a box.
func DrawText(canvas draw.Image, x, y, scale int, text string, c color.Color) {
	if scale < 1 {
		scale = 1
	}
	cursor := x
	for _, r := range text {
		glyph, ok := glyph5x7[r]
		if !ok {
			drawBox(canvas, cursor, y, scale, c)
		} else {
			for row := 0; row < 7; row++ {
				for col := 0; col < 5; col++ {
					if glyph[row]&(1<<(4-col)) != 0 {
						fillRect(canvas, cursor+col*scale, y+row*scale, scale, scale, c)
					}
				}
			}
		}
		cursor += 6 * scale
	}
}

// TextWidth returns the pixel width used by DrawText.
func TextWidth(text string, scale int) int {
	if scale < 1 {
		scale = 1
	}
	return len(text) * 6 * scale
}

func drawBox(canvas draw.Image, x, y, scale int, c color.Color) {
	for col := 0; col < 5; col++ {
		for row := 0; row < 7; row++ {
			if col == 0 || col == 4 || row == 0 || row == 6 {
				fillRect(canvas, x+col*scale, y+row*scale, scale, scale, c)
			}
		}
	}
}

func fillRect(canvas draw.Image, x, y, w, h int, c color.Color) {
	bounds := canvas.Bounds()
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			px, py := x+dx, y+dy
			if px >= bounds.Min.X && px < bounds.Max.X && py >= bounds.Min.Y && py < bounds.Max.Y {
				canvas.Set(px, py, c)
			}
		}
	}
}

// Rect strokes a one-pixel rectangle.
func Rect(canvas draw.Image, r image.Rectangle, c color.Color) {
	for x := r.Min.X; x < r.Max.X; x++ {
		canvas.Set(x, r.Min.Y, c)
		canvas.Set(x, r.Max.Y-1, c)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		canvas.Set(r.Min.X, y, c)
		canvas.Set(r.Max.X-1, y, c)
	}
}

// Arrow draws an upward triangle with a baseline when up is true, otherwise a
// downward triangle. It is the visual counterpart of the PFM marker.
func Arrow(canvas draw.Image, centerX, topY, halfBase, height int, up bool, c color.Color) {
	bounds := canvas.Bounds()
	for row := 0; row < height; row++ {
		t := float64(row) / float64(height-1)
		span := int(float64(halfBase) * t)
		if !up {
			span = halfBase - span
		}
		y := topY + row
		for dx := -span; dx <= span; dx++ {
			x := centerX + dx
			if image.Pt(x, y).In(bounds) {
				canvas.Set(x, y, c)
			}
		}
	}
}

// Tint blends c over every pixel within rect at the given opacity.
func Tint(canvas draw.Image, r image.Rectangle, c color.Color, alpha float64) {
	tr, tg, tb, _ := c.RGBA()
	bounds := canvas.Bounds().Intersect(r)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dr, dg, db, _ := canvas.At(x, y).RGBA()
			mix := func(dst, src uint32) uint8 {
				v := float64(dst>>8)*(1-alpha) + float64(src>>8)*alpha
				return uint8(v + 0.5)
			}
			canvas.Set(x, y, color.RGBA{R: mix(dr, tr), G: mix(dg, tg), B: mix(db, tb), A: 255})
		}
	}
}
