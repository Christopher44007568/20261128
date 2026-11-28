package ssr

import "math"

// GBuffer stores everything the screen-space pass needs per pixel.
type GBuffer struct {
	W, H   int
	Depth  []float64 // view-space z, +Inf for sky
	ViewZ  []float64
	ViewX  []float64
	ViewY  []float64
	Normal []Vec3 // view-space geometric normal
	Albedo []Vec3 // linear albedo of the primary hit
	ObjID  []int
	Mat    []*Material
	Hit    []bool
}

func NewGBuffer(w, h int) *GBuffer {
	n := w * h
	g := &GBuffer{
		W: w, H: h,
		Depth:  make([]float64, n),
		ViewZ:  make([]float64, n),
		ViewX:  make([]float64, n),
		ViewY:  make([]float64, n),
		Normal: make([]Vec3, n),
		Albedo: make([]Vec3, n),
		ObjID:  make([]int, n),
		Mat:    make([]*Material, n),
		Hit:    make([]bool, n),
	}
	for i := range g.Depth {
		g.Depth[i] = math.Inf(1)
	}
	return g
}

func (g *GBuffer) idx(x, y int) int { return y*g.W + x }

func (g *GBuffer) InBounds(u, q float64) bool {
	ix, iy := int(math.Floor(u)), int(math.Floor(q))
	return ix >= 0 && iy >= 0 && ix < g.W && iy < g.H
}

// BuildGBuffer ray-casts the scene once to fill the geometry buffers.
func BuildGBuffer(scene *Scene, cam *Camera, w, h int) *GBuffer {
	g := NewGBuffer(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := g.idx(x, y)
			dir := cam.RayDir(x, y, w, h)
			hit, ok := scene.Trace(cam.Eye, dir)
			if !ok {
				continue
			}
			g.Hit[i] = true
			g.ObjID[i] = hit.ObjectID
			g.Mat[i] = hit.Material
			g.Albedo[i] = hit.Material.Albedo
			v := cam.ToView(hit.Point)
			g.ViewX[i], g.ViewY[i], g.ViewZ[i] = v.X, v.Y, v.Z
			g.Depth[i] = v.Z
			nw := hit.Normal.Norm()
			nv := Vec3{nw.Dot(cam.right), nw.Dot(cam.up), nw.Dot(cam.forward)}
			g.Normal[i] = nv.Norm()
		}
	}
	return g
}
