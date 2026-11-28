package svgscene

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Point is a two-dimensional point in SVG user coordinates.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }
func (p Point) Sub(q Point) Point { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) Mul(s float64) Point {
	return Point{p.X * s, p.Y * s}
}
func dot(a, b Point) float64      { return a.X*b.X + a.Y*b.Y }
func cross(a, b Point) float64    { return a.X*b.Y - a.Y*b.X }
func length(p Point) float64      { return math.Hypot(p.X, p.Y) }
func distance(a, b Point) float64 { return length(a.Sub(b)) }
func normalize(p Point) Point {
	n := length(p)
	if n == 0 {
		return Point{}
	}
	return Point{p.X / n, p.Y / n}
}

// Rect is an axis-aligned rectangle.
type Rect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	set    bool
}

func (r Rect) Empty() bool {
	return !(r.Width > 0 && r.Height > 0) ||
		math.IsNaN(r.X) || math.IsNaN(r.Y) ||
		math.IsNaN(r.Width) || math.IsNaN(r.Height)
}

func (r Rect) Center() Point {
	return Point{r.X + r.Width/2, r.Y + r.Height/2}
}

func (r *Rect) AddPoint(p Point) {
	if !r.set && r.Width == 0 && r.Height == 0 {
		r.set = true
		r.X, r.Y, r.Width, r.Height = p.X, p.Y, 0, 0
		return
	}
	r.set = true
	minX := math.Min(r.X, p.X)
	minY := math.Min(r.Y, p.Y)
	maxX := math.Max(r.X+r.Width, p.X)
	maxY := math.Max(r.Y+r.Height, p.Y)
	r.X, r.Y = minX, minY
	r.Width, r.Height = maxX-minX, maxY-minY
}

func unionRect(a, b Rect) Rect {
	if a.Empty() {
		return b
	}
	if b.Empty() {
		return a
	}
	minX := math.Min(a.X, b.X)
	minY := math.Min(a.Y, b.Y)
	maxX := math.Max(a.X+a.Width, b.X+b.Width)
	maxY := math.Max(a.Y+a.Height, b.Y+b.Height)
	return Rect{X: minX, Y: minY, Width: maxX - minX, Height: maxY - minY}
}

// Matrix is the SVG affine matrix [a b c d e f].
// x' = a*x + c*y + e
// y' = b*x + d*y + f
type Matrix struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
	C float64 `json:"c"`
	D float64 `json:"d"`
	E float64 `json:"e"`
	F float64 `json:"f"`
}

var Identity = Matrix{A: 1, D: 1}

func (m Matrix) Apply(p Point) Point {
	return Point{
		X: m.A*p.X + m.C*p.Y + m.E,
		Y: m.B*p.X + m.D*p.Y + m.F,
	}
}

// Mul returns m*n: n is applied first, then m.
func (m Matrix) Mul(n Matrix) Matrix {
	return Matrix{
		A: m.A*n.A + m.C*n.B,
		B: m.B*n.A + m.D*n.B,
		C: m.A*n.C + m.C*n.D,
		D: m.B*n.C + m.D*n.D,
		E: m.A*n.E + m.C*n.F + m.E,
		F: m.B*n.E + m.D*n.F + m.F,
	}
}

func (m Matrix) Inverse() (Matrix, error) {
	det := m.A*m.D - m.B*m.C
	if math.Abs(det) < 1e-12 {
		return Matrix{}, fmt.Errorf("matrix is singular")
	}
	return Matrix{
		A: m.D / det,
		B: -m.B / det,
		C: -m.C / det,
		D: m.A / det,
		E: (m.C*m.F - m.D*m.E) / det,
		F: (m.B*m.E - m.A*m.F) / det,
	}, nil
}

func Translate(x, y float64) Matrix { return Matrix{A: 1, D: 1, E: x, F: y} }
func Scale(x, y float64) Matrix     { return Matrix{A: x, D: y} }

func Rotate(deg float64) Matrix {
	r := deg * math.Pi / 180
	c, s := math.Cos(r), math.Sin(r)
	return Matrix{A: c, B: s, C: -s, D: c}
}

func SkewX(deg float64) Matrix {
	return Matrix{A: 1, C: math.Tan(deg * math.Pi / 180), D: 1}
}

func SkewY(deg float64) Matrix {
	return Matrix{A: 1, B: math.Tan(deg * math.Pi / 180), D: 1}
}

func parseNumberList(s string) ([]float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var out []float64
	for len(s) > 0 {
		s = strings.TrimLeft(s, " \t\r\n,")
		if s == "" {
			break
		}
		i := 0
		if s[0] == '+' || s[0] == '-' {
			i++
		}
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i < len(s) && s[i] == '.' {
			i++
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
			}
		}
		if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
			i++
			if i < len(s) && (s[i] == '+' || s[i] == '-') {
				i++
			}
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
			}
		}
		if i == 0 || (i == 1 && (s[0] == '+' || s[0] == '-')) {
			return nil, fmt.Errorf("invalid number near %q", s)
		}
		v, err := strconv.ParseFloat(s[:i], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q: %w", s[:i], err)
		}
		out = append(out, v)
		s = s[i:]
	}
	return out, nil
}
