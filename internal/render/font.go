package render

import (
	"image/color"
	"strings"
)

var glyphs5x7 = map[rune][7]string{}

func (c *Canvas) Text(x, y int, text string, scale int, col color.RGBA, alpha float64) {
	if scale < 1 {
		scale = 1
	}
	cursor := x
	for _, r := range strings.ToUpper(text) {
		if r == ' ' {
			cursor += 3 * scale
			continue
		}
		glyph, ok := glyphs5x7[r]
		if !ok {
			glyph = glyphs5x7['?']
		}
		for row := 0; row < 7; row++ {
			for column := 0; column < 5; column++ {
				if glyph[row][column] != '1' {
					continue
				}
				for sy := 0; sy < scale; sy++ {
					for sx := 0; sx < scale; sx++ {
						c.Blend(cursor+column*scale+sx, y+row*scale+sy, col, alpha)
					}
				}
			}
		}
		cursor += 6 * scale
	}
}

func TextWidth(text string, scale int) int {
	width := 0
	for _, r := range strings.ToUpper(text) {
		if r == ' ' {
			width += 3 * scale
		} else {
			width += 6 * scale
		}
	}
	if width > 0 {
		width -= scale
	}
	return width
}

func (c *Canvas) TextCentered(cx, y int, text string, scale int, col color.RGBA, alpha float64) {
	c.Text(cx-TextWidth(text, scale)/2, y, text, scale, col, alpha)
}

func (c *Canvas) TextRight(xRight, y int, text string, scale int, col color.RGBA, alpha float64) {
	c.Text(xRight-TextWidth(text, scale), y, text, scale, col, alpha)
}
