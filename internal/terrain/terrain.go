// Package terrain provides a deterministic procedural heightfield with
// slope and water queries used by the vegetation scatterer.
package terrain

import (
	"math"
)

// Terrain is a continuous heightfield. Heights are in world units; the
// water level separates lakes from land.
type Terrain struct {
	Seed       int64
	WaterLevel float64
	// amplitude of the base relief and the ridge that creates steep slopes
	Amplitude float64
	RidgeAmp  float64
}

// New builds a terrain with sane defaults.
func New(seed int64) *Terrain {
	return &Terrain{
		Seed:       seed,
		WaterLevel: 6.0,
		Amplitude:  26.0,
		RidgeAmp:   22.0,
	}
}

// hash is a deterministic 2D integer lattice hash -> [0,1).
func (t *Terrain) hash(ix, iy int64) float64 {
	h := uint64(t.Seed)*0x9E3779B97F4A7C15 ^ uint64(ix)*0xBF58476D1CE4E5B9 ^ uint64(iy)*0x94D049BB133111EB
	h ^= h >> 30
	h *= 0xBF58476D1CE4E5B9
	h ^= h >> 27
	h *= 0x94D049BB133111EB
	h ^= h >> 31
	return float64(h>>11) / float64(1<<53)
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

// valueNoise returns one octave of value noise at world scale freq.
func (t *Terrain) valueNoise(x, y, freq float64) float64 {
	fx, fy := x*freq, y*freq
	ix, iy := int64(math.Floor(fx)), int64(math.Floor(fy))
	tx, ty := smooth(fx-float64(ix)), smooth(fy-float64(iy))
	v00 := t.hash(ix, iy)
	v10 := t.hash(ix+1, iy)
	v01 := t.hash(ix, iy+1)
	v11 := t.hash(ix+1, iy+1)
	a := v00 + (v10-v00)*tx
	b := v01 + (v11-v01)*tx
	return a + (b-a)*ty // [0,1)
}

// Height returns the terrain height at world position (x, y).
func (t *Terrain) Height(x, y float64) float64 {
	// three octaves of rolling relief
	h := t.valueNoise(x, y, 0.006) * 0.6
	h += t.valueNoise(x, y, 0.018) * 0.3
	h += t.valueNoise(x, y, 0.055) * 0.1
	base := h * t.Amplitude
	// zero-mean ridged octaves carve steep ridges and valleys so slope
	// handling matters, without lifting the whole terrain above the water
	r := t.valueNoise(x+913.7, y-411.2, 0.004)
	ridge := (1 - 2*math.Abs(2*r-1)) * t.RidgeAmp
	r2 := t.valueNoise(x-277.1, y+668.4, 0.013)
	ridge += (1 - 2*math.Abs(2*r2-1)) * t.RidgeAmp * 0.45
	return base + ridge
}

// Noise01 exposes a single noise octave in [0,1) for density masks.
func (t *Terrain) Noise01(x, y, freq float64) float64 {
	return t.valueNoise(x, y, freq)
}

// Slope returns the local slope as a rise/run ratio (0 = flat, 1 = 45deg).
func (t *Terrain) Slope(x, y float64) float64 {
	const eps = 1.5
	dx := (t.Height(x+eps, y) - t.Height(x-eps, y)) / (2 * eps)
	dy := (t.Height(x, y+eps) - t.Height(x, y-eps)) / (2 * eps)
	return math.Hypot(dx, dy)
}

// IsWater reports whether the point lies below the water level.
func (t *Terrain) IsWater(x, y float64) bool {
	return t.Height(x, y) < t.WaterLevel
}
