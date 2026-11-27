package glass

import (
	"fmt"
	"math"
	"sort"
)

// Bounds is an axis-aligned rectangle in the shadow plane.
type Bounds struct {
	Min Vec2
	Max Vec2
}

// Shape is a two-dimensional footprint extruded along the ray direction.
type Shape interface {
	Contains(Vec2) bool
	Bounds() Bounds
}

// RotatedRect is a rectangle centered at Center and rotated by AngleDegrees.
type RotatedRect struct {
	Center       Vec2
	HalfWidth    float64
	HalfHeight   float64
	AngleDegrees float64
	cos          float64
	sin          float64
}

func NewRotatedRect(center Vec2, halfWidth, halfHeight, angleDegrees float64) RotatedRect {
	radians := angleDegrees * math.Pi / 180
	return RotatedRect{
		Center:       center,
		HalfWidth:    halfWidth,
		HalfHeight:   halfHeight,
		AngleDegrees: angleDegrees,
		cos:          math.Cos(radians),
		sin:          math.Sin(radians),
	}
}

func (r RotatedRect) Contains(p Vec2) bool {
	d := subVec2(p, r.Center)
	localX := d.X*r.cos + d.Y*r.sin
	localY := -d.X*r.sin + d.Y*r.cos
	return math.Abs(localX) <= r.HalfWidth && math.Abs(localY) <= r.HalfHeight
}

func (r RotatedRect) Bounds() Bounds {
	extentX := math.Abs(r.HalfWidth*r.cos) + math.Abs(r.HalfHeight*r.sin)
	extentY := math.Abs(r.HalfWidth*r.sin) + math.Abs(r.HalfHeight*r.cos)
	return Bounds{
		Min: Vec2{X: r.Center.X - extentX, Y: r.Center.Y - extentY},
		Max: Vec2{X: r.Center.X + extentX, Y: r.Center.Y + extentY},
	}
}

// Capsule is a line segment with radius. It is useful for hairline geometry
// because it has a well-defined distance and a tiny but non-zero footprint.
type Capsule struct {
	A      Vec2
	B      Vec2
	Radius float64
}

func (c Capsule) Contains(p Vec2) bool {
	ab := subVec2(c.B, c.A)
	ap := subVec2(p, c.A)
	lengthSquared := dotVec2(ab, ab)
	t := 0.0
	if lengthSquared > 0 {
		t = clamp01(dotVec2(ap, ab) / lengthSquared)
	}
	closest := addVec2(c.A, Vec2{X: ab.X * t, Y: ab.Y * t})
	d := subVec2(p, closest)
	return dotVec2(d, d) <= c.Radius*c.Radius
}

func (c Capsule) Bounds() Bounds {
	return Bounds{
		Min: Vec2{X: math.Min(c.A.X, c.B.X) - c.Radius, Y: math.Min(c.A.Y, c.B.Y) - c.Radius},
		Max: Vec2{X: math.Max(c.A.X, c.B.X) + c.Radius, Y: math.Max(c.A.Y, c.B.Y) + c.Radius},
	}
}

// Layer is a glass slab with a two-dimensional footprint. ZNear and ZFar are
// distances along the view ray; the path length through the slab is their
// absolute difference.
type Layer struct {
	Name       string
	Shape      Shape
	ZNear      float64
	ZFar       float64
	Absorption RGB
	Thin       bool
}

func (l Layer) Thickness() float64 {
	return math.Abs(l.ZFar - l.ZNear)
}

// Scene contains all glass layers. Layer order in the slice is irrelevant;
// traces order hits by depth.
type Scene struct {
	Layers []Layer
}

// Hit describes one layer crossed by a ray.
type Hit struct {
	LayerIndex    int
	Name          string
	ZNear         float64
	ZFar          float64
	Thickness     float64
	OpticalDepth  RGB
	Transmittance RGB
}

// TraceResult is the complete cumulative result at one point. SingleDeepest
// models the incorrect z-buffer approach that keeps only the farthest hit.
type TraceResult struct {
	Transmittance RGB
	OpticalDepth  RGB
	SingleDeepest RGB
	Hits          []Hit
}

type stackedSample struct {
	transmittance        RGB
	opticalDepth         RGB
	count                int
	deepestTransmittance RGB
	deepestDepth         float64
	deepestFar           float64
	nearDepth            float64
	farDepth             float64
	layerMask            uint64
}

