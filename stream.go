package main

import (
	"math"
	"sort"
)

type StreamReport struct {
	Visible int
	Hits    int
	Misses  int
}

func (r StreamReport) HitRate() float64 {
	if r.Visible == 0 {
		return 0
	}
	return float64(r.Hits) / float64(r.Visible)
}

type ChunkStream struct {
	pyramid      *Pyramid
	chunks       map[ChunkKey]*Chunk
	levelCount   [MaxLevel + 1]int
	sessionHits  int
	sessionTotal int
}

func NewChunkStream(p *Pyramid) *ChunkStream {
	s := &ChunkStream{
		pyramid: p,
		chunks:  make(map[ChunkKey]*Chunk),
	}
	s.Load(ChunkKey{Level: MaxLevel})
	return s
}

func (s *ChunkStream) Has(key ChunkKey) bool {
	_, ok := s.chunks[key]
	return ok
}

func (s *ChunkStream) Load(key ChunkKey) bool {
	if _, ok := s.chunks[key]; ok {
		return false
	}
	s.chunks[key] = s.pyramid.ExtractChunk(key)
	s.levelCount[key.Level]++
	return true
}

func (s *ChunkStream) LoadAllLevel(level int) int {
	n := s.pyramid.ChunksPerAxis(level)
	loaded := 0
	for z := 0; z < n[2]; z++ {
		for y := 0; y < n[1]; y++ {
			for x := 0; x < n[0]; x++ {
				if s.Load(ChunkKey{Level: level, X: x, Y: y, Z: z}) {
					loaded++
				}
			}
		}
	}
	return loaded
}

func (s *ChunkStream) RequestView(cam Camera, level int) StreamReport {
	keys := cam.VisibleKeys(s.pyramid, level)
	r := StreamReport{Visible: len(keys)}
	for _, key := range keys {
		if s.Has(key) {
			r.Hits++
		} else {
			r.Misses++
		}
	}
	s.sessionHits += r.Hits
	s.sessionTotal += r.Visible
	return r
}

func (s *ChunkStream) SessionHitRate() float64 {
	if s.sessionTotal == 0 {
		return 0
	}
	return float64(s.sessionHits) / float64(s.sessionTotal)
}

func (s *ChunkStream) Resident(level int) int {
	return s.levelCount[level]
}

func (s *ChunkStream) TotalResident() int {
	total := 0
	for _, n := range s.levelCount {
		total += n
	}
	return total
}

func (s *ChunkStream) LoadNearest(keys []ChunkKey, center Vec3, budget int) int {
	if budget <= 0 {
		return 0
	}
	order := append([]ChunkKey(nil), keys...)
	sort.SliceStable(order, func(i, j int) bool {
		return chunkDistance(order[i], center) < chunkDistance(order[j], center)
	})
	loaded := 0
	for _, key := range order {
		if loaded >= budget {
			break
		}
		if s.Load(key) {
			loaded++
		}
	}
	return loaded
}

func chunkDistance(key ChunkKey, center Vec3) float64 {
	dim := float64(int(BaseDim) >> uint(key.Level))
	cx := (float64(key.X*ChunkEdge+ChunkEdge/2) + 0.5) / dim
	cy := (float64(key.Y*ChunkEdge+ChunkEdge/2) + 0.5) / dim
	dz := 0.0
	if key.Level == 0 {
		cz := (float64(key.Z*ChunkEdge+ChunkEdge/2) + 0.5) / dim
		dz = cz - center[2]
	}
	dx := cx - center[0]
	dy := cy - center[1]
	return dx*dx + dy*dy + dz*dz
}

func (s *ChunkStream) Sample(p Vec3) (float64, int) {
	for i := 0; i < 3; i++ {
		if p[i] < 0 || p[i] > 1 {
			return 0, -1
		}
	}
	v, level, _ := s.sampleLevel(p, 0)
	return v, level
}

func (s *ChunkStream) sampleLevel(p Vec3, level int) (float64, int, float64) {
	if level > MaxLevel {
		return 0, MaxLevel, 1
	}
	key, local := chunkKeyAt(level, p)
	c := s.chunks[key]
	if c == nil {
		return s.sampleLevel(p, level+1)
	}
	value := c.SampleLocal(local)
	if level == MaxLevel {
		return value, level, 0
	}

	w := s.stitchWeight(key, local)
	if w >= 0.999 {
		return value, level, 0
	}
	coarse, coarseLevel, coarseFallback := s.sampleLevel(p, level+1)
	value = mix(coarse, value, w)
	if w < 0.5 {
		return value, coarseLevel, 1 - w + coarseFallback*w
	}
	return value, level, 1 - w
}

func (s *ChunkStream) stitchWeight(key ChunkKey, local [3]float64) float64 {
	const band = 3.0
	n := s.pyramid.ChunksPerAxis(key.Level)
	w := 1.0
	coords := [3]int{key.X, key.Y, key.Z}
	for axis := 0; axis < 3; axis++ {
		lower := key
		lower.X -= boolInt(axis == 0)
		lower.Y -= boolInt(axis == 1)
		lower.Z -= boolInt(axis == 2)
		upper := key
		upper.X += boolInt(axis == 0)
		upper.Y += boolInt(axis == 1)
		upper.Z += boolInt(axis == 2)

		if coords[axis] > 0 && !s.Has(lower) {
			w *= smoothstep(0, band, local[axis])
		}
		if coords[axis] < n[axis]-1 && !s.Has(upper) {
			w *= smoothstep(0, band, float64(ChunkEdge)-local[axis])
		}
	}
	return math.Max(0, math.Min(1, w))
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
