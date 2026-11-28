package render

import (
	"image"

	"weathering/internal/math32"
	"weathering/internal/mesh"
	"weathering/internal/noise"
)

// BakeNaiveUV reproduces the intentionally broken baseline: noise sampled
// directly from UV coordinates per island. It exists only as a visual
// reference showing the seam discontinuity that world-space sampling removes.
func BakeNaiveUV(m *mesh.Mesh, size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	coverage := make([]bool, size*size)

	for fi := range m.CornerPos {
		uvs := m.CornerUV[fi]
		minX, maxX, minY, maxY := uvBounds(uvs)
		x0 := clampInt(int(minX*float32(size)), 0, size-1)
		x1 := clampInt(int(maxX*float32(size))+1, 0, size-1)
		rowMin := clampInt(int(minY*float32(size)), 0, size-1)
		rowMax := clampInt(int(maxY*float32(size))+1, 0, size-1)

		denom := uvEdge(uvs[0], uvs[1], uvs[2])
		if absF(denom) < 1e-12 {
			continue
		}

		for py := rowMin; py <= rowMax; py++ {
			for px := x0; px <= x1; px++ {
				u := (float32(px) + 0.5) / float32(size)
				v := (float32(py) + 0.5) / float32(size)
				w0 := uvEdge(uvs[1], uvs[2], mesh.UV{U: u, V: v}) / denom
				w1 := uvEdge(uvs[2], uvs[0], mesh.UV{U: u, V: v}) / denom
				w2 := uvEdge(uvs[0], uvs[1], mesh.UV{U: u, V: v}) / denom
				if w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				idx := py*size + px
				if coverage[idx] {
					continue
				}
				// UV-local value noise: neighboring islands desync even where
				// their 3D edges are welded together.
				n := noise.Fbm(math32.Vec3{X: u * 8, Y: v * 8, Z: 0},
					1, 4, 4242, math32.Vec3{X: 1, Y: 1, Z: 1})
				g := uint8(n*255 + 0.5)
				img.Pix[idx*4+0] = g
				img.Pix[idx*4+1] = g
				img.Pix[idx*4+2] = g
				img.Pix[idx*4+3] = 255
				coverage[idx] = true
			}
		}
	}
	return img
}