// Trace returns cumulative transmission and the full depth-sorted hit stack at
// p. It is intended for validation and diagnostics; the image renderer uses a
// no-allocation sampling path.
func (s *Scene) Trace(p Vec2) TraceResult {
	return s.traceAt(p, -1)
}

// TraceExcluding is like Trace but ignores one layer. It is used by the
// thin-filament visibility check.
func (s *Scene) TraceExcluding(p Vec2, excluded int) TraceResult {
	return s.traceAt(p, excluded)
}

func (s *Scene) traceAt(p Vec2, excluded int) TraceResult {
	sm := s.sampleAt(p, excluded)
	hits := make([]Hit, 0, sm.count)
	for i := range s.Layers {
		if i == excluded {
			continue
		}
		layer := s.Layers[i]
		if layer.Thickness() <= 0 || !layer.Shape.Contains(p) {
			continue
		}
		opticalDepth := layer.Absorption.Scale(layer.Thickness())
		hits = append(hits, Hit{
			LayerIndex:    i,
			Name:          layer.Name,
			ZNear:         math.Min(layer.ZNear, layer.ZFar),
			ZFar:          math.Max(layer.ZNear, layer.ZFar),
			Thickness:     layer.Thickness(),
			OpticalDepth:  opticalDepth,
			Transmittance: opticalDepth.ExpNeg(),
		})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].ZNear == hits[j].ZNear {
			return hits[i].ZFar < hits[j].ZFar
		}
		return hits[i].ZNear < hits[j].ZNear
	})
	return TraceResult{
		Transmittance: sm.transmittance,
		OpticalDepth:  sm.opticalDepth,
		SingleDeepest: sm.deepestTransmittance,
		Hits:          hits,
	}
}

func (s *Scene) sampleAt(p Vec2, excluded int) stackedSample {
	sm := stackedSample{
		transmittance:        RGB{R: 1, G: 1, B: 1},
		deepestTransmittance: RGB{R: 1, G: 1, B: 1},
		nearDepth:            math.Inf(1),
		farDepth:             math.Inf(-1),
	}
	for i := range s.Layers {
		if i == excluded {
			continue
		}
		layer := s.Layers[i]
		thickness := layer.Thickness()
		if thickness <= 0 || !layer.Shape.Contains(p) {
			continue
		}
		near := math.Min(layer.ZNear, layer.ZFar)
		far := math.Max(layer.ZNear, layer.ZFar)
		opticalDepth := layer.Absorption.Scale(thickness)
		sm.opticalDepth = sm.opticalDepth.Add(opticalDepth)
		sm.count++
		sm.nearDepth = math.Min(sm.nearDepth, near)
		sm.farDepth = math.Max(sm.farDepth, far)
		if i < 64 {
			sm.layerMask |= uint64(1) << uint(i)
		}
		if sm.count == 1 || near > sm.deepestDepth || (near == sm.deepestDepth && far > sm.deepestFar) {
			sm.deepestDepth = near
			sm.deepestFar = far
			sm.deepestTransmittance = opticalDepth.ExpNeg()
		}
	}
	sm.transmittance = sm.opticalDepth.ExpNeg()
	return sm
}

// Validate checks scene invariants early so malformed layers fail loudly.
func (s *Scene) Validate() error {
	if len(s.Layers) == 0 {
		return fmt.Errorf("scene has no layers")
	}
	for i, layer := range s.Layers {
		if layer.Shape == nil {
			return fmt.Errorf("layer %d (%q) has no shape", i, layer.Name)
		}
		if !isFinite(layer.ZNear) || !isFinite(layer.ZFar) {
			return fmt.Errorf("layer %d (%q) has a non-finite depth", i, layer.Name)
		}
		if layer.Thickness() <= 0 {
			return fmt.Errorf("layer %d (%q) has zero thickness", i, layer.Name)
		}
		for channel, value := range [3]float64{layer.Absorption.R, layer.Absorption.G, layer.Absorption.B} {
			if !isFinite(value) || value < 0 {
				return fmt.Errorf("layer %d (%q) channel %d has invalid absorption %v", i, layer.Name, channel, value)
			}
		}
	}
	return nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
