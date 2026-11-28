package icecrack

import "math"

// StressField stores the per-cell tensile stress direction and magnitude.
// Cracks propagate roughly perpendicular to the tension axis, so Angle is the
// preferred crack heading.
type StressField struct {
	N         int
	Angle     []float64 // radians, preferred crack growth direction
	Magnitude []float64 // normalized 0..1 tensile stress
	BaseAngle float64
}

// BuildStress constructs the thermal-contraction stress field. A global tension
// axis (BaseAngle) is perturbed by low-frequency noise, and cells close to the
// shore bend toward the shore normal so cracks terminate at the bank instead of
// running along it.
func BuildStress(lake *Lake, rng *Rng) *StressField {
	n := lake.N
	f := &StressField{
		N:         n,
		Angle:     make([]float64, n*n),
		Magnitude: make([]float64, n*n),
		BaseAngle: rng.Float64() * math.Pi,
	}
	noise := NewValueNoise(float64(n)/7.0, rng.Uint64())
	maxDist := 1
	for _, d := range lake.Dist {
		if d > maxDist {
			maxDist = d
		}
	}

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			k := idx(n, x, y)
			if !lake.Inside[k] {
				continue
			}
			noiseAngle := (noise.At(float64(x), float64(y)) - 0.5) * 1.7
			heading := f.BaseAngle + noiseAngle

			// Gradient of the distance field points away from the shore.
			gx, gy := distGradient(lake, x, y)
			if gx != 0 || gy != 0 {
				// Cracks steer toward the nearest bank, i.e. opposite the gradient.
				shoreNormal := math.Atan2(-gy, -gx)
				blend := 0.5 * math.Exp(-float64(lake.Dist[k])/3.5)
				heading = angleLerp(heading, shoreNormal, blend)
			}
			f.Angle[k] = normalizeAngle(heading)

			depth := float64(lake.Dist[k]) / float64(maxDist)
			noiseMag := 0.75 + 0.5*noise.At(float64(x)+100, float64(y)+100)
			shoreRelief := 1.0 - 0.35*math.Exp(-float64(lake.Dist[k])/3.0)
			f.Magnitude[k] = clamp(noiseMag*shoreRelief*(0.55+0.45*depth), 0, 1)
		}
	}
	return f
}

// distGradient returns the central-difference gradient of the distance field.
func distGradient(lake *Lake, x, y int) (float64, float64) {
	d := func(nx, ny int) float64 {
		k := lake.At(nx, ny)
		if k < 0 || !lake.Inside[k] {
			return -1
		}
		return float64(lake.Dist[k])
	}
	gx := d(x+1, y) - d(x-1, y)
	gy := d(x, y+1) - d(x, y-1)
	return gx, gy
}

func normalizeAngle(a float64) float64 {
	for a < 0 {
		a += 2 * math.Pi
	}
	for a >= 2*math.Pi {
		a -= 2 * math.Pi
	}
	return a
}

// angleLerp interpolates along the shortest angular path.
func angleLerp(a, b, t float64) float64 {
	diff := normalizeAngle(b - a)
	if diff > math.Pi {
		diff -= 2 * math.Pi
	}
	return a + diff*clamp(t, 0, 1)
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
