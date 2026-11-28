package main

import (
	"fmt"
	"math"
	"strings"
)

const (
	cellPx = 24.0
	margin = 24.0
)

var pipeColors = []string{
	"#1f77b4", "#2ca02c", "#9467bd", "#8c564b",
	"#e377c2", "#7f7f7f", "#bcbd22", "#17becf",
}

type fpoint struct{ x, y float64 }

func cellCenter(p Point) fpoint {
	return fpoint{margin + (float64(p.X)+0.5)*cellPx, margin + (float64(p.Y)+0.5)*cellPx}
}

func dist(a, b fpoint) float64 {
	return math.Hypot(b.x-a.x, b.y-a.y)
}

// splinePath builds an SVG path through the polyline vertices with
// quadratic fillets at each bend. The fillet radius is clamped to
// half the shorter adjacent segment so tight bends cannot
// self-intersect.
func splinePath(verts []fpoint, maxFillet float64) string {
	if len(verts) < 2 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "M %.1f %.1f ", verts[0].x, verts[0].y)
	for i := 1; i < len(verts)-1; i++ {
		prev, cur, next := verts[i-1], verts[i], verts[i+1]
		d1 := dist(prev, cur)
		d2 := dist(cur, next)
		r := maxFillet
		if d1/2 < r {
			r = d1 / 2
		}
		if d2/2 < r {
			r = d2 / 2
		}
		in := fpoint{cur.x - (cur.x-prev.x)/d1*r, cur.y - (cur.y-prev.y)/d1*r}
		out := fpoint{cur.x + (next.x-cur.x)/d2*r, cur.y + (next.y-cur.y)/d2*r}
		fmt.Fprintf(&b, "L %.1f %.1f Q %.1f %.1f %.1f %.1f ", in.x, in.y, cur.x, cur.y, out.x, out.y)
	}
	last := verts[len(verts)-1]
	fmt.Fprintf(&b, "L %.1f %.1f", last.x, last.y)
	return b.String()
}

// orthoPath builds a plain polyline path through the vertices.
func orthoPath(verts []fpoint) string {
	var b strings.Builder
	for i, v := range verts {
		if i == 0 {
			fmt.Fprintf(&b, "M %.1f %.1f ", v.x, v.y)
		} else {
			fmt.Fprintf(&b, "L %.1f %.1f ", v.x, v.y)
		}
	}
	return b.String()
}

func pipeVertices(p *Pipe) []fpoint {
	var verts []fpoint
	for _, s := range p.Segments {
		if len(verts) == 0 {
			verts = append(verts, cellCenter(s.A))
		}
		verts = append(verts, cellCenter(s.B))
	}
	if len(verts) == 0 && len(p.Cells) > 0 {
		verts = append(verts, cellCenter(p.Cells[0]))
	}
	return verts
}

// RenderSVG draws walls, occupancy volumes, pipe bodies, vias and
// conflict highlights. mode is "ortho" or "spline".
func (n *Network) RenderSVG(mode string) string {
	w := n.World
	width := margin*2 + float64(w.W)*cellPx
	height := margin*2 + float64(w.H)*cellPx
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`, width, height, width, height)
	b.WriteString(`<rect width="100%" height="100%" fill="#fafafa"/>`)

	// grid
	b.WriteString(`<g stroke="#e8e8e8" stroke-width="1">`)
	for x := 0; x <= w.W; x++ {
		px := margin + float64(x)*cellPx
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f"/>`, px, margin, px, height-margin)
	}
	for y := 0; y <= w.H; y++ {
		py := margin + float64(y)*cellPx
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f"/>`, margin, py, width-margin, py)
	}
	b.WriteString(`</g>`)

	// walls
	b.WriteString(`<g fill="#555">`)
	for y := 0; y < w.H; y++ {
		for x := 0; x < w.W; x++ {
			if w.wall[y*w.W+x] {
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f"/>`,
					margin+float64(x)*cellPx, margin+float64(y)*cellPx, cellPx, cellPx)
			}
		}
	}
	b.WriteString(`</g>`)

	// occupancy volumes (translucent halo around each pipe)
	b.WriteString(`<g fill="none" stroke-linecap="round" stroke-linejoin="round">`)
	for _, p := range n.Pipes {
		d := pipePathFor(p, mode)
		if d == "" {
			continue
		}
		occW := (2*p.Radius + 1) * cellPx
		fmt.Fprintf(&b, `<path d="%s" stroke="%s" stroke-opacity="0.15" stroke-width="%.1f"/>`,
			d, pipeColors[(p.ID-1)%len(pipeColors)], occW)
	}
	b.WriteString(`</g>`)

	// pipe bodies
	b.WriteString(`<g fill="none" stroke-linecap="round" stroke-linejoin="round">`)
	for _, p := range n.Pipes {
		d := pipePathFor(p, mode)
		if d == "" {
			continue
		}
		fmt.Fprintf(&b, `<path d="%s" stroke="%s" stroke-width="%.1f"/>`,
			d, pipeColors[(p.ID-1)%len(pipeColors)], 2*p.Radius*cellPx)
	}
	b.WriteString(`</g>`)

	// vias: endpoints and tee joints with connection-radius rings
	b.WriteString(`<g>`)
	for _, p := range n.Pipes {
		color := pipeColors[(p.ID-1)%len(pipeColors)]
		ends := []Point{p.Cells[0], p.Cells[len(p.Cells)-1]}
		for _, e := range ends {
			c := cellCenter(e)
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="%s" stroke-width="1.5" stroke-dasharray="3 2"/>`,
				c.x, c.y, p.ConnRad*cellPx, color)
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#fff" stroke="%s" stroke-width="2"/>`,
				c.x, c.y, p.Radius*cellPx*0.6, color)
		}
		if p.JointAt >= 0 {
			c := cellCenter(p.Cells[p.JointAt])
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="%s" stroke-width="1.5" stroke-dasharray="3 2"/>`,
				c.x, c.y, p.ConnRad*cellPx, color)
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" stroke="#222" stroke-width="1.5"/>`,
				c.x, c.y, p.Radius*cellPx*0.7, color)
		}
	}
	b.WriteString(`</g>`)

	// conflict highlights: filled red disc with a white cross
	b.WriteString(`<g>`)
	for _, c := range n.Conflicts {
		cc := cellCenter(c.At)
		r := cellPx * 0.45
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#d62728" fill-opacity="0.9"/>`, cc.x, cc.y, r)
		x1, y1 := cc.x-r*0.6, cc.y-r*0.6
		x2, y2 := cc.x+r*0.6, cc.y+r*0.6
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#fff" stroke-width="2.5"/>`, x1, y1, x2, y2)
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#fff" stroke-width="2.5"/>`, x1, y2, x2, y1)
	}
	b.WriteString(`</g>`)

	b.WriteString(`</svg>`)
	return b.String()
}

func pipePathFor(p *Pipe, mode string) string {
	verts := pipeVertices(p)
	if len(verts) < 2 {
		return ""
	}
	if mode == "spline" {
		return splinePath(verts, p.Radius*cellPx*1.5)
	}
	return orthoPath(verts)
}
