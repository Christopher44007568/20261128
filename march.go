package main

import "math"

// MarchConfig controls density-adaptive ray marching. StepBudget is the
// maximum number of integration steps for one transmittance query.
type MarchConfig struct {
	StepBudget int
	BaseStep   float64
	MinStep    float64
	MaxStep    float64
	EarlyOut   float64
}

func DefaultMarchConfig() MarchConfig {
	return MarchConfig{
		StepBudget: 96,
		BaseStep:   0.090,
		MinStep:    0.032,
		MaxStep:    0.165,
		EarlyOut:   1e-4,
	}
}

func (config MarchConfig) normalized() MarchConfig {
	if config.StepBudget < 0 {
		config.StepBudget = 0
	}
	if config.BaseStep <= 0 {
		config.BaseStep = 0.09
	}
	if config.MinStep <= 0 {
		config.MinStep = config.BaseStep * 0.2
	}
	if config.MaxStep < config.MinStep {
		config.MaxStep = config.BaseStep * 1.8
	}
	if config.EarlyOut <= 0 || config.EarlyOut >= 1 {
		config.EarlyOut = 1e-4
	}
	return config
}

type TransmittanceResult struct {
	Transmittance  Vec3
	OpticalDepth   Vec3
	Steps          int
	Remaining      float64
	BudgetExceeded bool
}

// RayMarcher integrates heterogeneous media.
type RayMarcher struct {
	Medium Medium
	Config MarchConfig
}

// Transmittance integrates only Density and Extinction. Emission is
// deliberately ignored here so a bright glowing volume cannot shadow itself.
func (marcher RayMarcher) Transmittance(ray Ray, maxDistance float64) TransmittanceResult {
	config := marcher.Config.normalized()
	result := TransmittanceResult{
		Transmittance: Vec3{1, 1, 1},
		Remaining:     math.Max(0, maxDistance),
	}
	if marcher.Medium == nil || maxDistance <= 0 {
		return result
	}

	extinction := marcher.Medium.Extinction().EnsurePositive(1e-6)
	remaining := maxDistance
	travelled := 0.0
	opticalLimit := -math.Log(config.EarlyOut)

	for step := 0; step < config.StepBudget && remaining > 1e-6; step++ {
		position := ray.At(travelled)
		probe := marcher.Medium.Sample(position)
		stepSize := config.MaxStep
		if probe.Density > 1e-5 {
			stepSize = config.BaseStep / (1 + math.Max(probe.Density, 0)*1.8)
			stepSize = clamp(stepSize, config.MinStep, config.MaxStep)
		}
		if stepSize > remaining {
			stepSize = remaining
		}

		middle := ray.At(travelled + stepSize*0.5)
		middleSample := marcher.Medium.Sample(middle)
		density := math.Max(middleSample.Density, 0)
		result.OpticalDepth = result.OpticalDepth.Add(extinction.Scale(density * stepSize))
		result.Steps++

		travelled += stepSize
		remaining -= stepSize

		if result.OpticalDepth.MinComponent() > opticalLimit {
			result.Remaining = remaining
			result.Transmittance = Vec3{}
			return result
		}
	}

	result.Remaining = math.Max(remaining, 0)
	if result.Remaining > 1e-5 {
		result.Transmittance = result.OpticalDepth.Scale(-1).Exp()
		result.BudgetExceeded = result.Transmittance.MaxComponent() > config.EarlyOut
	} else {
		result.Transmittance = result.OpticalDepth.Scale(-1).Exp()
	}
	return result
}

// Shadow is a directional transmittance query toward a light.
func (marcher RayMarcher) Shadow(origin, lightDirection Vec3, maxDistance float64) TransmittanceResult {
	return marcher.Transmittance(NewRay(origin, lightDirection), maxDistance)
}

// HenyeyGreenstein returns a normalized HG phase function. Anisotropy zero
// gives isotropic scattering; positive values favor forward scattering.
func HenyeyGreenstein(cosine, anisotropy float64) float64 {
	cosine = clamp(cosine, -1, 1)
	anisotropy = clamp(anisotropy, -0.94, 0.94)
	denominator := 1 + anisotropy*anisotropy - 2*anisotropy*cosine
	return (1 - anisotropy*anisotropy) /
		(4 * math.Pi * math.Pow(math.Max(denominator, 1e-6), 1.5))
}

// PhaseFor measures scattering between the direction to the light and the
// direction from the volume sample back to the viewer.
func PhaseFor(lightDirection, viewDirection Vec3, anisotropy float64) float64 {
	cosine := lightDirection.Normalize().Dot(viewDirection.Normalize().Scale(-1))
	return HenyeyGreenstein(cosine, anisotropy)
}
