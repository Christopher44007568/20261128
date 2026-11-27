package main

import (
	"math"
	"testing"
)

func samePixels(a, b *Image) bool {
	if a.W != b.W || a.H != b.H || len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

// Disabling bloom must leave the source buffer bit-identical and
// return an unmodified copy.
func TestBloomDisabledLeavesSourceUntouched(t *testing.T) {
	src := SceneSingleLight(320, 180)
	before := src.Clone()
	res := ApplyBloom(src, BloomParams{Enabled: false})
	if !samePixels(src, before) {
		t.Fatal("source buffer was modified with bloom disabled")
	}
	if !samePixels(res.Composited, before) {
		t.Fatal("composited output differs from source with bloom disabled")
	}
	if res.Bloom.Energy() != 0 {
		t.Fatal("bloom term is not zero when disabled")
	}
}

// Even when enabled, the pipeline must never write into the source.
func TestBloomEnabledDoesNotMutateSource(t *testing.T) {
	src := SceneLightRow(320, 120)
	before := src.Clone()
	res := ApplyBloom(src, DefaultBloomParams())
	if !samePixels(src, before) {
		t.Fatal("source buffer was modified by the bloom pipeline")
	}
	if res.Bloom.Energy() == 0 {
		t.Fatal("expected non-zero bloom energy for bright lamps")
	}
}

// The tent upsample must preserve mean brightness: total energy
// scales with pixel count, not with highlight intensity.
func TestUpsampleConservesEnergy(t *testing.T) {
	src := SceneSingleLight(160, 90)
	mip := downsample(downsample(thresholdPrefilter(src, 1.0, 0.5)))
	up := upsampleTent(mip, mip.W*2, mip.H*2)
	ratio := up.Energy() / mip.Energy()
	if math.Abs(ratio-4.0) > 0.05 {
		t.Fatalf("energy ratio %.4f, want ~4.0 (area scale)", ratio)
	}
}

// Pixels under the threshold must contribute nothing to the chain.
func TestThresholdBlocksDimPixels(t *testing.T) {
	im := NewImage(8, 8)
	for i := range im.Pix {
		im.Pix[i] = 0.5 // below threshold 1.0
	}
	pre := thresholdPrefilter(im, 1.0, 0.5)
	if pre.Energy() != 0 {
		t.Fatal("sub-threshold pixels leaked into the bloom chain")
	}
}

// haloRadius returns the normalized (fraction of height) distance
// from the lamp center to where the bloom term drops below 5% of
// its peak, measured along the center row.
func haloRadius(bloom *Image) float32 {
	cy := bloom.H / 2
	var peak float32
	var peakX int
	for x := 0; x < bloom.W; x++ {
		i := (cy*bloom.W + x) * 3
		v := bloom.Pix[i] + bloom.Pix[i+1] + bloom.Pix[i+2]
		if v > peak {
			peak, peakX = v, x
		}
	}
	threshold := peak * 0.05
	radius := 0
	for x := peakX; x < bloom.W; x++ {
		i := (cy*bloom.W + x) * 3
		v := bloom.Pix[i] + bloom.Pix[i+1] + bloom.Pix[i+2]
		if v < threshold {
			break
		}
		radius = x - peakX
	}
	return float32(radius) / float32(bloom.H)
}

// The visual halo radius (in normalized units) must stay stable when
// the render resolution changes.
func TestResolutionInvariantHaloRadius(t *testing.T) {
	p := DefaultBloomParams()
	lo := ApplyBloom(SceneSingleLight(320, 180), p)
	hi := ApplyBloom(SceneSingleLight(1280, 720), p)
	rLo, rHi := haloRadius(lo.Bloom), haloRadius(hi.Bloom)
	if math.Abs(float64(rLo-rHi)) > 0.03 {
		t.Fatalf("halo radius drifted with resolution: 180p=%.3f 720p=%.3f",
			rLo, rHi)
	}
}
