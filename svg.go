package main

import (
	"fmt"
	"strings"
)

// palette 立面配色
var palette = struct {
	Wall       string
	Solid      string
	Window     string
	Corner     string
	Slab       string
	SlabHatch  string
	Transition string
	Seam       string
	Ink        string
	Grid       string
}{
	Wall:       "#f4f1ea",
	Solid:      "#d9d2c3",
	Window:     "#7fb3d5",
	Corner:     "#8d7b68",
	Slab:       "#5d5145",
	SlabHatch:  "#7a6a58",
	Transition: "#e67e22",
	Seam:       "#4a4a4a",
	Ink:        "#1f1f1f",
	Grid:       "#c9c3b6",
}

type canvas struct {
	b    strings.Builder
	w, h float64
}

func newCanvas(w, h float64) *canvas {
	c := &canvas{w: w, h: h}
	fmt.Fprintf(&c.b,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f" font-family="'Noto Sans CJK SC','PingFang SC','Microsoft YaHei',sans-serif">`+"\n",
		w, h, w, h)
	c.rect(0, 0, w, h, "#ffffff", "none", 0)
	return c
}

func (c *canvas) string() string { return c.b.String() + "</svg>\n" }

// y 把建筑坐标（米，z 向上）转成 SVG 像素（y 向下）
func (c *canvas) y(z, originZ, scale float64) float64 {
	return c.h - margin - (z-originZ)*scale
}

const margin = 40.0

func (c *canvas) rect(x, y, w, h float64, fill, stroke string, sw float64) {
	fmt.Fprintf(&c.b,
		`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" stroke="%s" stroke-width="%.2f"/>`+"\n",
		x, y, w, h, fill, stroke, sw)
}

func (c *canvas) line(x1, y1, x2, y2 float64, stroke string, sw float64) {
	fmt.Fprintf(&c.b, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%.2f"/>`+"\n",
		x1, y1, x2, y2, stroke, sw)
}

func (c *canvas) dashedLine(x1, y1, x2, y2 float64, stroke string, sw float64) {
	fmt.Fprintf(&c.b,
		`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%.2f" stroke-dasharray="6 4"/>`+"\n",
		x1, y1, x2, y2, stroke, sw)
}

func (c *canvas) circle(cx, cy, r float64, fill string) {
	fmt.Fprintf(&c.b, `<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s"/>`+"\n", cx, cy, r, fill)
}

func (c *canvas) polyline(points, stroke string, sw float64, fill string) {
	fmt.Fprintf(&c.b, `<polyline points="%s" fill="%s" stroke="%s" stroke-width="%.2f"/>`+"\n",
		points, fill, stroke, sw)
}

func (c *canvas) text(x, y, size float64, s string, anchor string) {
	if anchor == "" {
		anchor = "start"
	}
	fmt.Fprintf(&c.b, `<text x="%.2f" y="%.2f" font-size="%.1f" text-anchor="%s" fill="%s">%s</text>`+"\n",
		x, y, size, anchor, palette.Ink, s)
}

func (c *canvas) titleText(s string) { c.text(margin, 28, fontTitle, s, "start") }

// hatchBand 在矩形带内画剖面斜线
func (c *canvas) hatchBand(x, y, w, h float64, color string, gap float64) {
	c.rect(x, y, w, h, color, palette.Ink, 0.8)
	for xx := x - h; xx < x+w; xx += gap {
		c.line(xx, y+h, xx+h, y, palette.SlabHatch, 0.6)
	}
}
