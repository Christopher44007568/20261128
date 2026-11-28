// Package weathering evaluates the three world-space aging masks:
// generic surface wear, gravity directed rain streaks, and curvature driven
// edge chipping. Every mask is a pure function of world position plus an
// interpolated surface normal/curvature, so values match across UV seams.
package weathering

import (
	"sort"

	"weathering/internal/math32"
	"weathering/internal/mesh"
)

// Gravity points straight down in world space. Rain always flows along it.
var Gravity = math32.Vec3{Y: -1}

// Config controls mask appearance. Frequencies are in cells per world unit.
type Config struct {
	Seed float32

	// Generic wear: broad splotches plus fine grain.
	WearBaseFreq  float32
	WearOctaves   int
	WearThreshold float32
	WearSoftness  float32

	// Rain streaks: stretched noise plus a downward flow gradient.
	RainColumnFreq float32
	RainStreakFreq float32
	RainOctaves    int
	RainThreshold  float32
	RainSoftness   float32
	RainLength     float32 // world units over which a streak fades in
	RainVertical   float32 // minimum |N·up| to count as a vertical surface

	// Curvature chipping.
	ChipThreshold float32
	ChipSoftness  float32
	ChipNoiseFreq float32
}

// DefaultConfig returns tuned values for a cabinet a few units tall.
func DefaultConfig() Config {
	return Config{
		Seed: 1337,

		WearBaseFreq:  1.6,
		WearOctaves:   4,
		WearThreshold: 0.52,
		WearSoftness:  0.12,

		RainColumnFreq: 3.2,
		RainStreakFreq: 0.55,
		RainOctaves:    3,
		RainThreshold:  0.46,
		RainSoftness:   0.1,
		RainLength:     1.4,
		RainVertical:   0.35,

		ChipThreshold: 0.55,
		ChipSoftness:  0.18,
		ChipNoiseFreq: 9.0,
	}
}

// Masks are the three independent aging channels, each in [0,1].
type Masks struct {
	Wear     float32 // broad surface wear
	Rain     float32 // directional vertical streaks (vertical surfaces only)
	Chipping float32 // edge/concavity paint loss from curvature
}

// Total collapses the channels into one coverage value.
func (m Masks) Total() float32 {
	v := m.Wear + m.Rain + m.Chipping
	return math32.Clamp01(v)
}

// Sampler evaluates masks for a fixed mesh and configuration.
type Sampler struct {
	mesh *mesh.Mesh
	cfg  Config

	// convexity in [0,1] per welded position; high on convex edges/corners.
	convexity []float32
	heightMin float32
	heightMax float32
}

// NewSampler precomputes normalized curvature convexity.
func NewSampler(m *mesh.Mesh, cfg Config) *Sampler {
	s := &Sampler{mesh: m, cfg: cfg, convexity: make([]float32, len(m.Positions))}

	// Signed Laplacian curvature is negative on convex features. Convert the
	// magnitude to a robust [0,1] score using the median of nonzero values so
	// the threshold is independent of mesh resolution.
	var mags []float32
	for _, c := range m.Curvature {
		if c < 0 {
			mags = append(mags, -c)
		}
	}
	sort.Slice(mags, func(i, j int) bool { return mags[i] < mags[j] })
	scale := float32(1)
	if n := len(mags); n > 0 {
		scale = mags[n/2]
		if scale < 1e-8 {
			scale = 1
		}
	}
	for i, c := range m.Curvature {
		if c >= 0 {
			continue // only convex edges lose paint
		}
		s.convexity[i] = math32.Clamp01((-c) / scale)
	}
	s.heightMin = m.Min.Y
	s.heightMax = m.Max.Y
	return s
}

// Convexity returns the normalized convex edge score for a welded vertex.
func (s *Sampler) Convexity(vertex int) float32 { return s.convexity[vertex] }
