package main

import (
	"fmt"
	"image/color"
)

// renderNumbering draws every face unfolded in its own metric UV panel:
// rows run eave->ridge (R0 at the eave), columns along the eave, and each
// tile carries its global ID. Edge tiles keep their clipped polygon shape.
func renderNumbering(faces []*Face, path string) error {
	const (
		scale    = 120.0 // px per metre
		margin   = 40.0
		panelPad = 34.0
		titleH   = 30.0
		footH    = 26.0
	)
	W := 0
	for _, f := range faces {
		min, max := bbox2(f.Poly)
		w := int((max.X-min.X)*scale + 2*(margin+panelPad))
		if w > W {
			W = w
		}
	}
	if W < 900 {
		W = 900
	}
	type panel struct {
		f          *Face
		x, y, w, h float64
	}
	var panels []panel
	y := 60.0
	for _, f := range faces {
		min, max := bbox2(f.Poly)
		h := (max.Y-min.Y)*scale + titleH + footH + 2*panelPad
		panels = append(panels, panel{f, margin, y, float64(W) - 2*margin, h})
		y += h + 24
	}
	y += 110 // legend
	c := NewCanvas(W, int(y), colBg)
	header(c, "UNFOLDED FACES - R ROW C COLUMN  GLOBAL TILE ID")

	for _, p := range panels {
		f := p.f
		min, max := bbox2(f.Poly)
		c.Rect(int(p.x), int(p.y), int(p.w), int(p.h), rgb(247, 245, 239))
		// panel border
		x0, y0 := int(p.x), int(p.y)
		x1, y1 := int(p.x+p.w), int(p.y+p.h)
		c.Line(x0, y0, x1, y0, colDark)
		c.Line(x1, y0, x1, y1, colDark)
		c.Line(x1, y1, x0, y1, colDark)
		c.Line(x0, y1, x0, y0, colDark)
		c.Text(int(p.x)+12, int(p.y)+10, 2, f.Name+"  ROWS EAVE->RIDGE", colDark)

		ox := p.x + panelPad + (p.w-2*panelPad-(max.X-min.X)*scale)/2 - min.X*scale
		oy := p.y + titleH + panelPad
		mapUV := func(q Vec2) Pt {
			return Pt{ox + q.X*scale, oy + (max.Y-q.Y)*scale}
		}
		fill := rgb(f.Fill[0], f.Fill[1], f.Fill[2])
		line := rgb(f.Line[0], f.Line[1], f.Line[2])
		for _, t := range f.Tiles {
			vis := shrink(t.Poly, 0.92)
			pts := make([]Pt, len(vis))
			for i, q := range vis {
				pts[i] = mapUV(q)
			}
			c.FillPoly(pts, fill)
			drawPolyOutline(c, pts, line)
			tmin, tmax := bbox2(t.Poly)
			if tmax.X-tmin.X < 0.24 || tmax.Y-tmin.Y < 0.15 {
				continue // sliver cut tile: no room for a label
			}
			ct := mapUV(polyCentroid(t.Poly))
			c.TextCenter(int(ct.X), int(ct.Y)-8, 1, t.Label(), colDark)
			c.TextCenter(int(ct.X), int(ct.Y)+1, 1, fmt.Sprintf("%d", t.ID), colValley)
		}
		// downslope arrow at panel centre
		cu := (min.X + max.X) / 2
		a := mapUV(Vec2{cu, (min.Y + max.Y) / 2})
		b := mapUV(Vec2{cu, min.Y + 0.12})
		c.ThickLine(a, b, 3, colValley)
		drawArrowHead(c, a, b, colValley)
		c.Text(int(p.x)+12, int(p.y+p.h)-20, 1,
			fmt.Sprintf("SLOPE %d%%  ARROW DOWNSLOPE", f.SlopePct()), colDark)
	}

	legend(c, []string{
		"EACH PANEL IS ONE ROOF SLOPE IN METRIC UV",
		"RED ARROW DOWNSLOPE DIRECTION",
		"ROW 0 STARTS AT THE EAVE",
		"EDGE TILES SHOWN AS THEIR CLIPPED POLYGON",
	})
	return c.SavePNG(path)
}

func drawArrowHead(c *Canvas, a, b Pt, col color.RGBA) {
	dx, dy := b.X-a.X, b.Y-a.Y
	l := hypot(dx, dy)
	if l == 0 {
		return
	}
	dx, dy = dx/l, dy/l
	px, py := -dy, dx
	const s = 7.0
	c.FillPoly([]Pt{
		{b.X, b.Y},
		{b.X - dx*s*1.6 + px*s*0.7, b.Y - dy*s*1.6 + py*s*0.7},
		{b.X - dx*s*1.6 - px*s*0.7, b.Y - dy*s*1.6 - py*s*0.7},
	}, col)
}

func hypot(x, y float64) float64 {
	return sqrt(x*x + y*y)
}
