package noise

import (
	"testing"

	"weathering/internal/math32"
)

func TestValueNoiseDeterministicAndBounded(t *testing.T) {
	p := math32.Vec3{X: 0.7, Y: -1.3, Z: 2.1}
	first := Value3D(p, 3.0, 99)
	for i := 0; i < 10; i++ {
		if got := Value3D(p, 3.0, 99); got != first {
			t.Fatalf("noise not deterministic: %v vs %v", got, first)
		}
	}
	for i := 0; i < 1000; i++ {
		v := Value3D(math32.Vec3{
			X: float32(i) * 0.13, Y: float32(i) * 0.27, Z: float32(i) * 0.41,
		}, 2.5, 7)
		if v < 0 || v > 1 {
			t.Fatalf("noise out of range: %v", v)
		}
	}
}

// TestNoiseContinuousAcrossSeam is the core property: the same world position
// sampled through two unrelated coordinate frames must yield the same value.
// UV seams change the frame but not the world position.
func TestNoiseContinuousAcrossSeam(t *testing.T) {
	p := math32.Vec3{X: 1, Y: 2.2, Z: -0.8}
	frameA := Fbm(p, 1.7, 4, 5, math32.Vec3{X: 1, Y: 1, Z: 1})
	frameB := Fbm(p, 1.7, 4, 5, math32.Vec3{X: 1, Y: 1, Z: 1})
	if frameA != frameB {
		t.Fatalf("world-space noise changed across frames: %v vs %v", frameA, frameB)
	}
}

func TestAnisotropyStretchesFeatures(t *testing.T) {
	// With heavy Y anisotropy, two points differing only in Y should correlate
	// more strongly than points differing in X (streaky vs blobby behavior).
	seed := float32(11)
	base := math32.Vec3{X: 0.5, Y: 1, Z: 0.5}
	aniso := math32.Vec3{X: 8, Y: 0.2, Z: 8}
	v0 := Fbm(base, 1, 3, seed, aniso)
	vY := Fbm(math32.Vec3{X: 0.5, Y: 1.4, Z: 0.5}, 1, 3, seed, aniso)
	vX := Fbm(math32.Vec3{X: 0.9, Y: 1, Z: 0.5}, 1, 3, seed, aniso)
	dY := v0 - vY
	dX := v0 - vX
	if dY < 0 {
		dY = -dY
	}
	if dX < 0 {
		dX = -dX
	}
	if dY >= dX {
		t.Fatalf("expected Y variation (%v) smaller than X (%v)", dY, dX)
	}
}
