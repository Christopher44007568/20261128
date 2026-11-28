package main

import "math"

// Sample separates extinction-driving density from emitted radiance.
type Sample struct {
	Density  float64
	Emission Vec3
}

// Medium is a participating medium. Transmittance only consumes Density;
// Emission is radiance and must never attenuate a shadow ray.
type Medium interface {
	Sample(point Vec3) Sample
	Extinction() Vec3
}

// UniformMedium is useful for tests and simple analytic validation.
type UniformMedium struct {
	Density       float64
	Emission      Vec3
	ExtinctionRGB Vec3
}

func (medium *UniformMedium) Sample(point Vec3) Sample {
	return Sample{Density: medium.Density, Emission: medium.Emission}
}

func (medium *UniformMedium) Extinction() Vec3 {
	if medium.ExtinctionRGB.Length() < 1e-12 {
		return Vec3{1, 1, 1}
	}
	return medium.ExtinctionRGB
}

type smokeBlob struct {
	Center Vec3
	Radius Vec3
	Weight float64
}

var defaultSmokeBlobs = []smokeBlob{
	{Center: Vec3{-0.08, 1.20, 0.03}, Radius: Vec3{1.24, 0.72, 1.16}, Weight: 0.70},
	{Center: Vec3{-0.18, 1.50, 0.02}, Radius: Vec3{1.08, 0.92, 0.94}, Weight: 1.02},
	{Center: Vec3{0.34, 1.97, 0.12}, Radius: Vec3{0.84, 1.03, 0.82}, Weight: 0.88},
	{Center: Vec3{-0.43, 2.42, -0.17}, Radius: Vec3{0.91, 1.18, 0.84}, Weight: 0.74},
	{Center: Vec3{0.24, 3.15, 0.15}, Radius: Vec3{0.73, 1.04, 0.72}, Weight: 0.50},
	{Center: Vec3{-0.08, 3.78, 0.02}, Radius: Vec3{0.55, 0.82, 0.57}, Weight: 0.28},
	{Center: Vec3{0.98, 1.72, 0.18}, Radius: Vec3{0.56, 0.74, 0.53}, Weight: 0.38},
	{Center: Vec3{-1.00, 2.08, 0.08}, Radius: Vec3{0.58, 0.81, 0.55}, Weight: 0.33},
	{Center: Vec3{0.98, 2.62, -0.16}, Radius: Vec3{0.43, 0.66, 0.44}, Weight: 0.22},
	{Center: Vec3{-0.73, 3.20, -0.20}, Radius: Vec3{0.42, 0.62, 0.40}, Weight: 0.18},
}

// ProceduralSmoke is a deterministic, noise-modulated smoke plume.
type ProceduralSmoke struct {
	Bounds          Bounds
	Seed            uint32
	ExtinctionTint  Vec3
	DensityGain     float64
	EmissionGain    float64
	lightDirection  Vec3
	emissionCenter  Vec3
	emissionCool    Vec3
	emissionRadius  Vec3
	coolRadius      Vec3
	coolEmissionRGB Vec3
}

func NewDefaultSmoke(seed uint32) *ProceduralSmoke {
	return &ProceduralSmoke{
		Bounds: Bounds{
			Min: Vec3{-2.60, 0.18, -2.55},
			Max: Vec3{2.55, 4.55, 2.50},
		},
		Seed:            seed,
		ExtinctionTint:  Vec3{1.72, 1.08, 0.46},
		DensityGain:     1.32,
		EmissionGain:    1.0,
		lightDirection:  Vec3{-0.45, 0.72, -0.35}.Normalize(),
		emissionCenter:  Vec3{-0.04, 1.36, 0.02},
		emissionCool:    Vec3{0.18, 2.76, 0.05},
		emissionRadius:  Vec3{0.62, 0.74, 0.62},
		coolRadius:      Vec3{0.78, 1.10, 0.75},
		coolEmissionRGB: Vec3{0.20, 1.65, 2.30},
	}
}

func (smoke *ProceduralSmoke) Extinction() Vec3 {
	return smoke.ExtinctionTint
}

