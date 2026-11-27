package hdrcompare

import (
	"fmt"
	"math"

	"pfmtool/pfm"
)

// Stats counts the special populations that must survive a round trip.
type Stats struct {
	TotalPixels     int
	TotalChannels   int
	NaNChannels     int
	InfChannels     int
	HighlightPixels int // pixels with at least one finite channel > 1.
}

// Mismatch records one differing channel. No clipping is applied before
// comparison: a >1 value changed to 1 is reported as a real mismatch.
type Mismatch struct {
	X, Y, Channel int
	Want          float32
	Got           float32
}

// Report is the full round-trip verification result.
type Report struct {
	Stats          Stats
	NaNPreserved   bool
	HighlightsKept bool
	MismatchCount  int
	MaxMismatches  int
	Mismatches     []Mismatch
}

// Analyze returns NaN, Inf and highlight statistics for one image.
func Analyze(im *pfm.Image) Stats {
	var s Stats
	s.TotalPixels = im.Width * im.Height
	s.TotalChannels = len(im.Pix)
	for y := 0; y < im.Height; y++ {
		pixelHot := false
		for x := 0; x < im.Width; x++ {
			base := (y*im.Width + x) * int(im.Channels)
			for c := 0; c < int(im.Channels); c++ {
				v := im.Pix[base+c]
				switch {
				case math.IsNaN(float64(v)):
					s.NaNChannels++
				case math.IsInf(float64(v), 0):
					s.InfChannels++
				case v > 1:
					pixelHot = true
				}
			}
		}
		if pixelHot {
			s.HighlightPixels++
		}
	}
	return s
}

// Compare verifies that got reproduces want channel-for-channel. NaN matches
// NaN regardless of payload; finite values must be bit-identical; signs and
// Inf are preserved. Highlight mismatches are counted explicitly so a
// clamp-to-1 implementation cannot hide behind an average error metric.
func Compare(want, got *pfm.Image, maxMismatches int) Report {
	if maxMismatches <= 0 {
		maxMismatches = 10
	}
	rep := Report{
		Stats:         Analyze(want),
		MaxMismatches: maxMismatches,
	}
	gotStats := Analyze(got)
	rep.NaNPreserved = gotStats.NaNChannels == rep.Stats.NaNChannels
	rep.HighlightsKept = gotStats.HighlightPixels == rep.Stats.HighlightPixels

	if want.Width != got.Width || want.Height != got.Height || want.Channels != got.Channels {
		rep.MismatchCount = -1
		return rep
	}
	for y := 0; y < want.Height; y++ {
		for x := 0; x < want.Width; x++ {
			base := (y*want.Width + x) * int(want.Channels)
			for c := 0; c < int(want.Channels); c++ {
				wv, gv := want.Pix[base+c], got.Pix[base+c]
				if !sameValue(wv, gv) && len(rep.Mismatches) < maxMismatches {
					rep.Mismatches = append(rep.Mismatches, Mismatch{
						X: x, Y: y, Channel: c, Want: wv, Got: gv,
					})
				}
			}
		}
	}
	rep.MismatchCount = countMismatches(want, got)
	return rep
}

func sameValue(a, b float32) bool {
	an, bn := math.IsNaN(float64(a)), math.IsNaN(float64(b))
	if an || bn {
		return an == bn
	}
	return math.Float32bits(a) == math.Float32bits(b)
}

func countMismatches(want, got *pfm.Image) int {
	n := 0
	for i := range want.Pix {
		if !sameValue(want.Pix[i], got.Pix[i]) {
			n++
		}
	}
	return n
}

// String renders a concise human-readable summary.
func (r Report) String() string {
	out := fmt.Sprintf(
		"pixels=%d channels=%d nan=%d inf=%d highlightPixels=%d\n"+
			"nanPreserved=%t highlightsKept=%t mismatchChannels=%d",
		r.Stats.TotalPixels, r.Stats.TotalChannels, r.Stats.NaNChannels,
		r.Stats.InfChannels, r.Stats.HighlightPixels,
		r.NaNPreserved, r.HighlightsKept, r.MismatchCount,
	)
	for _, m := range r.Mismatches {
		out += fmt.Sprintf("\n  (%d,%d)c%d want=%v got=%v", m.X, m.Y, m.Channel, m.Want, m.Got)
	}
	return out
}
