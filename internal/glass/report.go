package glass

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type Check struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
}

type DifferenceStats struct {
	MeanAbsolute  float64 `json:"mean_absolute"`
	RMSE          float64 `json:"rmse"`
	MaxAbsolute   float64 `json:"max_absolute"`
	ChangedPixels int     `json:"changed_pixels"`
}

type Stats struct {
	Width                        int             `json:"width"`
	Height                       int             `json:"height"`
	SamplesPerAxis               int             `json:"samples_per_axis"`
	MaxLayerCount                int             `json:"max_layer_count"`
	LayerCountHistogram          []int           `json:"layer_count_histogram"`
	MeanTransmittance            [3]float64      `json:"mean_accumulated_transmittance"`
	MeanSingleLayerTransmittance [3]float64      `json:"mean_single_layer_transmittance"`
	Difference                   DifferenceStats `json:"single_layer_difference"`
	Checks                       []Check         `json:"checks"`
}

func BuildStats(demo Demo, frame *Render, opts RenderOptions) Stats {
	stats := Stats{
		Width:          opts.Width,
		Height:         opts.Height,
		SamplesPerAxis: opts.Samples,
	}
	if frame == nil || len(frame.Pixels) == 0 {
		stats.Checks = append(stats.Checks, Check{
			Name:   "render_present",
			Pass:   false,
			Detail: "render has no pixels",
		})
		return stats
	}

	histogram := []int{0}
	var sumColor, sumSingle RGB
	var sumAbs, sumSquared float64
	var maxAbs float64
	changedPixels := 0

	for _, pixel := range frame.Pixels {
		for pixel.Count >= len(histogram) {
			histogram = append(histogram, 0)
		}
		histogram[pixel.Count]++
		stats.MaxLayerCount = max(stats.MaxLayerCount, pixel.Count)

		sumColor = sumColor.Add(pixel.Color)
		sumSingle = sumSingle.Add(pixel.SingleLayer)
		diff := pixel.Color.Sub(pixel.SingleLayer).Abs()
		pixelChanged := false
		for _, delta := range [3]float64{diff.R, diff.G, diff.B} {
			sumAbs += delta
			sumSquared += delta * delta
			maxAbs = math.Max(maxAbs, delta)
			if delta > 1e-7 {
				pixelChanged = true
			}
		}
		if pixelChanged {
			changedPixels++
		}
	}

	count := float64(len(frame.Pixels))
	channelSamples := count * 3
	meanColor := sumColor.Scale(1 / count)
	meanSingle := sumSingle.Scale(1 / count)
	stats.LayerCountHistogram = histogram
	stats.MeanTransmittance = [3]float64{meanColor.R, meanColor.G, meanColor.B}
	stats.MeanSingleLayerTransmittance = [3]float64{meanSingle.R, meanSingle.G, meanSingle.B}
	stats.Difference = DifferenceStats{
		MeanAbsolute:  sumAbs / channelSamples,
		RMSE:          math.Sqrt(sumSquared / channelSamples),
		MaxAbsolute:   maxAbs,
		ChangedPixels: changedPixels,
	}
	stats.Checks = buildChecks(demo, frame, opts)
	return stats
}

func buildChecks(demo Demo, frame *Render, opts RenderOptions) []Check {
	checks := make([]Check, 0, 4)
	scene := demo.Scene

	overlap := scene.Trace(demo.OverlapPoint)
	blue := scene.Layers[demo.BlueLayer]
	green := scene.Layers[demo.GreenLayer]
	expectedTau := blue.Absorption.Scale(blue.Thickness()).Add(green.Absorption.Scale(green.Thickness()))
	expected := expectedTau.ExpNeg()
	beerError := maxChannelDiff(overlap.Transmittance, expected)
	beerPass := beerError <= 1e-12 && len(overlap.Hits) == 2
	checks = append(checks, Check{
		Name: "beer_lambert_blue_green",
		Pass: beerPass,
		Detail: fmt.Sprintf(
			"overlap T=(%.5f, %.5f, %.5f), expected=(%.5f, %.5f, %.5f), max channel error=%.3g, layers=%d",
			overlap.Transmittance.R, overlap.Transmittance.G, overlap.Transmittance.B,
			expected.R, expected.G, expected.B, beerError, len(overlap.Hits),
		),
	})

	singleError := maxChannelDiff(overlap.Transmittance, overlap.SingleDeepest)
	overlapCountPass := statsMaxCount(frame) >= 2
	checks = append(checks, Check{
		Name: "layer_count_preserved",
		Pass: overlapCountPass,
		Detail: fmt.Sprintf(
			"max layer count=%d, overlap stack=%d, farthest-only/new cumulative difference=%.5f",
			statsMaxCount(frame), len(overlap.Hits), singleError,
		),
	})
	checks = append(checks, Check{
		Name:   "single_layer_error_detected",
		Pass:   singleError > 1e-3,
		Detail: fmt.Sprintf("max overlap channel difference=%.6f (must be > 0.001)", singleError),
	})

	filament := scene.Trace(demo.FilamentPoint)
	withoutFilament := scene.TraceExcluding(demo.FilamentPoint, demo.ThinLayer)
	filamentEffect := maxChannelDiff(withoutFilament.Transmittance, filament.Transmittance)
	coverage, coverageErr := MeasureLayerCoverage(scene, demo.ThinLayer, opts)
	coveragePass := coverageErr == nil &&
		coverage.CoveredPixels > 0 &&
		coverage.MaxPixelCoverage >= 1/float64(opts.Samples*opts.Samples)
	filamentPass := filamentEffect > 0.05 && coveragePass && len(filament.Hits) >= 3
	checks = append(checks, Check{
		Name: "thin_filament_survives_raster",
		Pass: filamentPass,
		Detail: fmt.Sprintf(
			"layer hits=%d, optical effect=%.5f, covered pixels=%d, max pixel coverage=%.4f, area coverage=%.6f",
			len(filament.Hits), filamentEffect, coverage.CoveredPixels,
			coverage.MaxPixelCoverage, coverage.AreaCoverage,
		),
	})
	return checks
}

func statsMaxCount(frame *Render) int {
	maxCount := 0
	for _, pixel := range frame.Pixels {
		maxCount = max(maxCount, pixel.Count)
	}
	return maxCount
}

func maxChannelDiff(a, b RGB) float64 {
	return math.Max(math.Abs(a.R-b.R), math.Max(math.Abs(a.G-b.G), math.Abs(a.B-b.B)))
}

func (s Stats) AllChecksPass() bool {
	for _, check := range s.Checks {
		if !check.Pass {
			return false
		}
	}
	return true
}

func (s Stats) WriteJSON(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal stats: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write stats: %w", err)
	}
	return nil
}
