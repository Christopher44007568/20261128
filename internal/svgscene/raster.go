package svgscene

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
)

type Image struct {
	Width  int
	Height int
	Pix    []Color
}

func NewImage(w, h int, background Color) *Image {
	im := &Image{Width: w, Height: h, Pix: make([]Color, w*h)}
	for i := range im.Pix {
		im.Pix[i] = background
	}
	return im
}

func (im *Image) At(x, y int) Color {
	if x < 0 || y < 0 || x >= im.Width || y >= im.Height {
		return Transparent
	}
	return im.Pix[y*im.Width+x]
}

func (im *Image) Set(x, y int, c Color) {
	if x >= 0 && y >= 0 && x < im.Width && y < im.Height {
		im.Pix[y*im.Width+x] = c
	}
}

func (im *Image) EncodePNG(w io.Writer) error {
	dst := image.NewNRGBA(image.Rect(0, 0, im.Width, im.Height))
	for y := 0; y < im.Height; y++ {
		for x := 0; x < im.Width; x++ {
			c := im.At(x, y)
			dst.SetNRGBA(x, y, color.NRGBA{
				R: to8(c.R), G: to8(c.G), B: to8(c.B), A: to8(c.A),
			})
		}
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(w, dst)
}

func to8(v float64) uint8 {
	return uint8(math.Round(clamp01(v) * 255))
}

type polygon struct {
	Points []Point
	Bounds Rect
}

func newPolygon(pts []Point, matrix Matrix) polygon {
	out := polygon{Points: make([]Point, len(pts))}
	for i, p := range pts {
		out.Points[i] = matrix.Apply(p)
		out.Bounds.AddPoint(out.Points[i])
	}
	return out
}

func (p polygon) Contains(q Point) bool {
	if !pointInBounds(q, p.Bounds) {
		return false
	}
	inside := false
	j := len(p.Points) - 1
	for i := range p.Points {
		a, b := p.Points[i], p.Points[j]
		if (a.Y > q.Y) != (b.Y > q.Y) &&
			q.X < (b.X-a.X)*(q.Y-a.Y)/(b.Y-a.Y)+a.X {
			inside = !inside
		}
		j = i
	}
	return inside
}

func pointInBounds(p Point, r Rect) bool {
	return p.X >= r.X && p.Y >= r.Y && p.X <= r.X+r.Width && p.Y <= r.Y+r.Height
}

type flatSubpath struct {
	Points []Point
	Bounds Rect
}

func flattenToDevice(path Path, matrix Matrix, tolerance float64) []flatSubpath {
	var out []flatSubpath
	for _, sp := range path.Flatten(tolerance) {
		f := flatSubpath{Points: make([]Point, len(sp.Points))}
		for i, p := range sp.Points {
			f.Points[i] = matrix.Apply(p)
			f.Bounds.AddPoint(f.Points[i])
		}
		if len(f.Points) >= 2 {
			out = append(out, f)
		}
	}
	return out
}

func fillContains(subpaths []flatSubpath, p Point, rule string) bool {
	winding := 0
	for _, sp := range subpaths {
		if !pointInBounds(p, sp.Bounds) {
			continue
		}
		pts := sp.Points
		j := len(pts) - 1
		for i := range pts {
			a, b := pts[i], pts[j]
			if a.Y <= p.Y {
				if b.Y > p.Y && cross(b.Sub(a), p.Sub(a)) > 0 {
					winding++
				}
			} else if b.Y <= p.Y && cross(b.Sub(a), p.Sub(a)) < 0 {
				winding--
			}
			j = i
		}
	}
	if rule == "evenodd" {
		return winding%2 != 0
	}
	return winding != 0
}

func strokeContains(polys []polygon, p Point) bool {
	for _, poly := range polys {
		if poly.Contains(p) {
			return true
		}
	}
	return false
}

func gradientColor(scene *Scene, sh *Shape, inv Matrix, paint Paint, device Point) Color {
	g := scene.Gradients[paint.Gradient]
	if g == nil {
		if paint.Color.A > 0 {
			return paint.Color
		}
		return Black
	}
	local := inv.Apply(device)
	var q Point
	if g.Units == "objectBoundingBox" {
		b := sh.LocalBounds
		if b.Empty() {
			return Black
		}
		q = Point{(local.X - b.X) / b.Width, (local.Y - b.Y) / b.Height}
	} else {
		q = local
	}
	if gt, err := g.Transform.Inverse(); err == nil {
		q = gt.Apply(q)
	}
	t := 0.0
	if !g.Radial {
		d := Point{g.X2 - g.X1, g.Y2 - g.Y1}
		den := dot(d, d)
		if den <= 1e-18 {
			return sampleGradient(g.Stops, 1, g.Spread)
		}
		t = dot(Point{q.X - g.X1, q.Y - g.Y1}, d) / den
	} else {
		t = radialGradientT(q, g)
	}
	return sampleGradient(g.Stops, t, g.Spread)
}

func radialGradientT(p Point, g *Gradient) float64 {
	if g.R <= 1e-12 {
		return 1
	}
	f := Point{g.FX, g.FY}
	d := p.Sub(f)
	a := dot(d, d)
	if a <= 1e-18 {
		return 0
	}
	fc := f.Sub(Point{g.CX, g.CY})
	b := 2 * dot(fc, d)
	c := dot(fc, fc) - g.R*g.R
	disc := b*b - 4*a*c
	if disc < 0 {
		return 1
	}
	s := (-b + math.Sqrt(disc)) / (2 * a)
	if s <= 1e-12 {
		return 1
	}
	return 1 / s
}

func blendOver(dst, src Color) Color {
	sa := clamp01(src.A)
	if sa <= 0 {
		return dst
	}
	if sa >= 1 {
		return Color{src.R, src.G, src.B, 1}
	}
	da := clamp01(dst.A)
	oa := sa + da*(1-sa)
	if oa <= 1e-12 {
		return Transparent
	}
	return Color{
		R: (src.R*sa + dst.R*da*(1-sa)) / oa,
		G: (src.G*sa + dst.G*da*(1-sa)) / oa,
		B: (src.B*sa + dst.B*da*(1-sa)) / oa,
		A: oa,
	}
}

func colorDistance(a, b Color) (int, int) {
	maxd, sum := 0, 0
	channels := [][2]float64{
		{a.R, b.R}, {a.G, b.G}, {a.B, b.B}, {a.A, b.A},
	}
	for _, pair := range channels {
		d := int(math.Abs(float64(to8(pair[0])) - float64(to8(pair[1]))))
		if d > maxd {
			maxd = d
		}
		sum += d
	}
	return maxd, sum
}
