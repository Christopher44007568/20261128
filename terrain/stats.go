package terrain

import "math"

// ChangeSummary describes the signed effect of erosion without scanning the
// arrays in callers.
type ChangeSummary struct {
	ErodedCells    int
	DepositedCells int
	MaxErosion     float64
	MaxDeposition  float64
}

// SummarizeChanges compares the initial and current height fields. Positive
// deltas are erosion; negative deltas are deposition.
func (t *Terrain) SummarizeChanges() ChangeSummary {
	var s ChangeSummary
	for i, initial := range t.Initial {
		delta := initial - t.Heights[i]
		if delta > 1e-12 {
			s.ErodedCells++
			s.MaxErosion = math.Max(s.MaxErosion, delta)
		} else if delta < -1e-12 {
			s.DepositedCells++
			s.MaxDeposition = math.Max(s.MaxDeposition, -delta)
		}
	}
	return s
}
