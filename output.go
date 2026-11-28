package main

import (
	"fmt"
	"math"
)

// Grid composites the four debug channels into a labeled 2x2 sheet,
// each cell with its own legend strip underneath.
func Grid(f *Frame) *Canvas {
	channels := []Channel{ChDepth, ChNormal, ChMaterial, ChPass}
	titles := []string{"DEPTH", "NORMAL", "MATERIAL ID", "PASS BOUNDARY"}
	cellW, cellH := f.W, f.H
	titleH := 18
	legends := make([]*Canvas, 4)
	legH := 0
	for i, ch := range channels {
		legends[i] = Legend(ch, cellW)
		if legends[i].H > legH {
			legH = legends[i].H
		}
	}
	gap := 6
	W := cellW*2 + gap*3
	H := (cellH+titleH+legH)*2 + gap*3
	c := NewCanvas(W, H, Vec3{0.08, 0.08, 0.09})
	for i, ch := range channels {
		col, row := i%2, i/2
		x := gap + col*(cellW+gap)
		y := gap + row*(cellH+titleH+legH+gap)
		drawText(c, x+2, y+5, 1, titles[i], Vec3{1, 1, 1})
		c.Blit(View(f, ch), x, y+titleH)
		ly := y + titleH + cellH + (legH-legends[i].H)/2
		c.Blit(legends[i], x, ly)
	}
	return c
}

// DirtyRegion is one connected cluster of changed pixels.
type DirtyRegion struct {
	MinX, MinY, MaxX, MaxY int
	Count                  int
}

// DiffMask returns per-pixel change flags between two frames.
func DiffMask(a, b *Frame, threshold float64) []bool {
	mask := make([]bool, a.W*a.H)
	for i := range mask {
		d := math.Abs(a.Color[i].X-b.Color[i].X) +
			math.Abs(a.Color[i].Y-b.Color[i].Y) +
			math.Abs(a.Color[i].Z-b.Color[i].Z)
		mask[i] = d > threshold
	}
	return mask
}

// FindRegions groups dirty pixels into connected components (4-neighbor),
// dropping specks smaller than minSize.
func FindRegions(mask []bool, w, h, minSize int) []DirtyRegion {
	seen := make([]bool, len(mask))
	var regions []DirtyRegion
	for start := range mask {
		if !mask[start] || seen[start] {
			continue
		}
		stack := []int{start}
		seen[start] = true
		r := DirtyRegion{MinX: w, MinY: h, MaxX: -1, MaxY: -1}
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := i%w, i/w
			r.Count++
			if x < r.MinX {
				r.MinX = x
			}
			if x > r.MaxX {
				r.MaxX = x
			}
			if y < r.MinY {
				r.MinY = y
			}
			if y > r.MaxY {
				r.MaxY = y
			}
			for _, nb := range []int{i - 1, i + 1, i - w, i + w} {
				nx, ny := nb%w, nb/w
				if nb < 0 || nb >= len(mask) || ny < 0 || ny >= h {
					continue
				}
				if (nb == i-1 || nb == i+1) && ny != y {
					continue // row wrap
				}
				_ = nx
				if mask[nb] && !seen[nb] {
					seen[nb] = true
					stack = append(stack, nb)
				}
			}
		}
		if r.Count >= minSize {
			regions = append(regions, r)
		}
	}
	return regions
}

// DirtyMap renders the baseline dimmed, dirty pixels as a heat overlay,
// and each region boxed with an index label.
func DirtyMap(base *Frame, mask []bool, regions []DirtyRegion) *Canvas {
	c := NewCanvas(base.W, base.H, Vec3{0, 0, 0})
	for i := range c.Pix {
		c.Pix[i] = Scale(base.Color[i], 0.35)
		if mask[i] {
			c.Pix[i] = Lerp(c.Pix[i], Vec3{1, 0.15, 0.05}, 0.85)
		}
	}
	for idx, r := range regions {
		drawRect(c, r.MinX-2, r.MinY-2, r.MaxX+2, r.MaxY+2, Vec3{1, 1, 0})
		label := fmt.Sprintf("#%d", idx+1)
		drawText(c, r.MinX, max(0, r.MinY-12), 1, label, Vec3{1, 1, 0})
	}
	return c
}

func drawRect(c *Canvas, x0, y0, x1, y1 int, col Vec3) {
	for x := x0; x <= x1; x++ {
		c.Set(x, y0, col)
		c.Set(x, y1, col)
	}
	for y := y0; y <= y1; y++ {
		c.Set(x0, y, col)
		c.Set(x1, y, col)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
