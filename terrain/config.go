package terrain

import (
	"fmt"
	"math"
)

// Config controls terrain generation and the erosion budget. All values are
// deliberately explicit so a run can be reproduced from its seed and config.
type Config struct {
	Width             int
	Height            int
	Seed              uint64
	Iterations        int
	ErosionRate       float64
	DepositionRate    float64
	RiverPercentile   float64
	MinRiverFlow      float64
	DepressionEpsilon float64
}

// DefaultConfig returns a complete, deterministic configuration.
func DefaultConfig(seed uint64) Config {
	return Config{
		Width:             660,
		Height:            540,
		Seed:              seed,
		Iterations:        36,
		ErosionRate:       0.018,
		DepositionRate:    0.22,
		RiverPercentile:   0.965,
		MinRiverFlow:      18,
		DepressionEpsilon: 1e-7,
	}
}

// Validate rejects values that would make routing or rendering ambiguous.
func (c Config) Validate() error {
	if c.Width < 8 || c.Height < 8 {
		return fmt.Errorf("terrain must be at least 8x8, got %dx%d", c.Width, c.Height)
	}
	if c.Width > 8192 || c.Height > 8192 {
		return fmt.Errorf("terrain is too large: %dx%d", c.Width, c.Height)
	}
	if c.Iterations < 0 || c.Iterations > 10000 {
		return fmt.Errorf("iteration budget must be in [0,10000], got %d", c.Iterations)
	}
	if !finite(c.ErosionRate) || c.ErosionRate < 0 || c.ErosionRate > 0.5 {
		return fmt.Errorf("erosion rate must be in [0,0.5]")
	}
	if !finite(c.DepositionRate) || c.DepositionRate < 0 || c.DepositionRate > 1 {
		return fmt.Errorf("deposition rate must be in [0,1]")
	}
	if !finite(c.RiverPercentile) || c.RiverPercentile <= 0 || c.RiverPercentile >= 1 {
		return fmt.Errorf("river percentile must be in (0,1)")
	}
	if !finite(c.MinRiverFlow) || c.MinRiverFlow < 1 {
		return fmt.Errorf("minimum river flow must be at least 1")
	}
	if !finite(c.DepressionEpsilon) || c.DepressionEpsilon <= 0 {
		return fmt.Errorf("depression epsilon must be positive")
	}
	return nil
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
