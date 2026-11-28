package imagediff

import "time"

// Config controls a comparison run.
type Config struct {
	// Thresholds holds all classification and verdict thresholds.
	Thresholds Thresholds
	// MaxLevels caps the pyramid depth; 0 means down to min dimension 16.
	MaxLevels int
	// MinLevelDim stops pyramid construction at this edge length.
	MinLevelDim int
	// MaxRegions caps how many regions appear in the report (largest first).
	MaxRegions int
	// SaveTriptych additionally renders a ref|current|heatmap side panel PNG.
	SaveTriptych bool
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		Thresholds:   DefaultThresholds(),
		MinLevelDim:  16,
		MaxRegions:   20,
		SaveTriptych: true,
	}
}

// CategoryVerdict is the per error-source result instead of a single flag.
type CategoryVerdict struct {
	Category  string  `json:"category"`
	Pass      bool    `json:"pass"`
	Pixels    int     `json:"pixels"`
	Percent   float64 `json:"percent"`
	Threshold float64 `json:"thresholdPercent"`
	Regions   int     `json:"regions"`
}

// Report is the full machine-readable result of one comparison.
type Report struct {
	GoldenPath   string             `json:"goldenPath"`
	CurrentPath  string             `json:"currentPath"`
	Width        int                `json:"width"`
	Height       int                `json:"height"`
	GeneratedAt  time.Time          `json:"generatedAt"`
	Levels       []LevelMetrics     `json:"levels"`
	Regions      []Region           `json:"regions"`
	Category     [5]CategoryVerdict `json:"categoryVerdicts"`
	OverallPass  bool               `json:"overallPass"`
	SizeMismatch bool               `json:"sizeMismatch"`
	HeatmapPath  string             `json:"heatmapPath,omitempty"`
	TriptychPath string             `json:"triptychPath,omitempty"`
	Thresholds   Thresholds         `json:"thresholds"`
}
