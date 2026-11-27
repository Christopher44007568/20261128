package render

import (
	"math"
	"sync"
)

// ShadowMap is an orthographic depth map for a directional area light.
// Depth is measured along LightDir from a plane placed behind the scene.
type ShadowMap struct {
	Res     int
	Extent  float64
	Origin  V3
	Forward V3
	Right   V3
	Up      V3
	Depth   []float64

	minDepth float64
}

func NewShadowMap(center, lightDir V3, res int, extent float64) *ShadowMap {
	forward := lightDir.Normalize()
	right := forward.Cross(V3{0, 1, 0}).Normalize()
	if right.Length() < 1e-6 {
		right = V3{1, 0, 0}
	}
	up := right.Cross(forward).Normalize()
	origin := center.Sub(forward.Mul(32))
	depth := make([]float64, res*res)
	for i := range depth {
		depth[i] = math.Inf(1)
	}
	return &ShadowMap{
		Res: res, Extent: extent, Origin: origin,
		Forward: forward, Right: right, Up: up,
		Depth: depth, minDepth: math.Inf(1),
	}
}

// Build ray-casts the occluders through every shadow-map texel. The scene
// ground is intentionally excluded: receivers never enter their own map.
func (s *ShadowMap) Build(scene Scene) {
	for y := 0; y < s.Res; y++ {
		for x := 0; x < s.Res; x++ {
			u := (float64(x)+0.5)/float64(s.Res) - 0.5
			v := (float64(y)+0.5)/float64(s.Res) - 0.5
			start := s.Origin.Add(s.Right.Mul(u * s.Extent)).Add(s.Up.Mul(v * s.Extent))
			r := Ray{Origin: start, Dir: s.Forward}
			best := math.Inf(1)
			for _, box := range scene.Boxes {
				if t, _, ok := intersectBox(r, box); ok && t < best {
					best = t
				}
			}
			if !math.IsInf(best, 1) {
				hit := r.At(best)
				d := hit.Sub(s.Origin).Dot(s.Forward)
				s.Depth[y*s.Res+x] = d
				s.minDepth = math.Min(s.minDepth, d)
			}
		}
	}
}

// BuildParallel is the same as Build but distributes scanlines.
func (s *ShadowMap) BuildParallel(scene Scene) {
	workers := 8
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for y := worker; y < s.Res; y += workers {
				for x := 0; x < s.Res; x++ {
					u := (float64(x)+0.5)/float64(s.Res) - 0.5
					v := (float64(y)+0.5)/float64(s.Res) - 0.5
					start := s.Origin.Add(s.Right.Mul(u * s.Extent)).Add(s.Up.Mul(v * s.Extent))
					r := Ray{Origin: start, Dir: s.Forward}
					best := math.Inf(1)
					for _, box := range scene.Boxes {
						if t, _, ok := intersectBox(r, box); ok && t < best {
							best = t
						}
					}
					if !math.IsInf(best, 1) {
						d := r.At(best).Sub(s.Origin).Dot(s.Forward)
						s.Depth[y*s.Res+x] = d
					}
				}
			}
		}(worker)
	}
	wg.Wait()
	for _, d := range s.Depth {
		if !math.IsInf(d, 1) {
			s.minDepth = math.Min(s.minDepth, d)
		}
	}
}

// Project returns normalized shadow-map coordinates and linear light depth.
func (s *ShadowMap) Project(p V3) (u, v, depth float64) {
	q := p.Sub(s.Origin)
	depth = q.Dot(s.Forward)
	if math.Abs(depth) < 1e-12 {
		return -1, -1, depth
	}
	u = q.Dot(s.Right)/s.Extent + 0.5
	v = q.Dot(s.Up)/s.Extent + 0.5
	return u, v, depth
}

func (s *ShadowMap) DepthAt(u, v float64) float64 {
	if u < 0 || u >= 1 || v < 0 || v >= 1 {
		return math.Inf(1)
	}
	x := int(u * float64(s.Res))
	y := int(v * float64(s.Res))
	if x == s.Res {
		x--
	}
	if y == s.Res {
		y--
	}
	return s.Depth[y*s.Res+x]
}

// PenumbraWorld is the projected width of a disk light for a blocker at
// blockerDepth. A blocker approaching the receiver hardens the edge to zero.
func PenumbraWorld(receiverDepth, blockerDepth, lightRadius float64) float64 {
	if blockerDepth <= 1e-6 || receiverDepth <= blockerDepth {
		return 0
	}
	return lightRadius * (receiverDepth - blockerDepth) / blockerDepth
}
