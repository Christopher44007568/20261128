package demo

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"subpixel/internal/fixed"
	"subpixel/internal/raster"
)

const (
	DefaultProbeX      = 270
	DefaultProbeY      = 120
	DefaultSweepFrames = 97
	DefaultSweepSpan   = 0.70
)

// SweepFrame records one camera position and the brightness at the fixed probe.
type SweepFrame struct {
	Frame         int     `json:"frame"`
	PanPixels     float64 `json:"pan_pixels"`
	RefCoverage   float64 `json:"ref_coverage"`
	FixedCoverage float64 `json:"fixed_coverage"`
	CoverageError float64 `json:"coverage_error"`
	RefLuma       float64 `json:"ref_luma"`
	FixedLuma     float64 `json:"fixed_luma"`
	LumaError     float64 `json:"luma_error"`
}

// SweepReport summarizes a continuous subpixel camera pan.
type SweepReport struct {
	ProbeX                    int          `json:"probe_x"`
	ProbeY                    int          `json:"probe_y"`
	CameraX                   float64      `json:"camera_x"`
	PanStart                  float64      `json:"pan_start"`
	PanEnd                    float64      `json:"pan_end"`
	FrameCount                int          `json:"frame_count"`
	DistinctFixedCoverages    int          `json:"distinct_fixed_coverages"`
	ReferenceSpan             float64      `json:"reference_span"`
	FixedSpan                 float64      `json:"fixed_span"`
	MaxCoverageError          float64      `json:"max_coverage_error"`
	MaxLumaError              float64      `json:"max_luma_error"`
	MaxFrameLumaStep          float64      `json:"max_frame_luma_step"`
	MaxRefFrameLumaStep       float64      `json:"max_reference_frame_luma_step"`
	PermanentScanlineDetected bool         `json:"permanent_scanline_detected"`
	Frames                    []SweepFrame `json:"frames"`
}

// RunSweep pans the camera by a subpixel distance and samples the pixel just
// beyond the panel's right edge. A correct edge must sweep from dark to lit;
// it must not leave a stationary bright column behind.
func RunSweep(
	scene Scene,
	cameraX, cameraY float64,
	width, height, probeX, probeY, frames int,
	span float64,
) SweepReport {
	if frames < 2 {
		frames = 2
	}
	report := SweepReport{
		ProbeX:     probeX,
		ProbeY:     probeY,
		CameraX:    cameraX,
		PanStart:   -span / 2,
		PanEnd:     span / 2,
		FrameCount: frames,
		Frames:     make([]SweepFrame, 0, frames),
	}

	distinct := make(map[float64]struct{})
	firstRef, lastRef := 0.0, 0.0
	previousLuma := 0.0
	previousRefLuma := 0.0
	fixedMin, fixedMax := math.Inf(1), math.Inf(-1)

	for i := 0; i < frames; i++ {
		pan := report.PanStart
		if frames > 1 {
			pan += span * float64(i) / float64(frames-1)
		}
		panel := scene.Panel.Translate(cameraX+pan, cameraY)
		fixedPanel := quantizeRect(panel)
		refCoverage := panel.PixelCoverage(probeX, probeY)
		fixedCoverage := fixedPanel.PixelCoverage(probeX, probeY)
		refLuma := pixelLuma(probeX, probeY, width, height, refCoverage)
		fixedLuma := pixelLuma(probeX, probeY, width, height, fixedCoverage)

		coverageError := math.Abs(fixedCoverage - refCoverage)
		lumaError := math.Abs(fixedLuma - refLuma)
		report.MaxCoverageError = math.Max(report.MaxCoverageError, coverageError)
		report.MaxLumaError = math.Max(report.MaxLumaError, lumaError)
		if i > 0 {
			report.MaxFrameLumaStep = math.Max(report.MaxFrameLumaStep, math.Abs(fixedLuma-previousLuma))
			report.MaxRefFrameLumaStep = math.Max(report.MaxRefFrameLumaStep, math.Abs(refLuma-previousRefLuma))
		}
		previousLuma = fixedLuma
		previousRefLuma = refLuma

		report.Frames = append(report.Frames, SweepFrame{
			Frame:         i,
			PanPixels:     pan,
			RefCoverage:   refCoverage,
			FixedCoverage: fixedCoverage,
			CoverageError: coverageError,
			RefLuma:       refLuma,
			FixedLuma:     fixedLuma,
			LumaError:     lumaError,
		})
		distinct[fixedCoverage] = struct{}{}
		fixedMin = math.Min(fixedMin, fixedCoverage)
		fixedMax = math.Max(fixedMax, fixedCoverage)
		if i == 0 {
			firstRef = refCoverage
		}
		lastRef = refCoverage
	}

	report.DistinctFixedCoverages = len(distinct)
	report.ReferenceSpan = math.Abs(lastRef - firstRef)
	report.FixedSpan = fixedMax - fixedMin

	// A fixed bright scanline would flatten the probe response, pin the result
	// away from the reference, or introduce a visible frame-to-frame jump.
	report.PermanentScanlineDetected =
		report.FixedSpan < 0.9*report.ReferenceSpan ||
			report.MaxCoverageError > 1.0/4096.0 ||
			report.MaxFrameLumaStep > math.Max(0.05, 2*report.MaxRefFrameLumaStep)
	return report
}

