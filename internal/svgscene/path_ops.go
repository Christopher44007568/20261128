package svgscene

import (
	"math"
)

// Subpath is flattened geometry in user coordinates.
type Subpath struct {
	Points []Point
	Closed bool
}

func (p Path) Flatten(tolerance float64) []Subpath {
	if tolerance <= 0 {
		tolerance = 0.05
	}
	var out []Subpath
	var points []Point
	var current, start Point
	var cubicCtrl, quadCtrl Point
	lastOp := byte(0)

	flush := func(closed bool) {
		if len(points) == 0 {
			return
		}
		clean := points[:1]
		for _, q := range points[1:] {
			if distance(clean[len(clean)-1], q) > 1e-9 {
				clean = append(clean, q)
			}
		}
		if closed && len(clean) > 1 && distance(clean[0], clean[len(clean)-1]) < 1e-9 {
			clean = clean[:len(clean)-1]
		}
		if len(clean) > 0 {
			out = append(out, Subpath{Points: append([]Point(nil), clean...), Closed: closed})
		}
		points = nil
	}

	for _, seg := range p.Segments {
		op := seg.Op[0]
		rel := op >= 'a' && op <= 'z'
		u := byte(op)
		if rel {
			u -= 'a' - 'A'
		}
		args := seg.Args
		pt := func(i int) Point {
			q := Point{args[i], args[i+1]}
			if rel {
				q = q.Add(current)
			}
			return q
		}
		switch u {
		case 'M':
			flush(false)
			current = pt(0)
			start = current
			points = append(points, current)
			lastOp = u
		case 'L':
			current = pt(0)
			points = append(points, current)
			lastOp = u
		case 'H':
			if rel {
				current.X += args[0]
			} else {
				current.X = args[0]
			}
			points = append(points, current)
			lastOp = u
		case 'V':
			if rel {
				current.Y += args[0]
			} else {
				current.Y = args[0]
			}
			points = append(points, current)
			lastOp = u
		case 'C', 'S':
			var c1 Point
			if u == 'C' {
				c1 = pt(0)
			} else if lastOp == 'C' || lastOp == 'S' {
				c1 = current.Mul(2).Sub(cubicCtrl)
			} else {
				c1 = current
			}
			var c2, end Point
			if u == 'C' {
				c2, end = pt(2), pt(4)
			} else {
				c2, end = pt(0), pt(2)
			}
			step := curveSteps(current, c1, c2, end, tolerance)
			for i := 1; i <= step; i++ {
				points = append(points, cubicAt(current, c1, c2, end, float64(i)/float64(step)))
			}
			current, cubicCtrl, lastOp = end, c2, u
		case 'Q', 'T':
			var ctrl Point
			if u == 'Q' {
				ctrl = pt(0)
			} else if lastOp == 'Q' || lastOp == 'T' {
				ctrl = current.Mul(2).Sub(quadCtrl)
			} else {
				ctrl = current
			}
			var end Point
			if u == 'Q' {
				end = pt(2)
			} else {
				end = pt(0)
			}
			step := curveSteps(current, ctrl, ctrl, end, tolerance)
			for i := 1; i <= step; i++ {
				points = append(points, quadAt(current, ctrl, end, float64(i)/float64(step)))
			}
			current, quadCtrl, lastOp = end, ctrl, u
		case 'A':
			large := args[3] != 0
			sweep := args[4] != 0
			end := pt(5)
			cs, err := arcToCubics(current, args[0], args[1], args[2], large, sweep, end)
			if err != nil || len(cs) == 0 {
				points = append(points, end)
			} else {
				from := current
				for _, c := range cs {
					step := curveSteps(from, c.P1, c.P2, c.P3, tolerance)
					for i := 1; i <= step; i++ {
						points = append(points, cubicAt(from, c.P1, c.P2, c.P3, float64(i)/float64(step)))
					}
					from = c.P3
				}
			}
			current, lastOp = end, u
		case 'Z':
			current = start
			flush(true)
			lastOp = u
		}
		if u != 'C' && u != 'S' {
			cubicCtrl = Point{}
		}
		if u != 'Q' && u != 'T' {
			quadCtrl = Point{}
		}
	}
	flush(false)
	return out
}

