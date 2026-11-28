package render

import (
	"image"
	"image/color"
	"math"
)

type Canvas struct {
	W, H int
	Pix  *image.RGBA
}

func NewCanvas(w, h int, bg color.RGBA) *Canvas {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, bg)
		}
	}
	return &Canvas{W: w, H: h, Pix: img}
}

func (c *Canvas) Set(x, y int, col color.RGBA) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	c.Pix.SetRGBA(x, y, col)
}

func (c *Canvas) At(x, y int) color.RGBA {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return color.RGBA{}
	}
	return c.Pix.RGBAAt(x, y)
}

func (c *Canvas) Blend(x, y int, col color.RGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	dst := c.At(x, y)
	c.Set(x, y, color.RGBA{
		R: uint8(float64(dst.R)*(1-alpha) + float64(col.R)*alpha),
		G: uint8(float64(dst.G)*(1-alpha) + float64(col.G)*alpha),
		B: uint8(float64(dst.B)*(1-alpha) + float64(col.B)*alpha),
		A: 255,
	})
}

func (c *Canvas) FillRect(x, y, w, h int, col color.RGBA, alpha float64) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			c.Blend(px, py, col, alpha)
		}
	}
}

func (c *Canvas) StrokeRect(x, y, w, h int, col color.RGBA, alpha float64) {
	for px := x; px < x+w; px++ {
		c.Blend(px, y, col, alpha)
		c.Blend(px, y+h-1, col, alpha)
	}
	for py := y; py < y+h; py++ {
		c.Blend(x, py, col, alpha)
		c.Blend(x+w-1, py, col, alpha)
	}
}

func (c *Canvas) Line(x0, y0, x1, y1, width float64, col color.RGBA, alpha float64) {
	minX := int(math.Floor(math.Min(x0, x1) - width - 1))
	maxX := int(math.Ceil(math.Max(x0, x1) + width + 1))
	minY := int(math.Floor(math.Min(y0, y1) - width - 1))
	maxY := int(math.Ceil(math.Max(y0, y1) + width + 1))
	dx, dy := x1-x0, y1-y0
	den := dx*dx + dy*dy
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			t := 0.0
			if den > 1e-12 {
				t = ((float64(x)-x0)*dx + (float64(y)-y0)*dy) / den
				t = math.Max(0, math.Min(1, t))
			}
			px, py := x0+t*dx, y0+t*dy
			d := math.Hypot(float64(x)-px, float64(y)-py)
			coverage := width*0.5 + 0.55 - d
			if coverage <= 0 {
				continue
			}
			c.Blend(x, y, col, alpha*math.Min(1, coverage))
		}
	}
}

func (c *Canvas) Circle(cx, cy, radius float64, fill bool, width float64, col color.RGBA, alpha float64) {
	if radius <= 0 {
		return
	}
	minX := int(math.Floor(cx - radius - width - 1))
	maxX := int(math.Ceil(cx + radius + width + 1))
	minY := int(math.Floor(cy - radius - width - 1))
	maxY := int(math.Ceil(cy + radius + width + 1))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if fill {
				if d <= radius {
					c.Blend(x, y, col, alpha)
				}
				continue
			}
			if math.Abs(d-radius) <= width*0.5+0.55 {
				c.Blend(x, y, col, alpha)
			}
		}
	}
}

func (c *Canvas) DashedLine(x0, y0, x1, y1, width, dash, gap float64, col color.RGBA, alpha float64) {
	length := math.Hypot(x1-x0, y1-y0)
	if length < 1e-6 {
		return
	}
	ux, uy := (x1-x0)/length, (y1-y0)/length
	for d := 0.0; d < length; d += dash + gap {
		e := math.Min(length, d+dash)
		c.Line(x0+ux*d, y0+uy*d, x0+ux*e, y0+uy*e, width, col, alpha)
	}
}

func Composite(dst *Canvas, src *Canvas, x, y int) {
	for sy := 0; sy < src.H; sy++ {
		for sx := 0; sx < src.W; sx++ {
			col := src.Pix.RGBAAt(sx, sy)
			dst.Blend(x+sx, y+sy, col, float64(col.A)/255)
		}
	}
}

func Downsample(src *Canvas, factor int) *Canvas {
	if factor <= 1 {
		return src
	}
	out := NewCanvas(src.W/factor, src.H/factor, color.RGBA{A: 255})
	for y := 0; y < out.H; y++ {
		for x := 0; x < out.W; x++ {
			var r, g, b uint32
			for yy := 0; yy < factor; yy++ {
				for xx := 0; xx < factor; xx++ {
					c := src.Pix.RGBAAt(x*factor+xx, y*factor+yy)
					r += uint32(c.R)
					g += uint32(c.G)
					b += uint32(c.B)
				}
			}
			n := uint32(factor * factor)
			out.Pix.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(b / n), 255})
		}
	}
	return out
}

func WithAlpha(c color.RGBA, a uint8) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: a}
}

func LerpColor(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 255,
	}
}
