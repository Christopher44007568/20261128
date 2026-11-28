package main

import (
	"math"
	"testing"
)

func TestUniformAnalyticalTransmittance(t *testing.T) {
	density := 0.22
	field := UniformVolume{Density: density}
	tf := TwoLayerTF{}
	sigma := tf.Eval(density).Sigma
	ray := Ray{Orig: Vec3{-2, 0.5, 0.5}, Dir: Vec3{1, 0, 0}}
	tNear, tFar, hit := ray.IntersectUnitCube()
	if !hit {
		t.Fatal("axis ray must hit the unit cube")
	}
	want := math.Exp(-sigma * (tFar - tNear))
	for _, dt := range []float64{0.5, 0.125, 0.03125, 0.0078125} {
		got := marchSampler(field, tf, ray, dt, AlphaCorrected)
		if math.Abs((1-got.A)-want) > 1e-12 {
			t.Fatalf("dt=%v transmittance=%v want %v", dt, 1-got.A, want)
		}
	}
}

func TestNaiveAlphaDependsOnStep(t *testing.T) {
	field := UniformVolume{Density: 0.15}
	tf := TwoLayerTF{}
	ray := Ray{Orig: Vec3{-2, 0.5, 0.5}, Dir: Vec3{1, 0, 0}}
	coarse := marchSampler(field, tf, ray, 0.25, AlphaNaive).A
	fine := marchSampler(field, tf, ray, 0.015625, AlphaNaive).A
	if math.Abs(coarse-fine) < 1e-3 {
		t.Fatalf("naive integration was expected to drift with step size, got %v vs %v", coarse, fine)
	}
}

func TestTrilinearSamplerCorners(t *testing.T) {
	vol := NewSyntheticVolume(4)
	if d := vol.Sample(Vec3{-1, 0.5, 0.5}); d != 0 {
		t.Fatalf("outside sample must be empty, got %v", d)
	}
	if d := vol.Sample(Vec3{0.5, 0.5, 0.5}); d < 0 || d > 1 {
		t.Fatalf("center density out of range: %v", d)
	}
}

func TestTransferFunctionLayers(t *testing.T) {
	tf := TwoLayerTF{}
	if s := tf.Eval(0.0).Sigma; s != 0 {
		t.Fatalf("empty density must have zero extinction, got %v", s)
	}
	smoke := tf.Eval(0.2)
	core := tf.Eval(0.85)
	if core.Sigma <= smoke.Sigma {
		t.Fatalf("dense region sigma=%v should exceed smoke sigma=%v", core.Sigma, smoke.Sigma)
	}
}
