package render

import (
	"math"

	"occlusiondemo/internal/geom"
)

type Color struct {
	R, G, B uint8
}

func (c Color) Shade(f float64) Color {
	f = math.Max(0, math.Min(1, f))
	return Color{
		R: uint8(float64(c.R) * f),
		G: uint8(float64(c.G) * f),
		B: uint8(float64(c.B) * f),
	}
}

type Image struct {
	Width, Height int
	Pix           []uint8
	Depth         []float32
}

func NewImage(width, height int) *Image {
	img := &Image{
		Width: width, Height: height,
		Pix:   make([]uint8, width*height*3),
		Depth: make([]float32, width*height),
	}
	for i := range img.Depth {
		img.Depth[i] = float32(math.Inf(1))
	}
	return img
}

func (img *Image) Clone() *Image {
	out := &Image{
		Width: img.Width, Height: img.Height,
		Pix:   append([]uint8(nil), img.Pix...),
		Depth: append([]float32(nil), img.Depth...),
	}
	return out
}

func (img *Image) ForEachPixel(fn func(x, y int, c Color) Color) {
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			i := (y*img.Width + x) * 3
			c := Color{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
			c = fn(x, y, c)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = c.R, c.G, c.B
		}
	}
}

func (img *Image) Dim(factor float64) {
	img.ForEachPixel(func(_, _ int, c Color) Color {
		return Color{
			R: uint8(float64(c.R)*factor + 18),
			G: uint8(float64(c.G)*factor + 20),
			B: uint8(float64(c.B)*factor + 22),
		}
	})
}

func (img *Image) SetPixel(x, y int, c Color) {
	if x < 0 || y < 0 || x >= img.Width || y >= img.Height {
		return
	}
	i := (y*img.Width + x) * 3
	img.Pix[i], img.Pix[i+1], img.Pix[i+2] = c.R, c.G, c.B
}

func (img *Image) DrawRect(box ScreenBox, c Color, thickness int) {
	if box.Empty() {
		return
	}
	if thickness < 1 {
		thickness = 1
	}
	for t := 0; t < thickness; t++ {
		y0, y1 := box.MinY+t, box.MaxY-t
		x0, x1 := box.MinX+t, box.MaxX-t
		for x := x0; x <= x1; x++ {
			img.SetPixel(x, y0, c)
			img.SetPixel(x, y1, c)
		}
		for y := y0; y <= y1; y++ {
			img.SetPixel(x0, y, c)
			img.SetPixel(x1, y, c)
		}
	}
}

func (img *Image) Fill(c Color) {
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			img.SetPixel(x, y, c)
		}
	}
}

type screenVertex struct {
	X, Y, Z float64
}

func projectVertex(cam Camera, p geom.Vec3) (screenVertex, bool) {
	pp, ok := cam.Project(p)
	if !ok {
		return screenVertex{}, false
	}
	return screenVertex{X: pp.X, Y: pp.Y, Z: pp.Z}, true
}

func drawTriangle(img *Image, a, b, c screenVertex, color Color) {
	area := edge(a, b, c)
	if math.Abs(area) < 1e-9 {
		return
	}
	minX := max(0, int(math.Floor(math.Min(a.X, math.Min(b.X, c.X)))))
	maxX := min(img.Width-1, int(math.Ceil(math.Max(a.X, math.Max(b.X, c.X)))))
	minY := max(0, int(math.Floor(math.Min(a.Y, math.Min(b.Y, c.Y)))))
	maxY := min(img.Height-1, int(math.Ceil(math.Max(a.Y, math.Max(b.Y, c.Y)))))
	invA, invB, invC := 1/a.Z, 1/b.Z, 1/c.Z
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			p := screenVertex{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			w0 := edge(b, c, p) / area
			w1 := edge(c, a, p) / area
			w2 := edge(a, b, p) / area
			if w0 < -1e-7 || w1 < -1e-7 || w2 < -1e-7 {
				continue
			}
			invZ := w0*invA + w1*invB + w2*invC
			if invZ <= 0 {
				continue
			}
			z := 1 / invZ
			idx := y*img.Width + x
			if z < float64(img.Depth[idx]) {
				img.Depth[idx] = float32(z)
				img.SetPixel(x, y, color)
			}
		}
	}
}

func edge(a, b, p screenVertex) float64 {
	return (p.X-a.X)*(b.Y-a.Y) - (p.Y-a.Y)*(b.X-a.X)
}

func DrawBox(img *Image, cam Camera, box geom.Box, color Color) {
	light := geom.Vec3{X: -0.35, Y: 0.82, Z: -0.45}.Normalize()
	for _, face := range box.Faces() {
		diffuse := math.Max(0, face.Normal.Dot(light))
		faceColor := color.Shade(0.54 + 0.46*diffuse)
		verts := [4]screenVertex{}
		ok := true
		for i, corner := range face.Corners {
			verts[i], ok = projectVertex(cam, corner)
			if !ok {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		drawTriangle(img, verts[0], verts[1], verts[2], faceColor)
		drawTriangle(img, verts[0], verts[2], verts[3], faceColor)
	}
}

func DrawBoxDepth(img *Image, cam Camera, box geom.Box) {
	for _, face := range box.Faces() {
		verts := [4]screenVertex{}
		ok := true
		for i, corner := range face.Corners {
			verts[i], ok = projectVertex(cam, corner)
			if !ok {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		drawTriangle(img, verts[0], verts[1], verts[2], Color{})
		drawTriangle(img, verts[0], verts[2], verts[3], Color{})
	}
}
