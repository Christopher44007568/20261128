package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
)

type Pt struct{ X, Y float64 }

type Canvas struct {
	Img  *image.RGBA
	W, H int
}

func rgb(r, g, b uint8) color.RGBA { return color.RGBA{r, g, b, 255} }

func NewCanvas(w, h int, bg color.RGBA) *Canvas {
	c := &Canvas{Img: image.NewRGBA(image.Rect(0, 0, w, h)), W: w, H: h}
	for i := 0; i < len(c.Img.Pix); i += 4 {
		c.Img.Pix[i], c.Img.Pix[i+1], c.Img.Pix[i+2], c.Img.Pix[i+3] = bg.R, bg.G, bg.B, 255
	}
	return c
}

func (c *Canvas) Set(x, y int, col color.RGBA) {
	if x >= 0 && x < c.W && y >= 0 && y < c.H {
		i := c.Img.PixOffset(x, y)
		c.Img.Pix[i], c.Img.Pix[i+1], c.Img.Pix[i+2], c.Img.Pix[i+3] = col.R, col.G, col.B, 255
	}
}

func (c *Canvas) Rect(x, y, w, h int, col color.RGBA) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.Set(i, j, col)
		}
	}
}

// FillPoly fills a polygon with the even-odd scanline rule.
func (c *Canvas) FillPoly(pts []Pt, col color.RGBA) {
	if len(pts) < 3 {
		return
	}
	yMin, yMax := pts[0].Y, pts[0].Y
	for _, p := range pts[1:] {
		yMin = math.Min(yMin, p.Y)
		yMax = math.Max(yMax, p.Y)
	}
	for y := int(math.Floor(yMin)); y <= int(math.Ceil(yMax)); y++ {
		yc := float64(y) + 0.5
		var xs []float64
		for i := range pts {
			a, b := pts[i], pts[(i+1)%len(pts)]
			if (a.Y <= yc) == (b.Y <= yc) {
				continue
			}
			xs = append(xs, a.X+(yc-a.Y)/(b.Y-a.Y)*(b.X-a.X))
		}
		sort.Float64s(xs)
		for k := 0; k+1 < len(xs); k += 2 {
			for x := int(math.Ceil(xs[k] - 0.5)); x <= int(math.Floor(xs[k+1]-0.5)); x++ {
				c.Set(x, y, col)
			}
		}
	}
}

func (c *Canvas) Line(x0, y0, x1, y1 int, col color.RGBA) {
	dx, dy := abs(x1-x0), abs(y1-y0)
	sx, sy := sgn(x1-x0), sgn(y1-y0)
	err := dx - dy
	for {
		c.Set(x0, y0, col)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

// ThickLine draws a line by stamping discs along it.
func (c *Canvas) ThickLine(a, b Pt, w float64, col color.RGBA) {
	d := math.Hypot(b.X-a.X, b.Y-a.Y)
	steps := int(math.Max(1, d/(w*0.35)))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		c.Disc(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t, w/2, col)
	}
}

func (c *Canvas) Disc(cx, cy, r float64, col color.RGBA) {
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			dx, dy := float64(x)-cx+0.5, float64(y)-cy+0.5
			if dx*dx+dy*dy <= r*r {
				c.Set(x, y, col)
			}
		}
	}
}

func (c *Canvas) Text(x, y, scale int, s string, col color.RGBA) {
	cx := x
	for _, r := range s {
		g, ok := glyphs[r]
		if !ok {
			g = glyphs[' ']
		}
		for row := 0; row < 7; row++ {
			for gc := 0; gc < 5; gc++ {
				if g[row][gc] == '#' {
					c.Rect(cx+gc*scale, y+row*scale, scale, scale, col)
				}
			}
		}
		cx += 6 * scale
	}
}

func textWidth(s string, scale int) int { return len(s)*6*scale - scale }

func (c *Canvas) TextCenter(cx, y, scale int, s string, col color.RGBA) {
	c.Text(cx-textWidth(s, scale)/2, y, scale, s, col)
}

func (c *Canvas) SavePNG(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Img)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sgn(x int) int {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}
