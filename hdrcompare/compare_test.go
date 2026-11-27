package hdrcompare

import (
	"math"
	"testing"

	"pfmtool/pfm"
)

func TestExactMatchPreservesNaNAndHighlights(t *testing.T) {
	im := pfm.NewRGB(4, 2)
	im.Pix[0] = 7.5 // highlight, must stay >1
	nan := float32(math.NaN())
	im.Pix[3], im.Pix[4], im.Pix[5] = nan, nan, nan
	rep := Compare(im, im.Clone(), 5)
	if rep.MismatchCount != 0 || !rep.NaNPreserved || !rep.HighlightsKept {
		t.Fatalf("unexpected report: %+v", rep)
	}
	if rep.Stats.HighlightPixels != 1 || rep.Stats.NaNChannels != 3 {
		t.Fatalf("stats wrong: %+v", rep.Stats)
	}
}

func TestClampIsReportedAsMismatch(t *testing.T) {
	want := pfm.NewRGB(2, 1)
	want.Pix[0] = 3.2
	got := want.Clone()
	got.Pix[0] = 1 // a naive clipping pipeline would hide the highlight.
	rep := Compare(want, got, 5)
	if rep.MismatchCount == 0 {
		t.Fatal("clamping a >1 value must be detected, not masked by comparison")
	}
	if rep.HighlightsKept {
		t.Fatal("clamped image must lose highlight status")
	}
}

func TestNaNPositionMismatch(t *testing.T) {
	want := pfm.NewGray(3, 1)
	got := want.Clone()
	want.Pix[1] = float32(math.NaN())
	rep := Compare(want, got, 5)
	if rep.NaNPreserved || rep.MismatchCount != 1 {
		t.Fatalf("NaN position change not detected: %+v", rep)
	}
}
