package svgscene

import "math"

type strokeSequence struct {
	Points []Point
	Closed bool
}

func buildStrokePolygons(subs []Subpath, style StrokeStyle, matrix Matrix) []polygon {
	half := style.Width / 2
	if half <= 0 {
		return nil
	}
	var out []polygon
	for _, sub := range subs {
		var seqs []strokeSequence
		if len(style.Dash) > 0 {
			seqs = dashPolyline(sub.Points, sub.Closed, style.Dash, style.DashOffset)
		} else {
			seqs = []strokeSequence{{Points: sub.Points, Closed: sub.Closed}}
		}
		for _, seq := range seqs {
			pts := cleanPoints(seq.Points)
			if len(pts) == 0 {
				continue
			}
			if len(pts) == 1 {
				if style.LineCap == "round" {
					out = append(out, newCirclePolygon(pts[0], half, 18, matrix))
				}
				continue
			}
			closed := seq.Closed && len(pts) > 2
			for i := 0; i+1 < len(pts); i++ {
				addSegmentQuad(&out, pts[i], pts[i+1], half, matrix)
			}
			joins := len(pts) - 2
			if closed {
				addSegmentQuad(&out, pts[len(pts)-1], pts[0], half, matrix)
				joins = len(pts)
			}
			for j := 0; j < joins; j++ {
				var prev, vertex, next Point
				if closed {
					prev = pts[(j-1+len(pts))%len(pts)]
					vertex = pts[j]
					next = pts[(j+1)%len(pts)]
				} else {
					prev, vertex, next = pts[j], pts[j+1], pts[j+2]
				}
				addJoin(&out, prev, vertex, next, half, style, matrix)
			}
			if !closed {
				addCap(&out, pts[0], pts[1], half, style.LineCap, matrix)
				addCap(&out, pts[len(pts)-1], pts[len(pts)-2], half, style.LineCap, matrix)
			}
		}
	}
	return out
}

func cleanPoints(pts []Point) []Point {
	out := make([]Point, 0, len(pts))
	for _, p := range pts {
		if len(out) == 0 || distance(out[len(out)-1], p) > 1e-9 {
			out = append(out, p)
		}
	}
	if len(out) > 1 && distance(out[0], out[len(out)-1]) < 1e-9 {
		out = out[:len(out)-1]
	}
	return out
}

func addSegmentQuad(out *[]polygon, a, b Point, half float64, matrix Matrix) {
	d := normalize(b.Sub(a))
	if d == (Point{}) {
		return
	}
	n := Point{-d.Y * half, d.X * half}
	*out = append(*out, newPolygon([]Point{
		a.Add(n), b.Add(n), b.Sub(n), a.Sub(n),
	}, matrix))
}

func addJoin(out *[]polygon, prev, vertex, next Point, half float64, style StrokeStyle, matrix Matrix) {
	d1 := normalize(vertex.Sub(prev))
	d2 := normalize(next.Sub(vertex))
	if d1 == (Point{}) || d2 == (Point{}) {
		return
	}
	turn := cross(d1, d2)
	if math.Abs(turn) < 1e-9 {
		return
	}
	side := -1.0
	if turn < 0 {
		side = 1
	}
	n1 := Point{-d1.Y * side * half, d1.X * side * half}
	n2 := Point{-d2.Y * side * half, d2.X * side * half}
	o1, o2 := vertex.Add(n1), vertex.Add(n2)
	switch style.LineJoin {
	case "round":
		*out = append(*out, newCirclePolygon(vertex, half, 18, matrix))
	case "bevel":
		*out = append(*out, newPolygon([]Point{vertex, o1, o2}, matrix))
	default:
		den := cross(d1, d2)
		if math.Abs(den) < 1e-12 {
			*out = append(*out, newPolygon([]Point{vertex, o1, o2}, matrix))
			return
		}
		t := cross(o2.Sub(o1), d2) / den
		miter := o1.Add(d1.Mul(t))
		limit := half * math.Max(style.MiterLimit, 1)
		if distance(vertex, miter) <= limit {
			*out = append(*out, newPolygon([]Point{vertex, o1, miter, o2}, matrix))
		} else {
			*out = append(*out, newPolygon([]Point{vertex, o1, o2}, matrix))
		}
	}
}

func addCap(out *[]polygon, end, inward Point, half float64, cap string, matrix Matrix) {
	d := normalize(end.Sub(inward))
	if d == (Point{}) {
		return
	}
	n := Point{-d.Y * half, d.X * half}
	switch cap {
	case "round":
		*out = append(*out, newCirclePolygon(end, half, 18, matrix))
	case "square":
		tip := end.Add(d.Mul(half))
		*out = append(*out, newPolygon([]Point{
			end.Add(n), tip.Add(n), tip.Sub(n), end.Sub(n),
		}, matrix))
	}
}

func newCirclePolygon(c Point, radius float64, sides int, matrix Matrix) polygon {
	pts := make([]Point, sides)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(sides)
		pts[i] = Point{c.X + math.Cos(a)*radius, c.Y + math.Sin(a)*radius}
	}
	return newPolygon(pts, matrix)
}

func dashPolyline(points []Point, closed bool, pattern []float64, offset float64) []strokeSequence {
	pts := cleanPoints(points)
	if closed && len(pts) > 0 {
		pts = append(pts, pts[0])
	}
	if len(pts) < 2 {
		return nil
	}
	pat := make([]float64, 0, len(pattern)+1)
	for _, d := range pattern {
		pat = append(pat, math.Max(0, d))
	}
	if len(pat) == 0 {
		return []strokeSequence{{Points: pts}}
	}
	if len(pat)%2 == 1 {
		pat = append(pat, append([]float64(nil), pat...)...)
	}
	total := 0.0
	for _, d := range pat {
		total += d
	}
	if total <= 1e-12 {
		return []strokeSequence{{Points: pts}}
	}
	offset = math.Mod(offset, total)
	if offset < 0 {
		offset += total
	}
	idx := 0
	remain := pat[0]
	for offset > 1e-12 {
		if offset >= remain {
			offset -= remain
			idx = (idx + 1) % len(pat)
			remain = pat[idx]
		} else {
			remain -= offset
			offset = 0
		}
	}
	on := idx%2 == 0
	var out []strokeSequence
	var current []Point
	flush := func() {
		if len(current) >= 2 {
			out = append(out, strokeSequence{Points: current})
		}
		current = nil
	}
	p := pts[0]
	for i := 0; i+1 < len(pts); i++ {
		q := pts[i+1]
		segLen := distance(p, q)
		d := normalize(q.Sub(p))
		travelled := 0.0
		for segLen-travelled > 1e-9 {
			take := math.Min(segLen-travelled, remain)
			a, b := p.Add(d.Mul(travelled)), p.Add(d.Mul(travelled+take))
			if on {
				if len(current) == 0 {
					current = append(current, a)
				}
				current = append(current, b)
			}
			travelled += take
			remain -= take
			if remain <= 1e-9 {
				if on {
					flush()
				}
				idx = (idx + 1) % len(pat)
				remain = pat[idx]
				on = idx%2 == 0
			}
		}
		p = q
	}
	flush()
	return out
}
