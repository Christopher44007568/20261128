package weathering

import (
	"weathering/internal/math32"
	"weathering/internal/noise"
)

func ramp(x, threshold, softness float32) float32 {
	if softness <= 0 {
		if x >= threshold {
			return 1
		}
		return 0
	}
	return math32.Smoothstep(threshold-softness, threshold+softness, x)
}

// wearMask creates broad, irregular worn patches with fine grain breakup.
func (s *Sampler) wearMask(p math32.Vec3) float32 {
	cfg := s.cfg
	broad := noise.Fbm(p, cfg.WearBaseFreq, cfg.WearOctaves, cfg.Seed,
		math32.Vec3{X: 1, Y: 1, Z: 1})
	grain := noise.Value3D(p, cfg.WearBaseFreq*6, cfg.Seed+71)
	signal := broad*0.8 + grain*0.2
	return ramp(signal, cfg.WearThreshold, cfg.WearSoftness)
}

// rainColumn returns smoothly interpolated per-column values from a
// horizontal position. Columns are vertical extrusions, so every height in one
// column shares the same random parameters; the interpolation across column
// borders keeps the result continuous horizontally while world-space hashing
// keeps it independent of the UV layout (and therefore seam-safe).
func (s *Sampler) rainColumn(p math32.Vec3) (h1, h2, h3, fx, fz float32) {
	f := s.cfg.RainColumnFreq
	qX, qZ := p.X*f, p.Z*f
	ix := floorTo(qX)
	iz := floorTo(qZ)
	fx = smoothStep(qX - float32(ix))
	fz = smoothStep(qZ - float32(iz))
	seed := int64(s.cfg.Seed) + 991
	h1 = biHash(ix, iz, fx, fz, seed)
	h2 = biHash(ix, iz, fx, fz, seed+1)
	h3 = biHash(ix, iz, fx, fz, seed+2)
	return h1, h2, h3, fx, fz
}

func biHash(ix, iz int32, fx, fz float32, seed int64) float32 {
	c00 := hash2(float32(ix), float32(iz), seed)
	c10 := hash2(float32(ix+1), float32(iz), seed)
	c01 := hash2(float32(ix), float32(iz+1), seed)
	c11 := hash2(float32(ix+1), float32(iz+1), seed)
	return lerpF(lerpF(c00, c10, fx), lerpF(c01, c11, fx), fz)
}

func smoothStep(t float32) float32 { return t * t * (3 - 2*t) }

func lerpF(a, b, t float32) float32 { return a + (b-a)*t }

func floorTo(x float32) int32 {
	// Manual floor keeps the helper allocation free and stdlib-only.
	i := int32(x)
	if x < float32(i) {
		i--
	}
	return i
}

func hash2(x, z float32, seed int64) float32 {
	xi := int64(x * 100000)
	zi := int64(z * 100000)
	var h uint64 = uint64(xi)*73856093 ^ uint64(zi)*19349663 ^ uint64(seed)*2654435761
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return float32(h&0xffffff) / float32(1<<24)
}

// rainMask builds downward flowing streaks. The lattice is stretched hard
// along Y, and each vertical column gets a random start height and length so
// coverage fades toward the streak's lower end, like water drying.
func (s *Sampler) rainMask(p math32.Vec3, normal math32.Vec3) float32 {
	cfg := s.cfg

	// Horizontal surfaces never receive vertical streaks. |N.y| near 1 means
	// the surface points up or down, where a downward flow cannot attach.
	verticality := 1 - abs(normal.Y)
	if verticality < cfg.RainVertical {
		return 0
	}

	// Streaky texture: fine horizontal detail, very long vertical features.
	streak := noise.Fbm(p, cfg.RainStreakFreq, cfg.RainOctaves, cfg.Seed+31,
		math32.Vec3{X: 7, Y: 0.35, Z: 7})

	h1, h2, h3, _, _ := s.rainColumn(p)
	span := s.heightMax - s.heightMin
	startY := s.heightMin + span*h1
	length := span*(0.25+0.6*h2) + cfg.RainLength*0.25
	endY := startY - length

	// 1 near the start of a streak, 0 at its fading lower tip.
	flow := math32.Clamp01((p.Y - endY) / length)
	flow = flow * flow
	// Per-column wetness weight: some columns stay dry, but the weight ramps
	// smoothly instead of a binary on/off so neighboring columns blend.
	active := math32.Smoothstep(0.35, 0.6, h3)

	signal := streak * (0.35 + 0.65*flow) * (0.15 + 0.85*active)
	return ramp(signal, cfg.RainThreshold, cfg.RainSoftness)
}

// chippingMask turns convex edges into irregular paint loss using the
// interpolated Laplacian convexity plus high frequency breakup.
func (s *Sampler) chippingMask(p math32.Vec3, convexity float32) float32 {
	if convexity <= 0 {
		return 0
	}
	breakup := noise.Value3D(p, s.cfg.ChipNoiseFreq, s.cfg.Seed+17)
	signal := convexity * (0.55 + 0.45*breakup)
	return ramp(signal, s.cfg.ChipThreshold, s.cfg.ChipSoftness)
}

// Sample evaluates all masks given a world position, an interpolated unit
// normal and an interpolated convexity value.
func (s *Sampler) Sample(p, normal math32.Vec3, convexity float32) Masks {
	return Masks{
		Wear:     s.wearMask(p),
		Rain:     s.rainMask(p, normal),
		Chipping: s.chippingMask(p, convexity),
	}
}

func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
