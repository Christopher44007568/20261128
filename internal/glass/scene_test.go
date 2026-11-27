package glass

import (
	"math"
	"testing"
)

func TestBeerLambertCumulativeTransmission(t *testing.T) {
	cover := NewRotatedRect(Vec2{X: 0.5, Y: 0.5}, 2, 2, 0)
	scene := Scene{Layers: []Layer{
		{
			Name:       "near",
			Shape:      cover,
			ZNear:      0.10,
			ZFar:       0.20,
			Absorption: RGB{R: 1.0, G: 2.0, B: 3.0},
		},
		{
			Name:       "far",
			Shape:      cover,
			ZNear:      0.50,
			ZFar:       0.60,
			Absorption: RGB{R: 4.0, G: 5.0, B: 6.0},
		},
	}}

	result := scene.Trace(Vec2{X: 0.5, Y: 0.5})
	if len(result.Hits) != 2 {
		t.Fatalf("got %d hits, want 2", len(result.Hits))
	}
	if result.Hits[0].Name != "near" || result.Hits[1].Name != "far" {
		t.Fatalf("hits are not sorted near-to-far: %+v", result.Hits)
	}

	expectedTau := RGB{R: 0.5, G: 0.7, B: 0.9}
	expected := expectedTau.ExpNeg()
	if diff := maxChannelDiff(result.Transmittance, expected); diff > 1e-12 {
		t.Fatalf("cumulative transmittance differs by %.3g: got %+v want %+v", diff, result.Transmittance, expected)
	}
	farthestOnly := RGB{R: math.Exp(-0.4), G: math.Exp(-0.5), B: math.Exp(-0.6)}
	if diff := maxChannelDiff(result.SingleDeepest, farthestOnly); diff > 1e-12 {
		t.Fatalf("farthest-only result differs by %.3g", diff)
	}
}

func TestTraceExcludingRemovesOnlyOneLayer(t *testing.T) {
	demo := NewDemoScene()
	full := demo.Scene.Trace(demo.FilamentPoint)
	without := demo.Scene.TraceExcluding(demo.FilamentPoint, demo.ThinLayer)
	if len(full.Hits) != 3 || len(without.Hits) != 2 {
		t.Fatalf("hit counts got full=%d without=%d, want 3 and 2", len(full.Hits), len(without.Hits))
	}
	if maxChannelDiff(full.Transmittance, without.Transmittance) <= 0.05 {
		t.Fatalf("thin layer has no significant optical effect: %+v vs %+v", full.Transmittance, without.Transmittance)
	}
}

func TestShapesAndRotatedBounds(t *testing.T) {
	rect := NewRotatedRect(Vec2{X: 0.5, Y: 0.5}, 0.2, 0.1, 90)
	if !rect.Contains(Vec2{X: 0.5, Y: 0.65}) {
		t.Fatal("rotated rectangle should contain point along its long rotated axis")
	}
	if rect.Contains(Vec2{X: 0.7, Y: 0.5}) {
		t.Fatal("rotated rectangle should reject point beyond its short axis")
	}
	bounds := rect.Bounds()
	if math.Abs(bounds.Min.X-0.4) > 1e-12 ||
		math.Abs(bounds.Max.X-0.6) > 1e-12 ||
		math.Abs(bounds.Min.Y-0.3) > 1e-12 ||
		math.Abs(bounds.Max.Y-0.7) > 1e-12 {
		t.Fatalf("unexpected rotated bounds: %+v", bounds)
	}

	capsule := Capsule{A: Vec2{X: 0.1, Y: 0.1}, B: Vec2{X: 0.9, Y: 0.9}, Radius: 0.01}
	if !capsule.Contains(Vec2{X: 0.5, Y: 0.5}) {
		t.Fatal("capsule should contain a point on its axis")
	}
	if capsule.Contains(Vec2{X: 0.5, Y: 0.55}) {
		t.Fatal("capsule should reject a point far from its axis")
	}
}

func TestValidateRejectsInvalidLayer(t *testing.T) {
	scene := Scene{Layers: []Layer{{
		Name:       "broken",
		Shape:      NewRotatedRect(Vec2{}, 1, 1, 0),
		ZNear:      0.2,
		ZFar:       0.2,
		Absorption: RGB{},
	}}}
	if err := scene.Validate(); err == nil {
		t.Fatal("expected zero-thickness layer to fail validation")
	}
}
