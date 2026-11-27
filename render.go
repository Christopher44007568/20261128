package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func vsub(a, b Vec3) Vec3    { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func vdot(a, b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func vcross(a, b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func vnorm(a Vec3) Vec3 {
	l := math.Sqrt(vdot(a, a))
	if l == 0 {
		return Vec3{}
	}
	return Vec3{a.X / l, a.Y / l, a.Z / l}
}

type Camera struct {
	Right, Up, Forward Vec3
	Center             Vec3
	Scale              float64
	W, H               int
}

func (c Camera) project(p Vec3) (float64, float64, float64) {
	d := vsub(p, c.Center)
	x := vdot(d, c.Right)*c.Scale + float64(c.W)/2
	y := float64(c.H)/2 - vdot(d, c.Up)*c.Scale
	z := vdot(d, c.Forward)
	return x, y, z
}

func FitCamera(m *Model, w, h int) Camera {
	forward := vnorm(Vec3{1, 0.75, 1.25})
	right := vnorm(vcross(forward, Vec3{0, 1, 0}))
	up := vcross(right, forward)
	cam := Camera{Right: right, Up: up, Forward: forward, Scale: 1, W: w, H: h}
	if len(m.Positions) == 0 {
		return cam
	}
	min, max := m.Positions[0], m.Positions[0]
	for _, p := range m.Positions[1:] {
		min = Vec3{math.Min(min.X, p.X), math.Min(min.Y, p.Y), math.Min(min.Z, p.Z)}
		max = Vec3{math.Max(max.X, p.X), math.Max(max.Y, p.Y), math.Max(max.Z, p.Z)}
	}
	cam.Center = Vec3{(min.X + max.X) / 2, (min.Y + max.Y) / 2, (min.Z + max.Z) / 2}
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, p := range m.Positions {
		x, y, _ := cam.project(p)
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	sx := float64(w) * 0.85 / math.Max(maxX-minX, 1e-9)
	sy := float64(h) * 0.85 / math.Max(maxY-minY, 1e-9)
	cam.Scale = math.Min(sx, sy)
	return cam
}

type canvas struct {
	img *image.RGBA
	z   []float64
	w   int
	h   int
}

func newCanvas(w, h int, bg color.RGBA) *canvas {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, bg.A
	}
	z := make([]float64, w*h)
	for i := range z {
		z[i] = math.Inf(1)
	}
	return &canvas{img: img, z: z, w: w, h: h}
}

func (c *canvas) tri(x0, y0, z0, x1, y1, z1, x2, y2, z2 float64, col color.RGBA) {
	minX := int(math.Floor(math.Min(x0, math.Min(x1, x2))))
	maxX := int(math.Ceil(math.Max(x0, math.Max(x1, x2))))
	minY := int(math.Floor(math.Min(y0, math.Min(y1, y2))))
	maxY := int(math.Ceil(math.Max(y0, math.Max(y1, y2))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= c.w {
		maxX = c.w - 1
	}
	if maxY >= c.h {
		maxY = c.h - 1
	}
	edge := func(ax, ay, bx, by, px, py float64) float64 {
		return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
	}
	area := edge(x0, y0, x1, y1, x2, y2)
	if area == 0 {
		return
	}
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			fx, fy := float64(px)+0.5, float64(py)+0.5
			w0 := edge(x1, y1, x2, y2, fx, fy) / area
			w1 := edge(x2, y2, x0, y0, fx, fy) / area
			w2 := edge(x0, y0, x1, y1, fx, fy) / area
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			z := w0*z0 + w1*z1 + w2*z2
			i := py*c.w + px
			if z < c.z[i] {
				c.z[i] = z
				o := i * 4
				c.img.Pix[o], c.img.Pix[o+1], c.img.Pix[o+2], c.img.Pix[o+3] = col.R, col.G, col.B, 255
			}
		}
	}
}

func (c *canvas) save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.img)
}

func faceColor(m *Model, f Face, groupIdx int) color.RGBA {
	if groupIdx >= 0 {
		h := math.Mod(float64(groupIdx)*0.61803398875, 1)
		return hsv(h, 0.62, 0.95)
	}
	if f.Mat < 0 {
		return color.RGBA{170, 170, 170, 255}
	}
	name := m.MatNames[f.Mat]
	var hash uint32 = 2166136261
	for i := 0; i < len(name); i++ {
		hash = (hash ^ uint32(name[i])) * 16777619
	}
	return hsv(float64(hash%360)/360, 0.55, 0.9)
}

func hsv(h, s, v float64) color.RGBA {
	i := math.Floor(h * 6)
	f := h*6 - i
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	var r, g, b float64
	switch int(i) % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return color.RGBA{uint8(r*255 + 0.5), uint8(g*255 + 0.5), uint8(b*255 + 0.5), 255}
}

func render(m *Model, cam Camera, shaded bool, groupColors bool) *canvas {
	c := newCanvas(cam.W, cam.H, color.RGBA{24, 26, 32, 255})
	light := vnorm(Vec3{0.45, 0.65, -0.7})
	groups := m.Groups()
	faceGroup := make([]int, len(m.Faces))
	for gi, g := range groups {
		for i := g.Start; i < g.End; i++ {
			faceGroup[i] = gi
		}
	}
	for fi, f := range m.Faces {
		if len(f.Verts) < 3 {
			continue
		}
		gi := -1
		if groupColors {
			gi = faceGroup[fi]
		}
		base := faceColor(m, f, gi)
		col := base
		if shaded {
			p0 := m.Positions[f.Verts[0].V]
			p1 := m.Positions[f.Verts[1].V]
			p2 := m.Positions[f.Verts[2].V]
			n := vnorm(vcross(vsub(p1, p0), vsub(p2, p0)))
			nc := Vec3{vdot(n, cam.Right), vdot(n, cam.Up), vdot(n, cam.Forward)}
			if nc.Z > 0 {
				nc = Vec3{-nc.X, -nc.Y, -nc.Z}
			}
			diff := math.Max(0, vdot(nc, light))
			k := 0.35 + 0.65*diff
			col = color.RGBA{
				uint8(math.Min(255, float64(base.R)*k)),
				uint8(math.Min(255, float64(base.G)*k)),
				uint8(math.Min(255, float64(base.B)*k)),
				255,
			}
		}
		x0, y0, z0 := cam.project(m.Positions[f.Verts[0].V])
		for i := 1; i+1 < len(f.Verts); i++ {
			x1, y1, z1 := cam.project(m.Positions[f.Verts[i].V])
			x2, y2, z2 := cam.project(m.Positions[f.Verts[i+1].V])
			c.tri(x0, y0, z0, x1, y1, z1, x2, y2, z2, col)
		}
	}
	return c
}

func silhouette(m *Model, cam Camera) []bool {
	mask := make([]bool, cam.W*cam.H)
	c := newCanvas(cam.W, cam.H, color.RGBA{0, 0, 0, 255})
	white := color.RGBA{255, 255, 255, 255}
	for _, f := range m.Faces {
		if len(f.Verts) < 3 {
			continue
		}
		x0, y0, z0 := cam.project(m.Positions[f.Verts[0].V])
		for i := 1; i+1 < len(f.Verts); i++ {
			x1, y1, z1 := cam.project(m.Positions[f.Verts[i].V])
			x2, y2, z2 := cam.project(m.Positions[f.Verts[i+1].V])
			c.tri(x0, y0, z0, x1, y1, z1, x2, y2, z2, white)
		}
	}
	for i := range mask {
		mask[i] = c.img.Pix[i*4] != 0
	}
	return mask
}