func quantizeRect(r raster.FloatRect) raster.Rect {
	return raster.NewRect(
		fixed.FromFloat(r.MinX), fixed.FromFloat(r.MinY),
		fixed.FromFloat(r.MaxX), fixed.FromFloat(r.MaxY),
	)
}

func pixelLuma(x, y, width, height int, coverage float64) float64 {
	rgb := shade(x, y, width, height, coverage)
	return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2]
}

// BoundaryProbe documents which side of an exact fixed-point edge is owned by
// the fill rule.
type BoundaryProbe struct {
	Name     string  `json:"name"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Inside   bool    `json:"inside"`
	Expected bool    `json:"expected"`
	Pass     bool    `json:"pass"`
}

// TopLeftBoundaryProbes checks left/top inclusion and right/bottom exclusion.
func TopLeftBoundaryProbes(scene Scene, cameraX, cameraY float64) []BoundaryProbe {
	panel := quantizeRect(scene.Panel.Translate(cameraX, cameraY))
	centerX := fixed.Add(panel.MinX, fixed.Value(int64(panel.MaxX-panel.MinX)/2))
	centerY := fixed.Add(panel.MinY, fixed.Value(int64(panel.MaxY-panel.MinY)/2))
	cases := []struct {
		name     string
		point    fixed.Point
		expected bool
	}{
		{"left edge inclusive", fixed.Point{X: panel.MinX, Y: centerY}, true},
		{"top edge inclusive", fixed.Point{X: centerX, Y: panel.MinY}, true},
		{"right edge exclusive", fixed.Point{X: panel.MaxX, Y: centerY}, false},
		{"bottom edge exclusive", fixed.Point{X: centerX, Y: panel.MaxY}, false},
		{"one ulp inside right", fixed.Point{X: panel.MaxX - 1, Y: centerY}, true},
		{"one ulp outside left", fixed.Point{X: panel.MinX - 1, Y: centerY}, false},
	}
	probes := make([]BoundaryProbe, 0, len(cases))
	for _, tc := range cases {
		inside := panel.Contains(tc.point)
		probes = append(probes, BoundaryProbe{
			Name:     tc.name,
			X:        tc.point.X.Float64(),
			Y:        tc.point.Y.Float64(),
			Inside:   inside,
			Expected: tc.expected,
			Pass:     inside == tc.expected,
		})
	}
	return probes
}

// WriteSweepCSV writes one row per camera position.
func WriteSweepCSV(path string, report SweepReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()
	header := []string{
		"frame", "pan_pixels", "ref_coverage", "fixed_coverage",
		"coverage_error", "ref_luma", "fixed_luma", "luma_error",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("write CSV header: %w", err)
	}
	for _, frame := range report.Frames {
		row := []string{
			strconv.Itoa(frame.Frame),
			formatFloat(frame.PanPixels),
			formatFloat(frame.RefCoverage),
			formatFloat(frame.FixedCoverage),
			formatFloat(frame.CoverageError),
			formatFloat(frame.RefLuma),
			formatFloat(frame.FixedLuma),
			formatFloat(frame.LumaError),
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("write CSV row: %w", err)
		}
	}
	return writer.Error()
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 12, 64)
}
