package render

import (
	"math"

	"occlusiondemo/internal/geom"
)

func BoxVisiblePixels(img *Image, cam Camera, box geom.Box) int {
	visible := 0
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
		visible += visibleTriangle(img, verts[0], verts[1], verts[2])
		visible += visibleTriangle(img, verts[0], verts[2], verts[3])
	}
	return visible
}

func visibleTriangle(img *Image, a, b, c screenVertex) int {
	area := edge(a, b, c)
	if math.Abs(area) < 1e-9 {
		return 0
	}
	minX := max(0, int(math.Floor(math.Min(a.X, math.Min(b.X, c.X)))))
	maxX := min(img.Width-1, int(math.Ceil(math.Max(a.X, math.Max(b.X, c.X)))))
	minY := max(0, int(math.Floor(math.Min(a.Y, math.Min(b.Y, c.Y)))))
	maxY := min(img.Height-1, int(math.Ceil(math.Max(a.Y, math.Max(b.Y, c.Y)))))
	invA, invB, invC := 1/a.Z, 1/b.Z, 1/c.Z
	visible := 0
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
			if z+1e-4 < float64(img.Depth[y*img.Width+x]) {
				visible++
			}
		}
	}
	return visible
}
