package main

import "math"

// Volume is a scalar density field sampled on a uniform cube grid.
// Voxel (i,j,k) maps to object-space coordinate ((i+0.5)/n, (j+0.5)/n, (k+0.5)/n),
// so the field covers the unit cube [0,1]^3.
type Volume struct {
	N       int
	Density []float64
}

func (v *Volume) idx(i, j, k int) int { return (i*v.N+j)*v.N + k }

// Sample returns trilinearly interpolated density at object-space point p.
// Points outside [0,1]^3 are treated as empty space.
func (v *Volume) Sample(p Vec3) float64 {
	if p.X < 0 || p.Y < 0 || p.Z < 0 || p.X > 1 || p.Y > 1 || p.Z > 1 {
		return 0
	}
	n := float64(v.N)
	fx := Clamp(p.X*n-0.5, 0, float64(v.N)-1.0000001)
	fy := Clamp(p.Y*n-0.5, 0, float64(v.N)-1.0000001)
	fz := Clamp(p.Z*n-0.5, 0, float64(v.N)-1.0000001)
	x0 := int(fx)
	y0 := int(fy)
	z0 := int(fz)
	tx, ty, tz := fx-float64(x0), fy-float64(y0), fz-float64(z0)
	x1, y1, z1 := x0+1, y0+1, z0+1

	get := func(i, j, k int) float64 { return v.Density[v.idx(i, j, k)] }
	c00 := get(x0, y0, z0)*(1-tx) + get(x1, y0, z0)*tx
	c10 := get(x0, y1, z0)*(1-tx) + get(x1, y1, z0)*tx
	c01 := get(x0, y0, z1)*(1-tx) + get(x1, y0, z1)*tx
	c11 := get(x0, y1, z1)*(1-tx) + get(x1, y1, z1)*tx
	c0 := c00*(1-ty) + c10*ty
	c1 := c01*(1-ty) + c11*ty
	return c0*(1-tz) + c1*tz
}

func gauss(x, mu, sigma float64) float64 {
	d := (x - mu) / sigma
	return math.Exp(-0.5 * d * d)
}

// NewSyntheticVolume builds a field combining a broad, faint horizontal smoke
// layer with sharper, denser internal structures (a core sphere, a thin shell
// and a small secondary blob), so a single opacity slider cannot show both well.
func NewSyntheticVolume(n int) *Volume {
	vol := &Volume{N: n, Density: make([]float64, n*n*n)}
	inv := 1.0 / float64(n)
	for i := 0; i < n; i++ {
		x := (float64(i) + 0.5) * inv
		for j := 0; j < n; j++ {
			y := (float64(j) + 0.5) * inv
			for k := 0; k < n; k++ {
				z := (float64(k) + 0.5) * inv
				d := syntheticDensity(x, y, z)
				vol.Density[vol.idx(i, j, k)] = d
			}
		}
	}
	return vol
}

func syntheticDensity(x, y, z float64) float64 {
	// Broad horizontal smoke layer with gentle, deterministic billows.
	smoke := 0.13 * gauss(y, 0.52, 0.22)
	billow := 0.5 + 0.5*math.Sin(7*x+1.7)*math.Cos(6*z-0.4)
	smoke *= 0.75 + 0.5*billow

	// Dense core sphere embedded inside the layer.
	r1 := math.Sqrt((x-0.5)*(x-0.5) + (y-0.5)*(y-0.5) + (z-0.5)*(z-0.5))
	core := 0.62 * gauss(r1, 0, 0.11)

	// Thin, ring-like shell surrounding the core.
	shell := 0.4 * math.Exp(-math.Pow((r1-0.26)/0.028, 2))

	// Smaller secondary dense blob offset from the core.
	dx, dy, dz := x-0.68, y-0.38, z-0.34
	r2 := math.Sqrt(dx*dx + dy*dy + dz*dz)
	blob := 0.5 * gauss(r2, 0, 0.07)

	return Clamp(smoke+core+shell+blob, 0, 1)
}
