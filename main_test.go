package main

import (
	"image"
	"testing"
)

func TestGrainDisabledReturnsCleanCopy(t *testing.T) {
	src := makeScene(300)
	out := applyGrain(src, nil, false)
	if !equalPix(src, out) {
		t.Fatal("grain disabled must return a pixel-identical copy")
	}
	if len(src.Pix) > 0 && &src.Pix[0] == &out.Pix[0] {
		t.Fatal("output must be a copy, not an alias of the source")
	}
}

func TestGrainFieldDeterministic(t *testing.T) {
	a := newGrainField(64, 64, 3)
	b := newGrainField(64, 64, 3)
	for ch := 0; ch < 3; ch++ {
		for i := range a.data[ch] {
			if a.data[ch][i] != b.data[ch][i] {
				t.Fatalf("frame 3 not deterministic at ch=%d i=%d", ch, i)
			}
		}
	}
}

func TestTemporalCorrelation(t *testing.T) {
	f0 := newGrainField(128, 128, 0)
	f1 := newGrainField(128, 128, 1)
	far := newGrainField(128, 128, grainHold)
	corrNear := correlation(f0.data[0], f1.data[0])
	corrFar := correlation(f0.data[0], far.data[0])
	if corrNear < 0.8 {
		t.Errorf("adjacent frames should be strongly correlated, got %.3f", corrNear)
	}
	if corrFar > 0.3 {
		t.Errorf("independent draws should be uncorrelated, got %.3f", corrFar)
	}
}

func TestLumaModShape(t *testing.T) {
	peak := lumaMod(0.4)
	if lumaMod(0.98) >= peak {
		t.Error("highlights must be attenuated relative to midtones")
	}
	if lumaMod(0.0) >= peak {
		t.Error("deep black must be attenuated relative to midtones")
	}
	if lumaMod(0.05) < 0.3 {
		t.Error("shadows must keep a visible grain floor")
	}
}

func TestEdgeProtectionSuppressesGrain(t *testing.T) {
	w, h := 32, 32
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		v := uint8(40)
		if x := i % w; x >= w/2 {
			v = 220
		}
		src.Pix[4*i+0] = v
		src.Pix[4*i+1] = v
		src.Pix[4*i+2] = v
		src.Pix[4*i+3] = 255
	}
	out := applyGrain(src, newGrainField(w, h, 0), true)
	edgeVar := meanAbsDelta(src, out, w/2, 4, h)
	flatVar := meanAbsDelta(src, out, 4, 4, h)
	if edgeVar >= flatVar {
		t.Errorf("grain near edge (%.2f) should be weaker than in flat area (%.2f)",
			edgeVar, flatVar)
	}
}

// meanAbsDelta measures the mean |out-src| over a vertical strip.
func meanAbsDelta(src, out *image.RGBA, x0, w, h int) float64 {
	var sum float64
	var n int
	for y := 2; y < h-2; y++ {
		for x := x0; x < x0+w; x++ {
			i := src.PixOffset(x, y)
			d := float64(out.Pix[i]) - float64(src.Pix[i])
			if d < 0 {
				d = -d
			}
			sum += d
			n++
		}
	}
	return sum / float64(n)
}
