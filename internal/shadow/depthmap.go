package shadow

import (
	"math"

	"shadowbias/internal/m3"
	"shadowbias/internal/scene"
)

type DepthMap struct {
	Width, Height int
	Depth         []float64
	Object        []int
	MinU, MinV    float64
	DU, DV        float64
	Basis         lightBasis
}

func BuildDepthMap(mesh *scene.Mesh, light Light, size int) *DepthMap {
	b := light.basis()
	minU, minV := math.Inf(1), math.Inf(1)
	maxU, maxV := math.Inf(-1), math.Inf(-1)
	for _, tri := range mesh.Triangles {
		for _, p := range [...]m3.Vec{tri.A.P, tri.B.P, tri.C.P} {
			u, v := p.Dot(b.u), p.Dot(b.v)
			minU, maxU = math.Min(minU, u), math.Max(maxU, u)
			minV, maxV = math.Min(minV, v), math.Max(maxV, v)
		}
	}
	padU := math.Max((maxU-minU)*0.03, 0.02)
	padV := math.Max((maxV-minV)*0.03, 0.02)
	minU, maxU = minU-padU, maxU+padU
	minV, maxV = minV-padV, maxV+padV
	du := (maxU - minU) / float64(size)
	dv := (maxV - minV) / float64(size)
	dm := &DepthMap{
		Width: size, Height: size,
		Depth:  make([]float64, size*size),
		Object: make([]int, size*size),
		MinU:   minU, MinV: minV, DU: du, DV: dv,
		Basis: b,
	}
	for i := range dm.Depth {
		dm.Depth[i] = math.Inf(1)
		dm.Object[i] = -1
	}
	for i := range mesh.Triangles {
		dm.rasterTriangle(&mesh.Triangles[i])
	}
	return dm
}

func (d *DepthMap) rasterTriangle(tri *scene.Triangle) {
	ps := [...]m3.Vec{tri.A.P, tri.B.P, tri.C.P}
	var sx, sy, sz [3]float64
	for i, p := range ps {
		sx[i] = (p.Dot(d.Basis.u)-d.MinU)/d.DU - 0.5
		sy[i] = (p.Dot(d.Basis.v)-d.MinV)/d.DV - 0.5
		sz[i] = p.Dot(d.Basis.dir)
	}
	area := edge(sx[0], sy[0], sx[1], sy[1], sx[2], sy[2])
	if math.Abs(area) < 1e-12 {
		return
	}
	x0 := int(math.Floor(math.Min(sx[0], math.Min(sx[1], sx[2])) - 0.5))
	x1 := int(math.Ceil(math.Max(sx[0], math.Max(sx[1], sx[2])) + 0.5))
	y0 := int(math.Floor(math.Min(sy[0], math.Min(sy[1], sy[2]))) - 0.5)
	y1 := int(math.Ceil(math.Max(sy[0], math.Max(sy[1], sy[2])) + 0.5))
	x0, y0 = max(x0, 0), max(y0, 0)
	x1, y1 = min(x1, d.Width-1), min(y1, d.Height-1)
	invArea := 1 / area
	for y := y0; y <= y1; y++ {
		py := float64(y) + 0.5
		for x := x0; x <= x1; x++ {
			px := float64(x) + 0.5
			w0 := edge(sx[1], sy[1], sx[2], sy[2], px, py) * invArea
			w1 := edge(sx[2], sy[2], sx[0], sy[0], px, py) * invArea
			w2 := 1 - w0 - w1
			if w0 < -1e-7 || w1 < -1e-7 || w2 < -1e-7 {
				continue
			}
			depth := w0*sz[0] + w1*sz[1] + w2*sz[2]
			idx := y*d.Width + x
			if depth < d.Depth[idx] {
				d.Depth[idx] = depth
				d.Object[idx] = tri.Object
			}
		}
	}
}

func edge(ax, ay, bx, by, px, py float64) float64 {
	return (px-ax)*(by-ay) - (py-ay)*(bx-ax)
}

func (d *DepthMap) pixel(u, v float64) (x, y int, ok bool) {
	x = int(math.Floor((u - d.MinU) / d.DU))
	y = int(math.Floor((v - d.MinV) / d.DV))
	return x, y, x >= 0 && y >= 0 && x < d.Width && y < d.Height
}

func (d *DepthMap) texelU(x int) float64 { return d.MinU + (float64(x)+0.5)*d.DU }
func (d *DepthMap) texelV(y int) float64 { return d.MinV + (float64(y)+0.5)*d.DV }
