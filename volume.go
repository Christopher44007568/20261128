package main

import "math"

const (
	BaseDim     = 128
	ChunkEdge   = 16
	ChunkHalo   = 1
	MaxLevel    = 3
	ChunkStride = ChunkEdge + 2*ChunkHalo
)

type Vec3 [3]float64

func (a Vec3) Add(b Vec3) Vec3 {
	return Vec3{a[0] + b[0], a[1] + b[1], a[2] + b[2]}
}

func (a Vec3) Sub(b Vec3) Vec3 {
	return Vec3{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func (a Vec3) Mul(s float64) Vec3 {
	return Vec3{a[0] * s, a[1] * s, a[2] * s}
}

func (a Vec3) Dot(b Vec3) float64 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func (a Vec3) Normalize() Vec3 {
	n := math.Sqrt(a.Dot(a))
	if n < 1e-12 {
		return Vec3{}
	}
	return a.Mul(1 / n)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func mix(a, b, t float64) float64 {
	return a + (b-a)*t
}

func smoothstep(edge0, edge1, x float64) float64 {
	if edge1 <= edge0 {
		if x >= edge1 {
			return 1
		}
		return 0
	}
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

type Volume struct {
	Dims [3]int
	Data []float32
}

func newVolume(dims [3]int) *Volume {
	return &Volume{Dims: dims, Data: make([]float32, dims[0]*dims[1]*dims[2])}
}

func (v *Volume) index(x, y, z int) int {
	return (z*v.Dims[1]+y)*v.Dims[0] + x
}

func (v *Volume) atClamped(x, y, z int) float64 {
	x = min(max(x, 0), v.Dims[0]-1)
	y = min(max(y, 0), v.Dims[1]-1)
	z = min(max(z, 0), v.Dims[2]-1)
	return float64(v.Data[v.index(x, y, z)])
}

type Pyramid struct {
	Levels []*Volume
}

func buildPyramid(base *Volume, levels int) *Pyramid {
	p := &Pyramid{Levels: []*Volume{base}}
	for l := 1; l < levels; l++ {
		prev := p.Levels[l-1]
		dims := [3]int{
			(prev.Dims[0] + 1) / 2,
			(prev.Dims[1] + 1) / 2,
			(prev.Dims[2] + 1) / 2,
		}
		dst := newVolume(dims)
		for z := 0; z < dims[2]; z++ {
			for y := 0; y < dims[1]; y++ {
				for x := 0; x < dims[0]; x++ {
					sum := 0.0
					for dz := 0; dz < 2; dz++ {
						for dy := 0; dy < 2; dy++ {
							for dx := 0; dx < 2; dx++ {
								sum += prev.atClamped(2*x+dx, 2*y+dy, 2*z+dz)
							}
						}
					}
					dst.Data[dst.index(x, y, z)] = float32(sum / 8)
				}
			}
		}
		p.Levels = append(p.Levels, dst)
	}
	return p
}

func (p *Pyramid) ChunksPerAxis(level int) [3]int {
	d := p.Levels[level].Dims
	return [3]int{
		(d[0] + ChunkEdge - 1) / ChunkEdge,
		(d[1] + ChunkEdge - 1) / ChunkEdge,
		(d[2] + ChunkEdge - 1) / ChunkEdge,
	}
}

func (p *Pyramid) ChunkCount(level int) int {
	n := p.ChunksPerAxis(level)
	return n[0] * n[1] * n[2]
}

type ChunkKey struct {
	Level int
	X     int
	Y     int
	Z     int
}

type Chunk struct {
	Key    ChunkKey
	Data   []float32
	Stride int
}

func (p *Pyramid) ExtractChunk(key ChunkKey) *Chunk {
	level := p.Levels[key.Level]
	c := &Chunk{Key: key, Data: make([]float32, ChunkStride*ChunkStride*ChunkStride), Stride: ChunkStride}
	for hz := 0; hz < ChunkStride; hz++ {
		for hy := 0; hy < ChunkStride; hy++ {
			for hx := 0; hx < ChunkStride; hx++ {
				gx := key.X*ChunkEdge + hx - ChunkHalo
				gy := key.Y*ChunkEdge + hy - ChunkHalo
				gz := key.Z*ChunkEdge + hz - ChunkHalo
				i := (hz*ChunkStride+hy)*ChunkStride + hx
				c.Data[i] = float32(level.atClamped(gx, gy, gz))
			}
		}
	}
	return c
}

func chunkKeyAt(level int, p Vec3) (ChunkKey, [3]float64) {
	dim := float64(int(BaseDim) >> uint(level))
	q := [3]float64{p[0]*dim - 0.5, p[1]*dim - 0.5, p[2]*dim - 0.5}
	for i := range q {
		q[i] = math.Max(0, math.Min(dim-1, q[i]))
	}
	key := ChunkKey{Level: level}
	local := [3]float64{}
	coords := [3]*int{&key.X, &key.Y, &key.Z}
	for i := range q {
		*coords[i] = int(math.Floor(q[i] / ChunkEdge))
		local[i] = q[i] - float64(*coords[i]*ChunkEdge)
	}
	return key, local
}

func (c *Chunk) SampleLocal(local [3]float64) float64 {
	x0 := int(math.Floor(local[0]))
	y0 := int(math.Floor(local[1]))
	z0 := int(math.Floor(local[2]))
	fx := local[0] - float64(x0)
	fy := local[1] - float64(y0)
	fz := local[2] - float64(z0)
	get := func(x, y, z int) float64 {
		x = min(max(x+ChunkHalo, 0), ChunkStride-1)
		y = min(max(y+ChunkHalo, 0), ChunkStride-1)
		z = min(max(z+ChunkHalo, 0), ChunkStride-1)
		return float64(c.Data[(z*ChunkStride+y)*ChunkStride+x])
	}
	a := mix(get(x0, y0, z0), get(x0+1, y0, z0), fx)
	b := mix(get(x0, y0+1, z0), get(x0+1, y0+1, z0), fx)
	cc := mix(get(x0, y0, z0+1), get(x0+1, y0, z0+1), fx)
	d := mix(get(x0, y0+1, z0+1), get(x0+1, y0+1, z0+1), fx)
	return mix(mix(a, b, fy), mix(cc, d, fy), fz)
}
