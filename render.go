package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
)

type pt struct{ x, y float64 }

// Canvas maps world coordinates to pixels: sx = x*Scale - OffX.
type Canvas struct {
	Img        *image.RGBA
	Scale      float64
	OffX, OffY float64
}

func NewCanvas(w, h int, scale, centerX, centerY float64) *Canvas {
	return &Canvas{
		Img:   image.NewRGBA(image.Rect(0, 0, w, h)),
		Scale: scale,
		OffX:  centerX*scale - float64(w)/2,
		OffY:  centerY*scale - float64(h)/2,
	}
}

func (c *Canvas) set(x, y int, col color.RGBA) {
	if image.Pt(x, y).In(c.Img.Bounds()) {
		c.Img.SetRGBA(x, y, col)
	}
}

func scaleCol(col color.RGBA, f float64) color.RGBA {
	return color.RGBA{
		clampByte(float64(col.R) * f),
		clampByte(float64(col.G) * f),
		clampByte(float64(col.B) * f),
		255,
	}
}

// Mortar fills the background with noisy cement.
func (c *Canvas) Mortar(seed int64) {
	b := c.Img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			wx := (float64(x) + c.OffX) / c.Scale
			wy := (float64(y) + c.OffY) / c.Scale
			f := 0.88 + 0.14*valueNoise(seed+55, wx*0.08, wy*0.08) + 0.08*hashNoise(x, y, seed+56)
			c.Img.SetRGBA(x, y, color.RGBA{
				clampByte(150 * f), clampByte(142 * f), clampByte(130 * f), 255,
			})
		}
	}
}

// FillPolyTex scanline-fills a polygon with a vertical gradient plus
// deterministic per-pixel speckle.
func (c *Canvas) FillPolyTex(pts []pt, col color.RGBA, texSeed int64) {
	sp := make([]pt, len(pts))
	minY, maxY := math.Inf(1), math.Inf(-1)
	for i, p := range pts {
		sp[i] = pt{p.x*c.Scale - c.OffX, p.y*c.Scale - c.OffY}
		minY = math.Min(minY, sp[i].y)
		maxY = math.Max(maxY, sp[i].y)
	}
	bounds := c.Img.Bounds()
	y0 := max(bounds.Min.Y, int(math.Floor(minY)))
	y1 := min(bounds.Max.Y-1, int(math.Ceil(maxY)))
	for y := y0; y <= y1; y++ {
		yc := float64(y) + 0.5
		var xs []float64
		for i := range sp {
			a, b := sp[i], sp[(i+1)%len(sp)]
			if (a.y <= yc && b.y > yc) || (b.y <= yc && a.y > yc) {
				xs = append(xs, a.x+(yc-a.y)/(b.y-a.y)*(b.x-a.x))
			}
		}
		sort.Float64s(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			xa := max(bounds.Min.X, int(math.Floor(xs[i])))
			xb := min(bounds.Max.X, int(math.Ceil(xs[i+1])))
			for x := xa; x < xb; x++ {
				t := (yc - minY) / math.Max(maxY-minY, 1e-9)
				f := (1.07 - 0.16*t) * (0.93 + 0.14*hashNoise(x, y, texSeed))
				c.set(x, y, scaleCol(col, f))
			}
		}
	}
}

// Line draws a DDA line of the given world-space width.
func (c *Canvas) Line(a, b pt, col color.RGBA, width float64) {
	ax, ay := a.x*c.Scale-c.OffX, a.y*c.Scale-c.OffY
	bx, by := b.x*c.Scale-c.OffX, b.y*c.Scale-c.OffY
	steps := int(math.Hypot(bx-ax, by-ay)) + 1
	w := int(math.Max(1, math.Round(width*c.Scale)))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x, y := ax+(bx-ax)*t, ay+(by-ay)*t
		for dy := 0; dy < w; dy++ {
			for dx := 0; dx < w; dx++ {
				c.set(int(x)+dx, int(y)+dy, col)
			}
		}
	}
}

func (c *Canvas) Outline(pts []pt, col color.RGBA, width float64) {
	for i := range pts {
		c.Line(pts[i], pts[(i+1)%len(pts)], col, width)
	}
}

func savePNG(img *image.RGBA, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
