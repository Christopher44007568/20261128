package main

import (
	"image"
	"image/color"
	"math"
)

type RGBA struct{ R, G, B, A uint8 }

func (c RGBA) color() color.Color { return color.RGBA{c.R, c.G, c.B, c.A} }

var (
	colBG      = RGBA{0x14, 0x18, 0x1f, 0xff}
	colPanel   = RGBA{0x1e, 0x24, 0x2e, 0xff}
	colGround  = RGBA{0xd7, 0xee, 0xe2, 0xff}
	colGroundM = RGBA{0xcf, 0xe6, 0xc8, 0xff}
	colGrid    = RGBA{0x9a, 0x8c, 0xe8, 0xff}
	colShadow  = RGBA{0x22, 0x2c, 0x3e, 0xff}
	colTree    = RGBA{0x2f, 0x7d, 0x3f, 0xff}
	colReady   = RGBA{0xf2, 0xa8, 0x3b, 0xff}
	colLoading = RGBA{0xe8, 0x6b, 0x6b, 0xff}
	colMargin  = RGBA{0x7a, 0xc6, 0x8a, 0xff}
	colText    = RGBA{0xe6, 0xea, 0xef, 0xff}
	colMuted   = RGBA{0x8b, 0x95, 0xa3, 0xff}
	colNaive   = RGBA{0xe8, 0x6b, 0x6b, 0xff}
	colCached  = RGBA{0x7a, 0xd6, 0x8f, 0xff}
	colErrN    = RGBA{0xf2, 0xc1, 0x4b, 0xff}
	colErrC    = RGBA{0x6b, 0xb6, 0xe8, 0xff}
)

func fillRect(img *image.RGBA, x, y, w, h int, c RGBA) {
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			px, py := x+i, y+j
			if px >= 0 && py >= 0 && px < img.Bounds().Dx() && py < img.Bounds().Dy() {
				img.Set(px, py, c.color())
			}
		}
	}
}

func rectBorder(img *image.RGBA, x, y, w, h int, c RGBA) {
	for i := x; i < x+w; i++ {
		img.Set(i, y, c.color())
		img.Set(i, y+h-1, c.color())
	}
	for j := y; j < y+h; j++ {
		img.Set(x, j, c.color())
		img.Set(x+w-1, j, c.color())
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c RGBA) {
	dx := math.Abs(float64(x1 - x0))
	dy := -math.Abs(float64(y1 - y0))
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		img.Set(x0, y0, c.color())
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// levelColor maps clipmap levels to the palette used in residency diagrams.
func levelColor(level int) RGBA {
	palette := []RGBA{
		{0xe8, 0x6b, 0x6b, 0xff}, // L0 red/pink
		{0xf2, 0xa8, 0x3b, 0xff}, // L1 orange
		{0xd6, 0xc8, 0x6a, 0xff}, // L2 yellow
		{0x9a, 0x8c, 0xe8, 0xff}, // L3 purple
		{0x7a, 0xc6, 0xb0, 0xff}, // L4 teal
		{0x6b, 0xb6, 0xe8, 0xff}, // L5 blue
	}
	return palette[level%len(palette)]
}

// shadeColor blends the ground color toward the shadow color by t in 0..1.
func shadeColor(t float64) RGBA {
	t = clamp(t, 0, 1)
	return RGBA{
		R: uint8(float64(colGround.R)*(1-t) + float64(colShadow.R)*t),
		G: uint8(float64(colGround.G)*(1-t) + float64(colShadow.G)*t),
		B: uint8(float64(colGround.B)*(1-t) + float64(colShadow.B)*t),
		A: 0xff,
	}
}

func fillCircle(img *image.RGBA, cx, cy, r int, c RGBA) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				img.Set(cx+x, cy+y, c.color())
			}
		}
	}
}
