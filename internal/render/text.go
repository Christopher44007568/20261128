package render

import "image"

type glyph [7]uint8

var glyphs = map[rune]glyph{
	' ': {},
	'A': {0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'B': {0b11110, 0b10001, 0b10001, 0b11110, 0b10001, 0b10001, 0b11110},
	'C': {0b01110, 0b10001, 0b10000, 0b10000, 0b10000, 0b10001, 0b01110},
	'D': {0b11110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b11110},
	'E': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b11111},
	'F': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b10000},
	'G': {0b01110, 0b10001, 0b10000, 0b10111, 0b10001, 0b10001, 0b01110},
	'H': {0b10001, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'I': {0b11111, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b11111},
	'K': {0b10001, 0b10010, 0b10100, 0b11000, 0b10100, 0b10010, 0b10001},
	'L': {0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b11111},
	'M': {0b10001, 0b11011, 0b10101, 0b10101, 0b10001, 0b10001, 0b10001},
	'N': {0b10001, 0b11001, 0b10101, 0b10011, 0b10001, 0b10001, 0b10001},
	'O': {0b01110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
	'P': {0b11110, 0b10001, 0b10001, 0b11110, 0b10000, 0b10000, 0b10000},
	'R': {0b11110, 0b10001, 0b10001, 0b11110, 0b10100, 0b10010, 0b10001},
	'S': {0b01111, 0b10000, 0b10000, 0b01110, 0b00001, 0b00001, 0b11110},
	'T': {0b11111, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100},
	'U': {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
	'V': {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01010, 0b00100},
	'W': {0b10001, 0b10001, 0b10001, 0b10101, 0b10101, 0b11011, 0b10001},
	'Y': {0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100, 0b00100},
	'0': {0b01110, 0b10011, 0b10101, 0b10101, 0b10101, 0b11001, 0b01110},
	'1': {0b00100, 0b01100, 0b00100, 0b00100, 0b00100, 0b00100, 0b01110},
	'2': {0b01110, 0b10001, 0b00001, 0b00010, 0b00100, 0b01000, 0b11111},
	'3': {0b11110, 0b00001, 0b00001, 0b01110, 0b00001, 0b00001, 0b11110},
	'4': {0b00110, 0b01010, 0b10010, 0b11111, 0b00010, 0b00010, 0b00010},
	'5': {0b11111, 0b10000, 0b11110, 0b00001, 0b00001, 0b10001, 0b01110},
	'6': {0b01110, 0b10000, 0b10000, 0b11110, 0b10001, 0b10001, 0b01110},
	'7': {0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b01000, 0b01000},
	'.': {0b00000, 0b00000, 0b00000, 0b00000, 0b00000, 0b00110, 0b00110},
	'+': {0b00000, 0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0b00000},
}

func textWidth(text string, scale int) int {
	if text == "" {
		return 0
	}
	return (len(text)*6 - 1) * scale
}

// DrawLabel draws a compact dark plate followed by a white 5x7 bitmap label.
func DrawLabel(img *image.RGBA, text string, x, y, scale int) {
	if scale < 1 {
		scale = 1
	}
	pad := 4 * scale
	w := textWidth(text, scale) + pad*2
	h := 7*scale + pad*2
	fillRect(img, x, y, w, h, 7, 12, 16, 0.82)
	fillRect(img, x, y, 3*scale, h, 225, 154, 72, 0.95)
	cx := x + pad + 2*scale
	cy := y + pad
	for _, ch := range text {
		g, ok := glyphs[ch]
		if !ok {
			g = glyphs[' ']
		}
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				if g[row]&(1<<(4-col)) != 0 {
					fillRect(img, cx+col*scale, cy+row*scale, scale, scale, 241, 237, 224, 0.98)
				}
			}
		}
		cx += 6 * scale
	}
}

func fillRect(img *image.RGBA, x, y, w, h int, r, g, b uint8, alpha float64) {
	alpha = clamp(alpha, 0, 1)
	bounds := img.Bounds()
	for py := maxInt(y, bounds.Min.Y); py < minInt(y+h, bounds.Max.Y); py++ {
		for px := maxInt(x, bounds.Min.X); px < minInt(x+w, bounds.Max.X); px++ {
			i := img.PixOffset(px, py)
			img.Pix[i+0] = uint8(float64(r)*alpha + float64(img.Pix[i+0])*(1-alpha))
			img.Pix[i+1] = uint8(float64(g)*alpha + float64(img.Pix[i+1])*(1-alpha))
			img.Pix[i+2] = uint8(float64(b)*alpha + float64(img.Pix[i+2])*(1-alpha))
			img.Pix[i+3] = 255
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
