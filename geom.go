package main

import "math"

type Vec2 struct{ X, Y float64 }
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a Vec3) Len() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Norm() Vec3   { return a.Scale(1 / a.Len()) }

func sub2(a, b Vec2) Vec2      { return Vec2{a.X - b.X, a.Y - b.Y} }
func cross2(a, b Vec2) float64 { return a.X*b.Y - a.Y*b.X }

func signedArea(p []Vec2) float64 {
	s := 0.0
	for i := range p {
		j := (i + 1) % len(p)
		s += p[i].X*p[j].Y - p[j].X*p[i].Y
	}
	return s / 2
}

func polyArea(p []Vec2) float64 { return math.Abs(signedArea(p)) }

func polyCentroid(p []Vec2) Vec2 {
	a := signedArea(p)
	cx, cy := 0.0, 0.0
	for i := range p {
		j := (i + 1) % len(p)
		t := p[i].X*p[j].Y - p[j].X*p[i].Y
		cx += (p[i].X + p[j].X) * t
		cy += (p[i].Y + p[j].Y) * t
	}
	return Vec2{cx / (6 * a), cy / (6 * a)}
}

func ensureCCW(p []Vec2) []Vec2 {
	if signedArea(p) < 0 {
		for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
			p[i], p[j] = p[j], p[i]
		}
	}
	return p
}

func assertConvex(p []Vec2) {
	n := len(p)
	for i := 0; i < n; i++ {
		a, b, c := p[i], p[(i+1)%n], p[(i+2)%n]
		if cross2(sub2(b, a), sub2(c, b)) < -1e-9 {
			panic("polygon not convex")
		}
	}
}

// clipHalfPlane keeps the part of subj on the left of directed edge a->b.
// The inside test is exact: an epsilon here can keep a vertex that lies a
// hair outside the edge and turn the result into a self-intersecting
// "bowtie" polygon (this corrupts tiles whose corner nearly touches the
// valley line).
func clipHalfPlane(subj []Vec2, a, b Vec2) []Vec2 {
	var out []Vec2
	n := len(subj)
	edge := sub2(b, a)
	for i := 0; i < n; i++ {
		p, q := subj[i], subj[(i+1)%n]
		dp := cross2(edge, sub2(p, a))
		dq := cross2(edge, sub2(q, a))
		inP, inQ := dp >= 0, dq >= 0
		if inP {
			out = append(out, p)
		}
		if inP != inQ {
			t := dp / (dp - dq)
			out = append(out, Vec2{p.X + t*(q.X-p.X), p.Y + t*(q.Y-p.Y)})
		}
	}
	return out
}

// clipConvex clips subject polygon by a convex CCW clip polygon.
func clipConvex(subj, clip []Vec2) []Vec2 {
	out := subj
	for i := range clip {
		j := (i + 1) % len(clip)
		out = clipHalfPlane(out, clip[i], clip[j])
		if len(out) == 0 {
			return nil
		}
	}
	return out
}

// insideConvex reports whether p is inside convex CCW polygon (eps tolerant).
func insideConvex(p Vec2, poly []Vec2, tol float64) bool {
	for i := range poly {
		j := (i + 1) % len(poly)
		if cross2(sub2(poly[j], poly[i]), sub2(p, poly[i])) < -tol {
			return false
		}
	}
	return true
}

func bbox2(p []Vec2) (min, max Vec2) {
	min, max = p[0], p[0]
	for _, q := range p[1:] {
		if q.X < min.X {
			min.X = q.X
		}
		if q.Y < min.Y {
			min.Y = q.Y
		}
		if q.X > max.X {
			max.X = q.X
		}
		if q.Y > max.Y {
			max.Y = q.Y
		}
	}
	return
}

// distToSegment returns the distance from p to segment s in 3D.
func distToSegment(p Vec3, s [2]Vec3) float64 {
	d := s[1].Sub(s[0])
	t := p.Sub(s[0]).Dot(d) / d.Dot(d)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return p.Sub(s[0].Add(d.Scale(t))).Len()
}
