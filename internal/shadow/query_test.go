package shadow_test

import (
	"math"
	"testing"

	"shadowbias/internal/m3"
	"shadowbias/internal/scenes"
	"shadowbias/internal/shadow"
)

func fullBias() shadow.BiasConfig {
	return shadow.BiasConfig{
		Name: "receiver_plane", Constant: .0004, Slope: .55,
		Normal: .006, ReceiverPlane: true,
	}
}

func TestThinWallShadowSurvivesOnSlopeWithoutAcne(t *testing.T) {
	def := scenes.WallAndSlope(192, 128)
	dm := shadow.BuildDepthMap(def.Mesh, def.Light, 512)
	normal := scenes.RampNormal()
	full := fullBias()
	none := shadow.BiasConfig{}

	expected, detected, noneAcne, fullAcne := 0, 0, 0, 0
	for iz := 0; iz < 48; iz++ {
		z := -.94 + float64(iz)*.04
		for ix := 0; ix < 49; ix++ {
			x := -.14 + float64(ix)*.04
			p := scenes.RampPoint(x, z).Add(normal.Mul(.0015))
			ray := m3.Ray{Origin: p, Dir: def.Light.TowardLight}
			hit, ok := def.Mesh.Intersect(ray)
			if ok && def.Mesh.Triangles[hit.Index].Object == scenes.SlopeWall {
				expected++
				if dm.Query(def.Light, p, normal, scenes.SlopeRamp, full).Shadowed {
					detected++
				}
			}
			if s := dm.Query(def.Light, p, normal, scenes.SlopeRamp, none); s.Shadowed && s.BlockerObject == scenes.SlopeRamp {
				noneAcne++
			}
			if s := dm.Query(def.Light, p, normal, scenes.SlopeRamp, full); s.Shadowed && s.BlockerObject == scenes.SlopeRamp {
				fullAcne++
			}
		}
	}
	if expected < 100 {
		t.Fatalf("thin-wall sample setup produced only %d expected points", expected)
	}
	if got := float64(detected) / float64(expected); got < .90 {
		t.Fatalf("thin-wall shadow coverage = %.3f, want >= 0.90", got)
	}
	if noneAcne < 50 {
		t.Fatalf("no-bias acne sample = %d, want a visible stripe population", noneAcne)
	}
	if fullAcne != 0 {
		t.Fatalf("receiver-plane acne sample = %d, want 0", fullAcne)
	}
}

func TestBiasDoesNotEraseRealFloatingGap(t *testing.T) {
	def := scenes.FloatingGap(128, 96)
	dm := shadow.BuildDepthMap(def.Mesh, def.Light, 512)
	up := m3.V(0, 1, 0)
	full := fullBias()
	over := shadow.BiasConfig{Constant: .26}

	expected, fullHits, overHits := 0, 0, 0
	for iz := -10; iz <= 10; iz++ {
		for ix := -10; ix <= 10; ix++ {
			p := m3.V(float64(ix)*.1, .001, float64(iz)*.1)
			ray := m3.Ray{Origin: p, Dir: def.Light.TowardLight}
			hit, ok := def.Mesh.Intersect(ray)
			if !ok || def.Mesh.Triangles[hit.Index].Object != scenes.GapSlab {
				continue
			}
			expected++
			if dm.Query(def.Light, p, up, def.Floor, full).Shadowed {
				fullHits++
			}
			if dm.Query(def.Light, p, up, def.Floor, over).Shadowed {
				overHits++
			}
		}
	}
	if expected < 50 {
		t.Fatalf("gap sample setup produced only %d expected points", expected)
	}
	if got := float64(fullHits) / float64(expected); got < .90 {
		t.Fatalf("adaptive gap shadow fraction = %.3f, want >= 0.90", got)
	}
	if got := float64(overHits) / float64(expected); got > .10 {
		t.Fatalf("over-bias gap shadow fraction = %.3f, want <= 0.10", got)
	}
}

func TestSlopeBiasAndReceiverPlaneStats(t *testing.T) {
	def := scenes.FloatingGap(64, 48)
	dm := shadow.BuildDepthMap(def.Mesh, def.Light, 512)
	p := m3.V(0, .001, 0)
	up := m3.V(0, 1, 0)
	grazing := m3.V(.82, .57, 0).Normalize()
	cfg := shadow.BiasConfig{Slope: 2}
	flat := dm.Query(def.Light, p, up, def.Floor, cfg)
	tilted := dm.Query(def.Light, p, grazing, def.Floor, cfg)
	if tilted.SlopeTan <= flat.SlopeTan {
		t.Fatalf("grazing slope tan %.3f <= flat %.3f", tilted.SlopeTan, flat.SlopeTan)
	}
	if tilted.DepthBias <= flat.DepthBias {
		t.Fatalf("grazing bias %.5f <= flat %.5f", tilted.DepthBias, flat.DepthBias)
	}

	cfg.ReceiverPlane = true
	plane := dm.Query(def.Light, p, up, def.Floor, cfg)
	if plane.TapsCompared != 4 {
		t.Fatalf("receiver-plane taps = %d, want 4", plane.TapsCompared)
	}

	plain := dm.Query(def.Light, p, up, def.Floor, shadow.BiasConfig{})
	offset := dm.Query(def.Light, p, up, def.Floor, shadow.BiasConfig{Normal: .01})
	if offset.ReceiverDepth >= plain.ReceiverDepth {
		t.Fatalf("normal offset did not move receiver toward light: %.5f >= %.5f",
			offset.ReceiverDepth, plain.ReceiverDepth)
	}
	if math.Abs(offset.ReceiverDepth-plain.ReceiverDepth) < 1e-6 {
		t.Fatal("normal offset had no measurable effect")
	}
}
