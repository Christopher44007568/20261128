// Package render is a dependency-free triangle rasterizer. It shades every
// pixel from world-space data so the weathering masks never see UVs and stay
// continuous across the mesh's UV seams.
package render

import (
	"image"
	"math"

	"weathering/internal/math32"
)

// RGB is a linear-ish 8 bit per channel color.
type RGB struct{ R, G, B uint8 }

// Framebuffer holds color and camera-space depth for one render.
type Framebuffer struct {
	W, H  int
	color []RGB
	depth []float32
}

// NewFramebuffer allocates an empty framebuffer filled with far depth.
func NewFramebuffer(w, h int) *Framebuffer {
	fb := &Framebuffer{
		W:     w,
		H:     h,
		color: make([]RGB, w*h),
		depth: make([]float32, w*h),
	}
	for i := range fb.depth {
		fb.depth[i] = 1e18
	}
	return fb
}

// Image converts the color buffer to an NRGBA image for PNG encoding.
func (fb *Framebuffer) Image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, fb.W, fb.H))
	for i, c := range fb.color {
		img.Pix[i*4+0] = c.R
		img.Pix[i*4+1] = c.G
		img.Pix[i*4+2] = c.B
		img.Pix[i*4+3] = 255
	}
	return img
}

// Clear paints the background and resets depth.
func (fb *Framebuffer) Clear(bg RGB) {
	for i := range fb.color {
		fb.color[i] = bg
		fb.depth[i] = 1e18
	}
}

// Vertex carries every interpolated quantity needed while shading.
type Vertex struct {
	Pos        math32.Vec3
	Normal     math32.Vec3 // smooth normal, used for lighting
	FaceNormal math32.Vec3 // flat triangle normal, used for surface classification
	Convexity  float32
}

type projected struct {
	sx, sy float32 // screen pixel coordinates
	invW   float32
	vcam   float32
	v      Vertex
}

// Shader receives an interpolated vertex and returns the final pixel color.
type Shader func(v Vertex) RGB

// DrawTriangle rasterizes one triangle with perspective-correct interpolation.
func (fb *Framebuffer) DrawTriangle(b basis, a, c, d Vertex, shade Shader) {
	pa := fb.project(b, a)
	pb := fb.project(b, c)
	pc := fb.project(b, d)
	if pa.invW <= 0 || pb.invW <= 0 || pc.invW <= 0 {
		return // behind or on the camera plane
	}

	minX := int(mathFloor(min3(pa.sx, pb.sx, pc.sx)))
	maxX := int(mathCeil(max3(pa.sx, pb.sx, pc.sx)))
	minY := int(mathFloor(min3(pa.sy, pb.sy, pc.sy)))
	maxY := int(mathCeil(max3(pa.sy, pb.sy, pc.sy)))
	minX = clampInt(minX, 0, fb.W-1)
	maxX = clampInt(maxX, 0, fb.W-1)
	minY = clampInt(minY, 0, fb.H-1)
	maxY = clampInt(maxY, 0, fb.H-1)

	denom := edge(pa, pb, pc)
	if absF(denom) < 1e-10 {
		return
	}

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px := float32(x) + 0.5
			py := float32(y) + 0.5
			w0 := edge(pb, pc, projected{sx: px, sy: py}) / denom
			w1 := edge(pc, pa, projected{sx: px, sy: py}) / denom
			w2 := edge(pa, pb, projected{sx: px, sy: py}) / denom
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}

			// Perspective-correct weights.
			iw0 := w0 * pa.invW
			iw1 := w1 * pb.invW
			iw2 := w2 * pc.invW
			iwSum := iw0 + iw1 + iw2
			iw0 /= iwSum
			iw1 /= iwSum
			iw2 /= iwSum

			depth := iw0*pa.vcam + iw1*pb.vcam + iw2*pc.vcam
			idx := y*fb.W + x
			if depth >= fb.depth[idx] {
				continue
			}
			fb.depth[idx] = depth
			fb.color[idx] = shade(interpolate(pa.v, pb.v, pc.v, iw0, iw1, iw2))
		}
	}
}

func (fb *Framebuffer) project(b basis, v Vertex) projected {
	x, y, depth := b.view(v.Pos)
	// Standard pinhole projection: divide camera-space offsets by depth and
	// the focal length; aspect only widens the horizontal field of view.
	ndcX := (x / depth) * b.f / b.aspect
	ndcY := (y / depth) * b.f
	sx := (ndcX + 1) * 0.5 * float32(fb.W)
	sy := (1 - (ndcY+1)*0.5) * float32(fb.H)
	invW := 1 / depth
	return projected{sx: sx, sy: sy, invW: invW, vcam: depth, v: v}
}

func edge(a, b, p projected) float32 {
	return (b.sx-a.sx)*(p.sy-a.sy) - (b.sy-a.sy)*(p.sx-a.sx)
}

func interpolate(a, b, c Vertex, w0, w1, w2 float32) Vertex {
	pos := math32.Add(math32.Add(math32.Scale(a.Pos, w0), math32.Scale(b.Pos, w1)),
		math32.Scale(c.Pos, w2))
	n := math32.Add(math32.Add(math32.Scale(a.Normal, w0), math32.Scale(b.Normal, w1)),
		math32.Scale(c.Normal, w2))
	return Vertex{
		Pos:    pos,
		Normal: math32.Normalize(n),
		FaceNormal: math32.Normalize(math32.Add(math32.Add(
			math32.Scale(a.FaceNormal, w0), math32.Scale(b.FaceNormal, w1)),
			math32.Scale(c.FaceNormal, w2))),
		Convexity: a.Convexity*w0 + b.Convexity*w1 + c.Convexity*w2,
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func min3(a, b, c float32) float32 {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

func max3(a, b, c float32) float32 {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}

func mathFloor(x float32) float32 { return float32(math.Floor(float64(x))) }
func mathCeil(x float32) float32  { return float32(math.Ceil(float64(x))) }
func absF(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
