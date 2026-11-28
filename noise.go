package main

import "math"

// hash01 returns a deterministic pseudo-random value in [0,1) for an
// integer lattice point. The same point always yields the same value,
// which keeps lighting continuous when the sun direction changes.
func hash01(ix, iy, iz int) float64 {
	h := uint32(ix)*374761393 + uint32(iy)*668265263 + uint32(iz)*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / 4294967296.0
}

func smooth(t float64) float64 {
	return t * t * t * (t*(t*6.0-15.0) + 10.0)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// valueNoise3D is trilinearly interpolated value noise in [0,1).
func valueNoise3D(x, y, z float64) float64 {
	x0 := math.Floor(x)
	y0 := math.Floor(y)
	z0 := math.Floor(z)
	ix, iy, iz := int(x0), int(y0), int(z0)
	fx, fy, fz := x-x0, y-y0, z-z0
	ux, uy, uz := smooth(fx), smooth(fy), smooth(fz)

	c000 := hash01(ix, iy, iz)
	c100 := hash01(ix+1, iy, iz)
	c010 := hash01(ix, iy+1, iz)
	c110 := hash01(ix+1, iy+1, iz)
	c001 := hash01(ix, iy, iz+1)
	c101 := hash01(ix+1, iy, iz+1)
	c011 := hash01(ix, iy+1, iz+1)
	c111 := hash01(ix+1, iy+1, iz+1)

	x00 := lerp(c000, c100, ux)
	x10 := lerp(c010, c110, ux)
	x01 := lerp(c001, c101, ux)
	x11 := lerp(c011, c111, ux)
	y0v := lerp(x00, x10, uy)
	y1v := lerp(x01, x11, uy)
	return lerp(y0v, y1v, uz)
}

// fbm stacks value-noise octaves. The result is approximately in [0,1].
func fbm(x, y, z float64, octaves int, seed float64) float64 {
	amp, freq, sum, norm := 1.0, 1.0, 0.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise3D(x*freq+seed, y*freq-seed*0.7, z*freq+seed*1.3)
		norm += amp
		amp *= 0.5
		freq *= 2.0
	}
	return sum / norm
}
