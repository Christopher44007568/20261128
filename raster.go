package main

import "math"

type Framebuffer struct {
	W, H  int
	Color []Vec3
	Depth []float32
}

func NewFramebuffer(w, h int) *Framebuffer {
	fb := &Framebuffer{W: w, H: h, Color: make([]Vec3, w*h), Depth: make([]float32, w*h)}
	for i := range fb.Depth {
		fb.Depth[i] = 1
	}
	return fb
}

type Varying struct {
	World  Vec3
	Normal Vec3
	Color  Vec3
}

type Shader func(v Varying) Vec3

type screenVert struct {
	sx, sy, sz float32
	invW       float32
	world      Vec3
	normal     Vec3
	color      Vec3
}

func project(mvp Mat4, v Vertex, vpX, vpY, vpW, vpH float32) (screenVert, bool) {
	c, w := mvp.MulVec(v.Pos)
	if w <= 1e-4 {
		return screenVert{}, false
	}
	invW := 1 / w
	nx := c.X * invW
	ny := c.Y * invW
	nz := c.Z * invW
	return screenVert{
		sx:     vpX + (nx*0.5+0.5)*vpW,
		sy:     vpY + (1-(ny*0.5+0.5))*vpH,
		sz:     nz,
		invW:   invW,
		world:  v.Pos,
		normal: v.Normal,
		color:  v.Color,
	}, true
}

func bary(px, py float32, a, b, c screenVert) (w0, w1, w2 float32, ok bool) {
	d := (b.sy-c.sy)*(a.sx-c.sx) + (c.sx-b.sx)*(a.sy-c.sy)
	if float32(math.Abs(float64(d))) < 1e-9 {
		return 0, 0, 0, false
	}
	w0 = ((b.sy-c.sy)*(px-c.sx) + (c.sx-b.sx)*(py-c.sy)) / d
	w1 = ((c.sy-a.sy)*(px-c.sx) + (a.sx-c.sx)*(py-c.sy)) / d
	w2 = 1 - w0 - w1
	return w0, w1, w2, true
}

// RasterizeColor draws triangles into fb through the given viewport.
func RasterizeColor(fb *Framebuffer, tris []Triangle, mvp Mat4, sh Shader) {
	vpW, vpH := float32(fb.W), float32(fb.H)
	for _, t := range tris {
		var sv [3]screenVert
		okAll := true
		for i := 0; i < 3; i++ {
			s, ok := project(mvp, t[i], 0, 0, vpW, vpH)
			if !ok {
				okAll = false
				break
			}
			sv[i] = s
		}
		if !okAll {
			continue
		}
		minX := int(math.Floor(float64(min3(sv[0].sx, sv[1].sx, sv[2].sx))))
		maxX := int(math.Ceil(float64(max3(sv[0].sx, sv[1].sx, sv[2].sx))))
		minY := int(math.Floor(float64(min3(sv[0].sy, sv[1].sy, sv[2].sy))))
		maxY := int(math.Ceil(float64(max3(sv[0].sy, sv[1].sy, sv[2].sy))))
		minX = clampi(minX, 0, fb.W-1)
		maxX = clampi(maxX, 0, fb.W-1)
		minY = clampi(minY, 0, fb.H-1)
		maxY = clampi(maxY, 0, fb.H-1)
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				px, py := float32(x)+0.5, float32(y)+0.5
				w0, w1, w2, ok := bary(px, py, sv[0], sv[1], sv[2])
				if !ok || w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				z := w0*sv[0].sz + w1*sv[1].sz + w2*sv[2].sz
				idx := y*fb.W + x
				if z >= fb.Depth[idx] {
					continue
				}
				den := w0*sv[0].invW + w1*sv[1].invW + w2*sv[2].invW
				if den <= 0 {
					continue
				}
				lerpV := func(getter func(s screenVert) Vec3) Vec3 {
					a := getter(sv[0]).Scale(w0 * sv[0].invW)
					b := getter(sv[1]).Scale(w1 * sv[1].invW)
					c := getter(sv[2]).Scale(w2 * sv[2].invW)
					return a.Add(b).Add(c).Scale(1 / den)
				}
				v := Varying{
					World:  lerpV(func(s screenVert) Vec3 { return s.world }),
					Normal: lerpV(func(s screenVert) Vec3 { return s.normal }).Norm(),
					Color:  lerpV(func(s screenVert) Vec3 { return s.color }),
				}
				fb.Depth[idx] = z
				fb.Color[idx] = sh(v)
			}
		}
	}
}

func min3(a, b, c float32) float32 {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

func max3(a, b, c float32) float32 {
	if b > a {
		a = b
	}
	if c > a {
		a = c
	}
	return a
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
