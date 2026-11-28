// Package raster implements deterministic coverage in pixel space.
package raster

import "subpixel/internal/fixed"

// Rect is an axis-aligned rectangle in Q16.16 coordinates.
type Rect struct {
	MinX fixed.Value
	MinY fixed.Value
	MaxX fixed.Value
	MaxY fixed.Value
}

// NewRect returns a rectangle with ordered bounds.
func NewRect(x0, y0, x1, y1 fixed.Value) Rect {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	return Rect{MinX: x0, MinY: y0, MaxX: x1, MaxY: y1}
}

// Contains reports whether p belongs to r using the top-left fill rule:
// left and top boundaries are inside; right and bottom are outside.
func (r Rect) Contains(p fixed.Point) bool {
	return p.X >= r.MinX && p.X < r.MaxX &&
		p.Y >= r.MinY && p.Y < r.MaxY
}

// PixelCoverage returns the exact area of r clipped to pixel (px, py).
// The result is in [0, 1]. Integer interval comparisons avoid a separate
// floating-point edge decision at pixel boundaries.
func (r Rect) PixelCoverage(px, py int) float64 {
	x0 := fixed.FromInt(px)
	x1 := fixed.FromInt(px + 1)
	y0 := fixed.FromInt(py)
	y1 := fixed.FromInt(py + 1)

	width := overlapFixed(x0, x1, r.MinX, r.MaxX)
	height := overlapFixed(y0, y1, r.MinY, r.MaxY)
	return width * height
}

func overlapFixed(a0, a1, b0, b1 fixed.Value) float64 {
	start := a0
	if b0 > start {
		start = b0
	}
	end := a1
	if b1 < end {
		end = b1
	}
	if end <= start {
		return 0
	}
	return float64(int64(end)-int64(start)) / float64(fixed.One)
}

// FloatRect is an axis-aligned rectangle represented by binary floating-point
// coordinates. It is the reference path for the rendered image.
type FloatRect struct {
	MinX float64
	MinY float64
	MaxX float64
	MaxY float64
}

// PixelCoverage returns the exact area of r clipped to pixel (px, py).
func (r FloatRect) PixelCoverage(px, py int) float64 {
	width := overlapFloat(float64(px), float64(px+1), r.MinX, r.MaxX)
	height := overlapFloat(float64(py), float64(py+1), r.MinY, r.MaxY)
	return width * height
}

// Translate returns r shifted by dx and dy.
func (r FloatRect) Translate(dx, dy float64) FloatRect {
	return FloatRect{
		MinX: r.MinX + dx,
		MinY: r.MinY + dy,
		MaxX: r.MaxX + dx,
		MaxY: r.MaxY + dy,
	}
}

func overlapFloat(a0, a1, b0, b1 float64) float64 {
	start := a0
	if b0 > start {
		start = b0
	}
	end := a1
	if b1 < end {
		end = b1
	}
	if end <= start {
		return 0
	}
	return end - start
}

// Triangle is a triangle in Q16.16 space. NewTriangle normalizes vertex
// winding so that the interior has non-negative edge functions.
type Triangle [3]fixed.Point

// NewTriangle constructs a fill-rule-aware triangle.
func NewTriangle(a, b, c fixed.Point) Triangle {
	if edgeValue(a, b, c) < 0 {
		b, c = c, b
	}
	return Triangle{a, b, c}
}

// Contains applies the top-left rule to a sample point.
func (t Triangle) Contains(p fixed.Point) bool {
	for i := range t {
		a := t[i]
		b := t[(i+1)%len(t)]
		w := edgeValue(a, b, p)
		if w < 0 {
			return false
		}
		if w == 0 && !isTopLeft(a, b) {
			return false
		}
	}
	return true
}

func edgeValue(a, b, p fixed.Point) int64 {
	dx := int64(b.X) - int64(a.X)
	dy := int64(b.Y) - int64(a.Y)
	return dx*(int64(p.Y)-int64(a.Y)) - dy*(int64(p.X)-int64(a.X))
}

func isTopLeft(a, b fixed.Point) bool {
	dx := int64(b.X) - int64(a.X)
	dy := int64(b.Y) - int64(a.Y)
	return dy < 0 || (dy == 0 && dx > 0)
}