func cubicAt(p0, p1, p2, p3 Point, t float64) Point {
	mt := 1 - t
	a, b, c, d := mt*mt*mt, 3*mt*mt*t, 3*mt*t*t, t*t*t
	return Point{
		X: a*p0.X + b*p1.X + c*p2.X + d*p3.X,
		Y: a*p0.Y + b*p1.Y + c*p2.Y + d*p3.Y,
	}
}

func quadAt(p0, p1, p2 Point, t float64) Point {
	mt := 1 - t
	return Point{
		X: mt*mt*p0.X + 2*mt*t*p1.X + t*t*p2.X,
		Y: mt*mt*p0.Y + 2*mt*t*p1.Y + t*t*p2.Y,
	}
}

func curveSteps(p0, p1, p2, p3 Point, tolerance float64) int {
	poly := distance(p0, p1) + distance(p1, p2) + distance(p2, p3)
	n := int(math.Ceil(math.Sqrt(poly / math.Max(tolerance, 1e-6))))
	if n < 1 {
		n = 1
	}
	if n > 64 {
		n = 64
	}
	return n
}

func (p Path) Bounds() Rect {
	var r Rect
	for _, sp := range p.Flatten(0.02) {
		for _, q := range sp.Points {
			r.AddPoint(q)
		}
	}
	return r
}

// Transform applies an affine matrix. Arcs are expanded to cubic segments
// because an affine transform of a circular arc is not generally expressible
// with unchanged arc parameters.
func (p Path) Transform(m Matrix) Path {
	var out Path
	var current, start Point
	for _, seg := range p.Segments {
		op := seg.Op[0]
		rel := op >= 'a' && op <= 'z'
		u := op
		if rel {
			u -= 'a' - 'A'
		}
		args := seg.Args
		abs := func(i int) Point {
			q := Point{args[i], args[i+1]}
			if rel {
				q = q.Add(current)
			}
			return q
		}
		switch u {
		case 'M', 'L':
			q := m.Apply(abs(0))
			out.Segments = append(out.Segments, Segment{Op: string(u), Args: []float64{q.X, q.Y}})
			current = q
			if u == 'M' {
				start = q
			}
		case 'H', 'V':
			q := current
			v := args[0]
			if rel {
				if u == 'H' {
					v += current.X
				} else {
					v += current.Y
				}
			}
			if u == 'H' {
				q.X = v
			} else {
				q.Y = v
			}
			q = m.Apply(q)
			out.Segments = append(out.Segments, Segment{Op: "L", Args: []float64{q.X, q.Y}})
			current = q
		case 'C':
			vals := make([]float64, 6)
			for i := 0; i < 3; i++ {
				q := m.Apply(abs(i * 2))
				vals[i*2], vals[i*2+1] = q.X, q.Y
			}
			out.Segments = append(out.Segments, Segment{Op: "C", Args: vals})
			current = Point{vals[4], vals[5]}
		case 'S':
			vals := make([]float64, 4)
			for i := 0; i < 2; i++ {
				q := m.Apply(abs(i * 2))
				vals[i*2], vals[i*2+1] = q.X, q.Y
			}
			out.Segments = append(out.Segments, Segment{Op: "S", Args: vals})
			current = Point{vals[2], vals[3]}
		case 'Q':
			vals := make([]float64, 4)
			for i := 0; i < 2; i++ {
				q := m.Apply(abs(i * 2))
				vals[i*2], vals[i*2+1] = q.X, q.Y
			}
			out.Segments = append(out.Segments, Segment{Op: "Q", Args: vals})
			current = Point{vals[2], vals[3]}
		case 'T':
			q := m.Apply(abs(0))
			out.Segments = append(out.Segments, Segment{Op: "T", Args: []float64{q.X, q.Y}})
			current = q
		case 'A':
			end := abs(5)
			cs, err := arcToCubics(current, args[0], args[1], args[2], args[3] != 0, args[4] != 0, end)
			if err != nil || len(cs) == 0 {
				q := m.Apply(end)
				out.Segments = append(out.Segments, Segment{Op: "L", Args: []float64{q.X, q.Y}})
			} else {
				for _, c := range cs {
					p1, p2, p3 := m.Apply(c.P1), m.Apply(c.P2), m.Apply(c.P3)
					out.Segments = append(out.Segments, Segment{
						Op: "C", Args: []float64{p1.X, p1.Y, p2.X, p2.Y, p3.X, p3.Y},
					})
				}
			}
			current = m.Apply(end)
		case 'Z':
			out.Segments = append(out.Segments, Segment{Op: "Z"})
			current = start
		}
	}
	return out
}
