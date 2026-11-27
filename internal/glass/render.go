package glass

import (
	"fmt"
	"math"
)

// RenderOptions controls the orthographic shadow-plane raster.
type RenderOptions struct {
	Width   int
	Height  int
	Samples int
}

func (o RenderOptions) Validate() error {
	if o.Width <= 0 || o.Height <= 0 {
		return fmt.Errorf("width and height must be positive")
	}
	if o.Samples <= 0 {
		return fmt.Errorf("samples per axis must be positive")
	}
	if o.Width > 16384 || o.Height > 16384 {
		return fmt.Errorf("resolution is too large")
	}
	if o.Samples > 32 {
		return fmt.Errorf("samples per axis must be <= 32")
	}
	return nil
}

// Pixel contains linear-light results for one output pixel. Color is the
// average cumulative transmission. SingleLayer is the same pixel rendered by
// the intentionally incorrect farthest-hit-only model.
type Pixel struct {
	Color       RGB
	SingleLayer RGB
	Count       int
	Coverage    float64
	NearDepth   float64
	FarDepth    float64
	HitMask     uint64
}

// Render is a fully sampled frame. Count is the maximum layer complexity over
// the pixel's subsamples, which keeps thin filaments visible in the count map.
type Render struct {
	Width   int
	Height  int
	Samples int
	Pixels  []Pixel
}

func RenderScene(scene *Scene, opts RenderOptions) (*Render, error) {
	if scene == nil {
		return nil, fmt.Errorf("scene is nil")
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	if err := scene.Validate(); err != nil {
		return nil, err
	}

	frame := &Render{
		Width:   opts.Width,
		Height:  opts.Height,
		Samples: opts.Samples,
		Pixels:  make([]Pixel, opts.Width*opts.Height),
	}
	subsamples := opts.Samples * opts.Samples
	invSubsamples := 1 / float64(subsamples)

	for y := 0; y < opts.Height; y++ {
		for x := 0; x < opts.Width; x++ {
			var colorSum, singleSum RGB
			var hitSubsamples int
			maxCount := 0
			var mask uint64
			nearDepth := math.Inf(1)
			farDepth := math.Inf(-1)

			for sy := 0; sy < opts.Samples; sy++ {
				for sx := 0; sx < opts.Samples; sx++ {
					u := (float64(x) + (float64(sx)+0.5)/float64(opts.Samples)) / float64(opts.Width)
					v := (float64(y) + (float64(sy)+0.5)/float64(opts.Samples)) / float64(opts.Height)
					sm := scene.sampleAt(Vec2{X: u, Y: v}, -1)
					colorSum = colorSum.Add(sm.transmittance)
					singleSum = singleSum.Add(sm.deepestTransmittance)
					if sm.count > 0 {
						hitSubsamples++
						nearDepth = math.Min(nearDepth, sm.nearDepth)
						farDepth = math.Max(farDepth, sm.farDepth)
					}
					if sm.count > maxCount {
						maxCount = sm.count
					}
					mask |= sm.layerMask
				}
			}

			pixel := Pixel{
				Color:       colorSum.Scale(invSubsamples),
				SingleLayer: singleSum.Scale(invSubsamples),
				Count:       maxCount,
				Coverage:    float64(hitSubsamples) * invSubsamples,
				HitMask:     mask,
			}
			if hitSubsamples > 0 {
				pixel.NearDepth = nearDepth
				pixel.FarDepth = farDepth
			}
			frame.Pixels[y*opts.Width+x] = pixel
		}
	}
	return frame, nil
}

func (r *Render) PixelAt(x, y int) (Pixel, bool) {
	if r == nil || x < 0 || y < 0 || x >= r.Width || y >= r.Height {
		return Pixel{}, false
	}
	return r.Pixels[y*r.Width+x], true
}

// CoverageStats describes how much of the raster a layer occupies.
type CoverageStats struct {
	CoveredPixels    int
	MaxPixelCoverage float64
	AreaCoverage     float64
}

// MeasureLayerCoverage evaluates a single layer's footprint with the same
// subsample grid as RenderScene. It is used to prove that the fine filament is
// present in the final raster instead of vanishing between pixel centers.
func MeasureLayerCoverage(scene *Scene, layerIndex int, opts RenderOptions) (CoverageStats, error) {
	if scene == nil {
		return CoverageStats{}, fmt.Errorf("scene is nil")
	}
	if layerIndex < 0 || layerIndex >= len(scene.Layers) {
		return CoverageStats{}, fmt.Errorf("layer index %d out of range", layerIndex)
	}
	if err := opts.Validate(); err != nil {
		return CoverageStats{}, err
	}

	shape := scene.Layers[layerIndex].Shape
	subsamples := opts.Samples * opts.Samples
	invSubsamples := 1 / float64(subsamples)
	var result CoverageStats
	var totalHits int

	for y := 0; y < opts.Height; y++ {
		for x := 0; x < opts.Width; x++ {
			hits := 0
			for sy := 0; sy < opts.Samples; sy++ {
				for sx := 0; sx < opts.Samples; sx++ {
					u := (float64(x) + (float64(sx)+0.5)/float64(opts.Samples)) / float64(opts.Width)
					v := (float64(y) + (float64(sy)+0.5)/float64(opts.Samples)) / float64(opts.Height)
					if shape.Contains(Vec2{X: u, Y: v}) {
						hits++
					}
				}
			}
			if hits == 0 {
				continue
			}
			result.CoveredPixels++
			totalHits += hits
			coverage := float64(hits) * invSubsamples
			result.MaxPixelCoverage = math.Max(result.MaxPixelCoverage, coverage)
		}
	}
	if result.CoveredPixels > 0 {
		result.AreaCoverage = float64(totalHits) * invSubsamples / float64(opts.Width*opts.Height)
	}
	return result, nil
}
