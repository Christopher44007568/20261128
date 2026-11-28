package main

import (
	"math"
	"testing"
)

func simpsonDensity(layer FogLayer, r Ray, t0, t1 float64) float64 {
	const n = 20000
	if n%2 != 0 {
		panic("n must be even")
	}
	h := (t1 - t0) / float64(n)
	total := layer.densityAt(r.At(t0).Y) + layer.densityAt(r.At(t1).Y)
	for i := 1; i < n; i++ {
		y := r.At(t0 + float64(i)*h).Y
		weight := 4.0
		if i%2 == 0 {
			weight = 2.0
		}
		total += weight * layer.densityAt(y)
	}
	return total * h / 3
}

func TestHeightFogOpticalDepthMatchesNumericalIntegral(t *testing.T) {
	layer := FogLayer{Density: 0.23, ScaleHeight: 1.45, BaseY: 0}
	rays := []Ray{
		{Origin: Vec3{Y: 0.35}, Dir: Vec3{X: 1}},
		{Origin: Vec3{Y: 2.0}, Dir: Vec3{X: 0.9, Y: 0.3, Z: 0.25}.Normalized()},
		{Origin: Vec3{Y: 1.1}, Dir: Vec3{X: -0.4, Y: -0.2, Z: 0.7}.Normalized()},
		{Origin: Vec3{Y: 0.2}, Dir: Vec3{Y: 1}},
	}
	for i, ray := range rays {
		const t0, t1 = 0.1, 4.7
		got := layer.opticalDepth(ray, t0, t1)
		want := simpsonDensity(layer, ray, t0, t1)
		if math.Abs(got-want) > 2e-8 {
			t.Fatalf("ray %d: analytic integral %.12f, numerical %.12f", i, got, want)
		}
	}
}

func TestHorizontalHeightFogHasConstantDensity(t *testing.T) {
	layer := FogLayer{Density: 0.2, ScaleHeight: 1.3, BaseY: 0}
	ray := Ray{Origin: Vec3{X: -2, Y: 1.7}, Dir: Vec3{X: 1}}
	got := layer.opticalDepth(ray, 0, 9)
	want := layer.densityAt(1.7) * 9
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("got %g, want %g", got, want)
	}
}

func TestPointLightUsesInverseSquareFalloff(t *testing.T) {
	light := PointLight{Intensity: 80, Radius: 0}
	near := pointLightFalloff(light, 4)
	far := pointLightFalloff(light, 16)
	if math.Abs(near/far-4) > 1e-12 {
		t.Fatalf("doubling distance should divide falloff by four, got ratio %g", near/far)
	}
}

func TestViewportScaleDoesNotChangeWorldRays(t *testing.T) {
	scene := buildScene()
	camera := scene.Camera
	atmosphere := defaultAtmosphere()
	for _, uv := range [][2]float64{{0.1, 0.2}, {0.5, 0.5}, {0.83, 0.71}} {
		u, v := uv[0], uv[1]
		a := camera.Ray(u, v, 16.0/9.0)
		b := camera.Ray(u, v, 16.0/9.0)
		if a.Dir.Sub(b.Dir).Length() > 1e-14 {
			t.Fatalf("ray changed at normalized coordinate %v", uv)
		}
		tauA := atmosphere.opticalDepth(a, 0, 13.5)
		tauB := atmosphere.opticalDepth(b, 0, 13.5)
		if math.Abs(tauA-tauB) > 1e-14 {
			t.Fatalf("fog scale changed at normalized coordinate %v", uv)
		}
	}

	// Pixel (80,90) at 480x270 and (322,362) at 1920x1080 sample
	// almost the same normalized location; any difference must be only
	// the sub-pixel quantization, never a changed fog/world scale.
	low := camera.PixelRay(480, 270, 80, 90)
	high := camera.PixelRay(1920, 1080, 322, 362)
	if low.Dir.Sub(high.Dir).Length() > 1e-3 {
		t.Fatal("pixel-center rays diverged after 4x viewport scaling")
	}
}

func TestNearWallClipsLowerLampPostAndLight(t *testing.T) {
	scene := buildScene()
	camera := scene.Camera
	polePoint := Vec3{X: -3.42, Y: 1.45, Z: 4.05}
	delta := polePoint.Sub(camera.Position)
	dist := delta.Length()
	ray := Ray{Origin: camera.Position, Dir: delta.Scale(1 / dist)}

	hit, ok := scene.Trace(ray, dist+1)
	if !ok {
		t.Fatal("expected the near wall to stop the camera ray")
	}
	if hit.Tag != "near-wall" {
		t.Fatalf("camera saw %q through the near wall", hit.Tag)
	}
	if hit.T >= dist {
		t.Fatal("wall hit was not in front of the lamp post")
	}

	light := scene.Lights[0].Position
	frontLow := Vec3{X: -3.42, Y: 1.5, Z: 0.45}
	if !scene.Blocked(frontLow, light) {
		t.Fatal("point light leaked through the near wall into low fog")
	}
	aboveWall := Vec3{X: -3.42, Y: 3.55, Z: 0.7}
	if scene.Blocked(aboveWall, light) {
		t.Fatal("over-the-top light path was incorrectly blocked")
	}
	behindWall := Vec3{X: -3.42, Y: 1.5, Z: 2.1}
	if scene.Blocked(behindWall, light) {
		t.Fatal("near wall blocked a path that starts behind it")
	}
}

func TestOccludedPointLightAddsNoScatterInLowFog(t *testing.T) {
	scene := buildScene()
	atmosphere := defaultAtmosphere()
	isolated := *scene
	isolated.Lights = []PointLight{scene.Lights[0]}

	// This short segment ends in front of the near wall. Every point on it
	// is shadowed from lamp A, so the wall-backed light must add no haze.
	ray := Ray{Origin: Vec3{X: -3.42, Y: 1.5, Z: 0.45}, Dir: Vec3{Z: 1}}
	scatter := atmosphere.PointLightScatter(&isolated, ray, 0.6)
	if scatter.R+scatter.G+scatter.B > 1e-9 {
		t.Fatalf("occluded light contributed scatter: %+v", scatter)
	}
}
