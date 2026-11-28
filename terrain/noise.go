package terrain

import "math"

// hash2 is a small integer hash. It avoids math/rand's process-wide state and
// makes the height field identical across platforms and runs.
func hash2(seed uint64, x, y int) uint64 {
	h := seed ^ 0x9e3779b97f4a7c15
	h ^= uint64(int64(x)) * 0xd6e8feb86659fd93
	h ^= uint64(int64(y)) * 0xa0761d6478bd642f
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return h
}

func hashUnit(seed uint64, x, y int) float64 {
	return float64(hash2(seed, x, y)>>11) * (1.0 / (1 << 53))
}

func smooth5(t float64) float64 {
	return t * t * t * (t*(t*6-15) + 10)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

// valueNoise returns smooth value noise in [0,1].
func valueNoise(seed uint64, x, y float64) float64 {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := smooth5(x-math.Floor(x)), smooth5(y-math.Floor(y))
	a := hashUnit(seed, x0, y0)
	b := hashUnit(seed, x0+1, y0)
	c := hashUnit(seed, x0, y0+1)
	d := hashUnit(seed, x0+1, y0+1)
	return lerp(lerp(a, b, fx), lerp(c, d, fx), fy)
}

func fbm(seed uint64, x, y float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for octave := 0; octave < octaves; octave++ {
		salt := seed + uint64(octave+1)*0x9e3779b97f4a7c15
		sum += amp * valueNoise(salt, x, y)
		norm += amp
		x = x*2.03 + 17.17
		y = y*2.01 - 9.31
		amp *= 0.5
	}
	return sum / norm
}

// GenerateMountains creates a seeded fBm height field in [0,1]. Domain warping
// bends ridges away from a grid, while the ridged term produces mountain crests.
func GenerateMountains(width, height int, seed uint64) []float64 {
	heights := make([]float64, width*height)
	offsetX := hashUnit(seed, 0x51ed, 0x270b) * 4096
	offsetY := hashUnit(seed, 0x6a09, 0x1f3d) * 4096
	centerX := (0.28 + 0.44*hashUnit(seed, 0x3c6e, 0x7f4a)) * float64(width)
	centerY := (0.30 + 0.40*hashUnit(seed, 0x2b7f, 0x51a3)) * float64(height)
	sigmaX, sigmaY := float64(width)*0.27, float64(height)*0.30
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			nx, ny := float64(x)+offsetX, float64(y)+offsetY
			warpX := (fbm(seed^0x68e3, nx*0.006, ny*0.006, 3) - 0.5) * 24
			warpY := (fbm(seed^0xb529, nx*0.006, ny*0.006, 3) - 0.5) * 24
			base := fbm(seed, (nx+warpX)*0.0052, (ny+warpY)*0.0052, 5)
			ridge := 1 - math.Abs(2*fbm(seed^0x1c69, nx*0.0038, ny*0.0038, 4)-1)
			detail := fbm(seed^0xd1b5, nx*0.028, ny*0.028, 3)
			v := 0.54*base + 0.32*ridge*ridge + 0.07*detail
			dx := (float64(x) - centerX) / sigmaX
			dy := (float64(y) - centerY) / sigmaY
			v += 0.30 * math.Exp(-(dx*dx + dy*dy))
			v = math.Pow(clamp01(v), 1.30)
			heights[y*width+x] = clamp01(v)
		}
	}
	return heights
}

// routingSurface adds a smooth, deterministic micro-relief only for flow
// direction selection. It breaks D8's long straight runs without changing the
// rendered mountains or sharing drainage state between seeds.
func routingSurface(raw []float64, width, height int, seed uint64) []float64 {
	routed := make([]float64, len(raw))
	salt := seed ^ 0x94d049bb133111eb
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			jitter := (valueNoise(salt, float64(x)*0.075, float64(y)*0.075) - 0.5) * 0.0024
			routed[y*width+x] = raw[y*width+x] + jitter
		}
	}
	return routed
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
