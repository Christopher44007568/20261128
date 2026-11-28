package main

import "math"

type Camera struct {
	Center Vec3
	Zoom   float64
}

func (c Camera) HalfExtent() float64 {
	if c.Zoom <= 1e-6 {
		return 0.56
	}
	return 0.56 / c.Zoom
}

func (c Camera) Point(u, v float64) Vec3 {
	h := c.HalfExtent()
	return Vec3{
		c.Center[0] + u*h,
		c.Center[1] + v*h,
		c.Center[2],
	}
}

func (c Camera) VisibleKeys(p *Pyramid, level int) []ChunkKey {
	h := c.HalfExtent()
	x0 := clamp01(c.Center[0] - h)
	x1 := clamp01(c.Center[0] + h)
	y0 := clamp01(c.Center[1] - h)
	y1 := clamp01(c.Center[1] + h)
	n := p.ChunksPerAxis(level)
	dim := p.Levels[level].Dims
	ix0, ix1 := chunkRange(x0, x1, dim[0])
	iy0, iy1 := chunkRange(y0, y1, dim[1])
	iz := chunkIndexForAxis(c.Center[2], dim[2])
	ix0 = min(max(ix0, 0), n[0]-1)
	ix1 = min(max(ix1, 0), n[0]-1)
	iy0 = min(max(iy0, 0), n[1]-1)
	iy1 = min(max(iy1, 0), n[1]-1)
	iz = min(max(iz, 0), n[2]-1)

	keys := make([]ChunkKey, 0, (ix1-ix0+1)*(iy1-iy0+1))
	for z := iz; z <= iz; z++ {
		for y := iy0; y <= iy1; y++ {
			for x := ix0; x <= ix1; x++ {
				keys = append(keys, ChunkKey{Level: level, X: x, Y: y, Z: z})
			}
		}
	}
	return keys
}

func chunkRange(p0, p1 float64, dim int) (int, int) {
	a := chunkIndexForAxis(p0, dim)
	b := chunkIndexForAxis(p1, dim)
	if a > b {
		a, b = b, a
	}
	return a, b
}

func chunkIndexForAxis(p float64, dim int) int {
	q := p*float64(dim) - 0.5
	return int(math.Floor(math.Max(0, math.Min(float64(dim-1), q)) / ChunkEdge))
}
