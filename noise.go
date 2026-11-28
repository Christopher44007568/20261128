package main

import (
	"math"
	"math/rand"
)

// hash2 mixes the seed with two integer coordinates into a uint64.
// Pure function of its inputs, so results never depend on call order.
func hash2(seed int64, a, b int) uint64 {
	h := uint64(seed)*0x9E3779B97F4A7C15 + uint64(a)*0xC2B2AE3D27D4EB4F + uint64(b)*0x165667B19E3779F9
	h ^= h >> 29
	h *= 0xBF58476D1CE4E5B9
	h ^= h >> 32
	return h
}

// hashNoise returns a deterministic pseudo-random value in [0,1) for a pixel.
func hashNoise(x, y int, seed int64) float64 {
	return float64(hash2(seed, x, y)&0xffff) / 65536.0
}

// brickRNG derives an independent random stream for one brick.
func brickRNG(seed int64, course, idx int) *rand.Rand {
	return rand.New(rand.NewSource(int64(hash2(seed, course, idx))))
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

// valueNoise is bilinearly interpolated value noise over integer lattice
// points, fully determined by the seed.
func valueNoise(seed int64, x, y float64) float64 {
	xi, yi := int(math.Floor(x)), int(math.Floor(y))
	xf, yf := x-float64(xi), y-float64(yi)
	s := func(a, b int) float64 {
		return float64(hash2(seed, a, b)%10000) / 10000.0
	}
	u, v := smooth(xf), smooth(yf)
	return lerp(
		lerp(s(xi, yi), s(xi+1, yi), u),
		lerp(s(xi, yi+1), s(xi+1, yi+1), u),
		v,
	)
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}