func (smoke *ProceduralSmoke) Sample(point Vec3) Sample {
	if !smoke.Bounds.Contains(point) {
		return Sample{}
	}

	baseDensity := 0.0
	for idx := range defaultSmokeBlobs {
		blob := defaultSmokeBlobs[idx]
		baseDensity += blob.Weight * ellipsoidFalloff(point, blob.Center, blob.Radius)
	}

	warped := point.Add(Vec3{
		X: 0.13 * math.Sin(point.Y*1.63+float64(smoke.Seed%17)),
		Y: 0.08 * math.Sin(point.Z*2.21),
		Z: 0.12 * math.Sin(point.X*1.37),
	})
	noisePoint := Vec3{
		X: warped.X*3.15 + float64(smoke.Seed%31)*0.017,
		Y: warped.Y * 2.70,
		Z: warped.Z*3.15 + float64(smoke.Seed%23)*0.019,
	}
	noise := fractalNoise(noisePoint, 4, smoke.Seed)
	fine := latticeNoise(noisePoint.Scale(2.6), smoke.Seed+7919)
	density := (baseDensity*(0.04+1.72*noise+0.20*fine) - 0.105) * smoke.DensityGain
	density = clamp(density, 0, 3.1)

	warm := ellipsoidFalloff(point, smoke.emissionCenter, smoke.emissionRadius)
	cool := ellipsoidFalloff(point, smoke.emissionCool, smoke.coolRadius)
	emissionTexture := 0.12 + 1.42*noise + 0.18*fine
	emission := Vec3{5.6, 1.45, 0.22}.Scale(warm * 0.95 * emissionTexture)
	emission = emission.Add(smoke.coolEmissionRGB.Scale(cool * 0.55 * emissionTexture))
	if density < 1e-4 {
		emission = emission.Scale(0.15)
	}

	return Sample{
		Density:  density,
		Emission: emission.Scale(smoke.EmissionGain),
	}
}

func ellipsoidFalloff(point, center, radius Vec3) float64 {
	dx := (point.X - center.X) / radius.X
	dy := (point.Y - center.Y) / radius.Y
	dz := (point.Z - center.Z) / radius.Z
	return math.Exp(-2.25 * (dx*dx + dy*dy + dz*dz))
}

func fractalNoise(point Vec3, octaves int, seed uint32) float64 {
	value := 0.0
	normalizer := 0.0
	amplitude := 1.0
	frequency := 1.0
	for octave := 0; octave < octaves; octave++ {
		offset := float64(octave) * 19.17
		scaled := Vec3{
			X: point.X*frequency + offset,
			Y: point.Y*frequency - offset*0.63,
			Z: point.Z*frequency + offset*0.41,
		}
		value += amplitude * latticeNoise(scaled, seed+uint32(octave)*101)
		normalizer += amplitude
		amplitude *= 0.52
		frequency *= 2.07
	}
	return value / normalizer
}

func latticeNoise(point Vec3, seed uint32) float64 {
	x0 := int(math.Floor(point.X))
	y0 := int(math.Floor(point.Y))
	z0 := int(math.Floor(point.Z))
	fx := smoothstep(0, 1, point.X-float64(x0))
	fy := smoothstep(0, 1, point.Y-float64(y0))
	fz := smoothstep(0, 1, point.Z-float64(z0))

	c000 := latticeValue(x0, y0, z0, seed)
	c100 := latticeValue(x0+1, y0, z0, seed)
	c010 := latticeValue(x0, y0+1, z0, seed)
	c110 := latticeValue(x0+1, y0+1, z0, seed)
	c001 := latticeValue(x0, y0, z0+1, seed)
	c101 := latticeValue(x0+1, y0, z0+1, seed)
	c011 := latticeValue(x0, y0+1, z0+1, seed)
	c111 := latticeValue(x0+1, y0+1, z0+1, seed)

	x00 := mix(c000, c100, fx)
	x10 := mix(c010, c110, fx)
	x01 := mix(c001, c101, fx)
	x11 := mix(c011, c111, fx)
	y0Value := mix(x00, x10, fy)
	y1Value := mix(x01, x11, fy)
	return mix(y0Value, y1Value, fz)
}

func latticeValue(x, y, z int, seed uint32) float64 {
	hash := uint32(x)*0x8da6b343 ^ uint32(y)*0xd8163841 ^ uint32(z)*0xcb1ab31f ^ seed*0x9e3779b9
	hash ^= hash >> 16
	hash *= 0x7feb352d
	hash ^= hash >> 15
	hash *= 0x846ca68b
	hash ^= hash >> 16
	return float64(hash&0x00ffffff) / float64(0x01000000)
}

func mix(start, end, amount float64) float64 {
	return start + (end-start)*amount
}
