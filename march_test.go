package main

import (
	"math"
	"testing"
)

func TestEmissionDoesNotAttenuate(t *testing.T) {
	medium := &UniformMedium{
		Density:  0,
		Emission: Vec3{80, 40, 20},
	}
	marcher := RayMarcher{Medium: medium, Config: DefaultMarchConfig()}
	result := marcher.Transmittance(NewRay(Vec3{}, Vec3{0, 0, 1}), 8)

	if math.Abs(result.Transmittance.X-1) > 1e-12 ||
		math.Abs(result.Transmittance.Y-1) > 1e-12 ||
		math.Abs(result.Transmittance.Z-1) > 1e-12 {
		t.Fatalf("emission changed transmittance: %+v", result.Transmittance)
	}
}

func TestDensityIncreasesOcclusion(t *testing.T) {
	config := DefaultMarchConfig()
	config.BaseStep = 0.025
	config.MinStep = 0.01
	config.MaxStep = 0.04

	thin := RayMarcher{
		Medium: &UniformMedium{Density: 0.45, ExtinctionRGB: Vec3{1.2, 1.0, 0.8}},
		Config: config,
	}.Transmittance(NewRay(Vec3{}, Vec3{0, 0, 1}), 2)
	thick := RayMarcher{
		Medium: &UniformMedium{Density: 1.35, ExtinctionRGB: Vec3{1.2, 1.0, 0.8}},
		Config: config,
	}.Transmittance(NewRay(Vec3{}, Vec3{0, 0, 1}), 2)

	if thick.Transmittance.X >= thin.Transmittance.X ||
		thick.Transmittance.Y >= thin.Transmittance.Y ||
		thick.Transmittance.Z >= thin.Transmittance.Z {
		t.Fatalf("denser medium is not more occluding: thin=%+v thick=%+v",
			thin.Transmittance, thick.Transmittance)
	}
}

func TestStepBudgetReportsUnsampledRay(t *testing.T) {
	config := MarchConfig{
		StepBudget: 2,
		BaseStep:   0.1,
		MinStep:    0.1,
		MaxStep:    0.1,
		EarlyOut:   1e-5,
	}
	result := RayMarcher{
		Medium: &UniformMedium{Density: 0.5},
		Config: config,
	}.Transmittance(NewRay(Vec3{}, Vec3{0, 0, 1}), 10)

	if !result.BudgetExceeded {
		t.Fatal("expected budget-exceeded result")
	}
	if result.Steps != config.StepBudget {
		t.Fatalf("got %d steps, want %d", result.Steps, config.StepBudget)
	}
	if result.Remaining <= 0 {
		t.Fatalf("expected unsampled distance, got %f", result.Remaining)
	}
}

func TestSufficientBudgetCompletesRay(t *testing.T) {
	result := RayMarcher{
		Medium: &UniformMedium{Density: 0.2},
		Config: DefaultMarchConfig(),
	}.Transmittance(NewRay(Vec3{}, Vec3{0, 0, 1}), 0.8)

	if result.BudgetExceeded {
		t.Fatal("ray with sufficient budget was marked unsampled")
	}
	if result.Remaining > 1e-5 {
		t.Fatalf("unexpected remaining distance: %f", result.Remaining)
	}
}

func TestHenyeyGreenstein(t *testing.T) {
	isotropic := HenyeyGreenstein(0, 0)
	if math.Abs(isotropic-1/(4*math.Pi)) > 1e-12 {
		t.Fatalf("isotropic phase = %f", isotropic)
	}
	forward := HenyeyGreenstein(1, 0.6)
	backward := HenyeyGreenstein(-1, 0.6)
	if forward <= backward {
		t.Fatalf("positive anisotropy should scatter forward: forward=%f backward=%f", forward, backward)
	}
}

func TestShadowSamplingUsesDensity(t *testing.T) {
	medium := &UniformMedium{
		Density:  0.7,
		Emission: Vec3{500, 400, 300},
	}
	marcher := RayMarcher{Medium: medium, Config: DefaultMarchConfig()}
	shadow := marcher.Shadow(Vec3{}, Vec3{0, 1, 0}, 1.5)
	if shadow.Transmittance.MaxComponent() >= 0.999 {
		t.Fatalf("density did not produce shadow: %+v", shadow.Transmittance)
	}
	if shadow.BudgetExceeded {
		t.Fatal("uniform shadow should fit in the default budget")
	}
}

func TestLowBudgetProducesUnsampledMask(t *testing.T) {
	medium := &UniformMedium{Density: 0.4}
	config := MarchConfig{
		StepBudget: 1,
		BaseStep:   0.05,
		MinStep:    0.05,
		MaxStep:    0.05,
		EarlyOut:   1e-5,
	}
	bounds := Bounds{
		Min: Vec3{-0.7, -0.4, -0.7},
		Max: Vec3{0.7, 0.8, 0.7},
	}
	maps := RenderShadowMaps(medium, bounds, Vec3{0, 1, 0}, config, 20, 16, 2.0)
	if maps.Stats.Unsampled == 0 {
		t.Fatal("expected visible unsampled pixels")
	}
}
