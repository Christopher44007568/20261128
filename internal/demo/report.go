package demo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SceneReport describes the fixed inputs used for a render.
type SceneReport struct {
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	MinX     float64 `json:"panel_min_x"`
	MinY     float64 `json:"panel_min_y"`
	MaxX     float64 `json:"panel_max_x"`
	MaxY     float64 `json:"panel_max_y"`
	CameraX  float64 `json:"camera_x"`
	CameraY  float64 `json:"camera_y"`
	DiffGain float64 `json:"difference_gain"`
}

// Report is the machine-readable result of one demo run.
type Report struct {
	CoordinateFormat        string          `json:"coordinate_format"`
	TopLeftRule             string          `json:"top_left_rule"`
	Scene                   SceneReport     `json:"scene"`
	MaxRawChannelDifference float64         `json:"max_raw_channel_difference"`
	AllBoundaryProbesPass   bool            `json:"all_boundary_probes_pass"`
	BoundaryProbes          []BoundaryProbe `json:"boundary_probes"`
	Sweep                   SweepReport     `json:"sweep"`
	Outputs                 []string        `json:"outputs"`
}

// WriteReport writes indented JSON, creating parent directories as needed.
func WriteReport(path string, report Report) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
