package render

import (
	"image"

	"weathering/internal/math32"
	"weathering/internal/mesh"
	"weathering/internal/weathering"
)

// BakeUVMasks rasterizes the world-space masks into UV texture space at the
// given resolution. Because the Sampler only reads world position and
// interpolated surface data, pixels on either side of a UV seam receive equal
// values wherever their surface points coincide.
func BakeUVMasks(m *mesh.Mesh, sampler *weathering.Sampler, size int,
	channel BakeChannel) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	coverage := make([]float32, size*size)

	for fi, face := range m.CornerPos {
		uvs := m.CornerUV[fi]
		faceNormal := math32.Normalize(math32.Cross(
			math32.Sub(m.Positions[face[1]], m.Positions[face[0]]),
			math32.Sub(m.Positions[face[2]], m.Positions[face[0]]),
		))
		verts := [3]struct {
			uv       mesh.UV
			pos, nrm math32.Vec3
			convex   float32
		}{}
		for i := 0; i < 3; i++ {
			pid := face[i]
			verts[i].uv = uvs[i]
			verts[i].pos = m.Positions[pid]
			verts[i].nrm = faceNormal
			verts[i].convex = sampler.Convexity(pid)
		}

		minX, maxX, minY, maxY := uvBounds(uvs)
		x0 := clampInt(int(minX*float32(size)), 0, size-1)
		x1 := clampInt(int(maxX*float32(size))+1, 0, size-1)
		// The mesh atlas puts row 0 at low V. Map V directly to image rows so
		// atlas row 0 (the three vertical faces) renders on top.
		rowMin := clampInt(int(minY*float32(size)), 0, size-1)
		rowMax := clampInt(int(maxY*float32(size))+1, 0, size-1)

		denom := uvEdge(verts[0].uv, verts[1].uv, verts[2].uv)
		if absF(denom) < 1e-12 {
			continue
		}

		for py := rowMin; py <= rowMax; py++ {
			for px := minInt(x0, x1); px <= maxInt(x0, x1); px++ {
				u := (float32(px) + 0.5) / float32(size)
				v := (float32(py) + 0.5) / float32(size)
				w0 := uvEdge(verts[1].uv, verts[2].uv, mesh.UV{U: u, V: v}) / denom
				w1 := uvEdge(verts[2].uv, verts[0].uv, mesh.UV{U: u, V: v}) / denom
				w2 := uvEdge(verts[0].uv, verts[1].uv, mesh.UV{U: u, V: v}) / denom
				if w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				idx := py*size + px
				pos := math32.Add(math32.Add(
					math32.Scale(verts[0].pos, w0), math32.Scale(verts[1].pos, w1)),
					math32.Scale(verts[2].pos, w2))
				nrm := math32.Normalize(math32.Add(math32.Add(
					math32.Scale(verts[0].nrm, w0), math32.Scale(verts[1].nrm, w1)),
					math32.Scale(verts[2].nrm, w2)))
				convex := verts[0].convex*w0 + verts[1].convex*w1 + verts[2].convex*w2

				masks := sampler.Sample(pos, nrm, convex)
				var value float32
				switch channel {
				case BakeTotal:
					value = masks.Total()
				case BakeWear:
					value = masks.Wear
				case BakeRain:
					value = masks.Rain
				case BakeChipping:
					value = masks.Chipping
				}
				// First writer wins; islands never overlap thanks to the gutter.
				if coverage[idx] == 0 {
					g := uint8(value*255 + 0.5)
					img.Pix[idx*4+0] = g
					img.Pix[idx*4+1] = g
					img.Pix[idx*4+2] = g
					img.Pix[idx*4+3] = 255
					coverage[idx] = 1
				}
			}
		}
	}
	return img
}

// BakeChannel selects which mask is baked as grayscale.
type BakeChannel int

const (
	BakeTotal BakeChannel = iota
	BakeWear
	BakeRain
	BakeChipping
)

func uvEdge(a, b, p mesh.UV) float32 {
	return (b.U-a.U)*(p.V-a.V) - (b.V-a.V)*(p.U-a.U)
}

func uvBounds(uvs [3]mesh.UV) (minX, maxX, minY, maxY float32) {
	minX, maxX = uvs[0].U, uvs[0].U
	minY, maxY = uvs[0].V, uvs[0].V
	for _, uv := range uvs[1:] {
		minX = minF(minX, uv.U)
		maxX = maxF(maxX, uv.U)
		minY = minF(minY, uv.V)
		maxY = maxF(maxY, uv.V)
	}
	return
}

func minF(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
