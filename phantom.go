package main

import "math"

func generatePhantom(size int) *Volume {
	v := newVolume([3]int{size, size, size})
	for z := 0; z < size; z++ {
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				p := Vec3{
					(float64(x) + 0.5) / float64(size),
					(float64(y) + 0.5) / float64(size),
					(float64(z) + 0.5) / float64(size),
				}
				v.Data[v.index(x, y, z)] = float32(phantomDensity(p))
			}
		}
	}
	return v
}

func phantomDensity(p Vec3) float64 {
	dx := (p[0] - 0.50) / 0.365
	dy := (p[1] - 0.49) / 0.425
	dz := (p[2] - 0.50) / 0.455
	r := math.Sqrt(dx*dx + dy*dy + dz*dz)

	grain := 0.5 + 0.5*math.Sin(p[0]*93.7+p[1]*51.3+p[2]*77.1)*
		math.Sin(p[0]*31.1-p[1]*67.9+p[2]*23.3)
	d := 0.018 + 0.010*grain
	if r > 1.075 {
		return clamp01(d)
	}

	scalpMask := 1 - smoothstep(1.005, 1.055, r)
	d = mix(d, 0.235+0.025*grain, scalpMask)

	skullMask := (1 - smoothstep(0.965, 1.010, r)) * smoothstep(0.875, 0.910, r)
	skullTexture := 0.84 + 0.045*math.Sin(p[0]*112)*math.Sin(p[1]*97+p[2]*61)
	d = mix(d, skullTexture, skullMask)

	brainMask := 1 - smoothstep(0.835, 0.890, r)
	if brainMask > 0 {
		brain := brainDensity(p, r, grain)
		d = mix(d, brain, brainMask)
	}
	return clamp01(d)
}

func brainDensity(p Vec3, r, grain float64) float64 {
	dx := p[0] - 0.50
	dy := p[1] - 0.49
	dz := p[2] - 0.50

	gyri := math.Sin(dx*74+math.Sin(dy*29)*3.1) *
		math.Sin(dy*61-dz*23+math.Sin(dx*21)*2.2)
	d := 0.335 + 0.026*gyri + 0.008*grain
	d += 0.055 * smoothstep(0.68, 0.84, r)

	ventricle := func(cx, cy, cz, rx, ry, rz float64) float64 {
		qx := (p[0] - cx) / rx
		qy := (p[1] - cy) / ry
		qz := (p[2] - cz) / rz
		q := math.Sqrt(qx*qx + qy*qy + qz*qz)
		return 1 - smoothstep(0.72, 1.05, q)
	}
	leftVent := ventricle(0.465, 0.505, 0.515, 0.038, 0.105, 0.105)
	rightVent := ventricle(0.535, 0.505, 0.515, 0.034, 0.092, 0.100)
	d = mix(d, 0.090, leftVent)
	d = mix(d, 0.100, rightVent)

	falx := (1 - smoothstep(0.0020, 0.0055, math.Abs(dx))) *
		(1 - smoothstep(0.00, 0.20, math.Abs(dy)))
	d = mix(d, 0.585, 0.70*falx)

	lesionQ := math.Sqrt(
		math.Pow((p[0]-0.607)/0.052, 2) +
			math.Pow((p[1]-0.474)/0.046, 2) +
			math.Pow((p[2]-0.492)/0.050, 2))
	lesion := 1 - smoothstep(0.84, 1.06, lesionQ)
	ring := 1 - smoothstep(0.24, 0.58, math.Abs(lesionQ-0.83))
	d = mix(d, 0.275, lesion)
	d = mix(d, 0.735, 0.88*ring)

	calc := math.Exp(-(math.Pow((p[0]-0.599)/0.014, 2) +
		math.Pow((p[1]-0.489)/0.012, 2) +
		math.Pow((p[2]-0.497)/0.013, 2)))
	d = mix(d, 0.94, 0.82*calc)

	sinus := math.Exp(-(math.Pow((p[0]-0.408)/0.035, 2) +
		math.Pow((p[1]-0.755)/0.062, 2) +
		math.Pow((p[2]-0.515)/0.075, 2)))
	d = mix(d, 0.025, 0.92*sinus)
	return d
}
