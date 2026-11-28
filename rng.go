package icecrack

import "math"

// Rng is a deterministic splitmix64-based PRNG so regenerating a lake with the
// same seed always produces the identical crack network.
type Rng struct {
	state uint64
}

func NewRng(seed uint64) *Rng {
	return &Rng{state: seed}
}

func (r *Rng) Uint64() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// Float64 returns a pseudo-random number in [0, 1).
func (r *Rng) Float64() float64 {
	return float64(r.Uint64()>>11) / float64(uint64(1)<<53)
}

// Intn returns a pseudo-random integer in [0, n). n must be positive.
func (r *Rng) Intn(n int) int {
	if n <= 0 {
		panic("Intn bound must be positive")
	}
	return int(r.Uint64() % uint64(n))
}

// Range returns a float in [lo, hi).
func (r *Rng) Range(lo, hi float64) float64 {
	return lo + r.Float64()*(hi-lo)
}

// hash2 produces a stable pseudo-random value in [0,1) for integer coordinates.
func hash2(ix, iy int, salt uint64) float64 {
	h := uint64(ix)*0x9e3779b97f4a7c15 ^ uint64(iy)*0xc2b2ae3d27d4eb4f ^ salt
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	h ^= h >> 31
	return float64(h>>11) / float64(uint64(1)<<53)
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// ValueNoise is a seeded, tileable-agnostic 2D value-noise field.
type ValueNoise struct {
	scale float64
	salt  uint64
}

func NewValueNoise(scale float64, salt uint64) *ValueNoise {
	return &ValueNoise{scale: scale, salt: salt}
}

// At evaluates the noise in [0,1) at world coordinates.
func (v *ValueNoise) At(x, y float64) float64 {
	fx, fy := x/v.scale, y/v.scale
	ix, iy := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := smooth(fx-float64(ix)), smooth(fy-float64(iy))
	v00 := hash2(ix, iy, v.salt)
	v10 := hash2(ix+1, iy, v.salt)
	v01 := hash2(ix, iy+1, v.salt)
	v11 := hash2(ix+1, iy+1, v.salt)
	return lerp(lerp(v00, v10, tx), lerp(v01, v11, tx), ty)
}
