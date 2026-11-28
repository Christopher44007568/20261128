package main

import (
	"math"
	"sort"
)

// Frame holds every debug channel captured in a single camera-locked render.
type Frame struct {
	W, H   int
	Color  []Vec3    // beauty, linear 0..1
	Depth  []float64 // view-space z, +Inf where nothing hit
	Normal []Vec3    // world-space shading normal
	MatID  []uint8
	PassID []uint8
	Alpha  []float64 // accumulated coverage
}

func NewFrame(w, h int) *Frame {
	n := w * h
	f := &Frame{
		W: w, H: h,
		Color:  make([]Vec3, n),
		Depth:  make([]float64, n),
		Normal: make([]Vec3, n),
		MatID:  make([]uint8, n),
		PassID: make([]uint8, n),
		Alpha:  make([]float64, n),
	}
	for i := range f.Depth {
		f.Depth[i] = math.Inf(1)
	}
	return f
}

var lightDir = Norm(Vec3{-0.55, -1.0, -0.35})

func skyColor(ray Vec3) Vec3 {
	t := 0.5*(ray.Y) + 0.5
	return Lerp(Vec3{0.55, 0.62, 0.72}, Vec3{0.16, 0.24, 0.42}, t)
}

func shade(mat Material, n, viewDir Vec3) Vec3 {
	diff := math.Max(0, Dot(n, Scale(lightDir, -1)))
	h := Norm(Scale(Add(Scale(lightDir, -1), Scale(viewDir, -1)), 1))
	spec := math.Pow(math.Max(0, Dot(n, h)), 48) * mat.Specular
	amb := 0.22
	return Vec3{
		mat.Base.X*(amb+0.85*diff) + spec,
		mat.Base.Y*(amb+0.85*diff) + spec,
		mat.Base.Z*(amb+0.85*diff) + spec,
	}
}

type projected struct {
	sx, sy float64
	invZ   float64
	zView  float64
}

func (c *Camera) project(p Vec3, w, h int) projected {
	d := Sub(p, c.Eye)
	vx, vy, vz := Dot(d, c.right), Dot(d, c.up), Dot(d, c.forward)
	aspect := float64(w) / float64(h)
	sx := (vx/(vz*c.tanHalf*aspect)*0.5 + 0.5) * float64(w)
	sy := (0.5 - vy/(vz*c.tanHalf)*0.5) * float64(h)
	return projected{sx: sx, sy: sy, invZ: 1 / vz, zView: vz}
}

// Render rasterizes all objects from the fixed camera. Opaque pass first,
// then transparent pass back-to-front with alpha blending.
func Render(cam *Camera, objs []Object, w, h int) *Frame {
	f := NewFrame(w, h)
	// Sky background.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			f.Color[i] = skyColor(cam.RayThrough(x, y, w, h))
			f.PassID[i] = PassSky
		}
	}
	var opaque, trans []Triangle
	for _, o := range objs {
		for _, t := range o.Tris {
			if t.Pass == PassTransparent {
				trans = append(trans, t)
			} else {
				opaque = append(opaque, t)
			}
		}
	}
	for _, t := range opaque {
		raster(cam, f, t, false)
	}
	sort.Slice(trans, func(a, b int) bool {
		da := Len(Sub(Scale(Add(Add(trans[a].V0, trans[a].V1), trans[a].V2), 1.0/3), cam.Eye))
		db := Len(Sub(Scale(Add(Add(trans[b].V0, trans[b].V1), trans[b].V2), 1.0/3), cam.Eye))
		return da > db
	})
	for _, t := range trans {
		raster(cam, f, t, true)
	}
	return f
}

func raster(cam *Camera, f *Frame, t Triangle, blend bool) {
	w, h := f.W, f.H
	p0 := cam.project(t.V0, w, h)
	p1 := cam.project(t.V1, w, h)
	p2 := cam.project(t.V2, w, h)
	if p0.zView <= 0 || p1.zView <= 0 || p2.zView <= 0 {
		return // behind camera; no clipping needed for this scene
	}
	minX := int(math.Floor(math.Min(p0.sx, math.Min(p1.sx, p2.sx))))
	maxX := int(math.Ceil(math.Max(p0.sx, math.Max(p1.sx, p2.sx))))
	minY := int(math.Floor(math.Min(p0.sy, math.Min(p1.sy, p2.sy))))
	maxY := int(math.Ceil(math.Max(p0.sy, math.Max(p1.sy, p2.sy))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX > w-1 {
		maxX = w - 1
	}
	if maxY > h-1 {
		maxY = h - 1
	}
	den := (p1.sy-p2.sy)*(p0.sx-p2.sx) + (p2.sx-p1.sx)*(p0.sy-p2.sy)
	if math.Abs(den) < 1e-9 {
		return
	}
	mat := materials[t.Mat]
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := ((p1.sy-p2.sy)*(px-p2.sx) + (p2.sx-p1.sx)*(py-p2.sy)) / den
			w1 := ((p2.sy-p0.sy)*(px-p2.sx) + (p0.sx-p2.sx)*(py-p2.sy)) / den
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			invZ := w0*p0.invZ + w1*p1.invZ + w2*p2.invZ
			z := 1 / invZ
			i := y*w + x
			if z >= f.Depth[i] {
				continue
			}
			// Perspective-correct normal interpolation.
			n := Norm(Vec3{
				(w0*t.N0.X*p0.invZ + w1*t.N1.X*p1.invZ + w2*t.N2.X*p2.invZ) * z,
				(w0*t.N0.Y*p0.invZ + w1*t.N1.Y*p1.invZ + w2*t.N2.Y*p2.invZ) * z,
				(w0*t.N0.Z*p0.invZ + w1*t.N1.Z*p1.invZ + w2*t.N2.Z*p2.invZ) * z,
			})
			hit := Add(cam.Eye, Scale(cam.RayThrough(x, y, w, h), z))
			viewDir := Norm(Sub(hit, cam.Eye))
			c := shade(mat, n, viewDir)
			if blend {
				a := t.Alpha
				prev := f.Color[i]
				f.Color[i] = Lerp(prev, c, a)
				f.Alpha[i] = a
				// Keep opaque depth/normal/mat underneath; only mark pass.
				f.PassID[i] = PassTransparent
				continue
			}
			f.Depth[i] = z
			f.Normal[i] = n
			f.MatID[i] = t.Mat
			f.PassID[i] = t.Pass
			f.Alpha[i] = 1
			f.Color[i] = c
		}
	}
}
