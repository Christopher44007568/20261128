package main

import (
	"image"
	"math"
)

// Quality compares two same-size RGB frames.
type Quality struct {
	ChangedPixels   int     `json:"changedPixels"`
	ChangedRatio    float64 `json:"changedRatio"`
	MeanAbsError    float64 `json:"meanAbsError"`
	MSE             float64 `json:"mse"`
	RMSE            float64 `json:"rmse"`
	PSNR            float64 `json:"psnr"`
	MaxChannelDelta int     `json:"maxChannelDelta"`
}

// QualityPolicy defines the acceptance gate for an optimization.
type QualityPolicy struct {
	MaxChangedPixels          int     `json:"maxChangedPixels"`
	MaxMeanAbsError           float64 `json:"maxMeanAbsError"`
	RequireCoveragePreserved  bool    `json:"requireCoveragePreserved"`
	RequireTrianglesPreserved bool    `json:"requireTrianglesPreserved"`
}

var palette = [][3]uint8{
	{255, 92, 92},
	{91, 204, 255},
	{255, 206, 84},
	{138, 232, 122},
	{198, 140, 255},
	{255, 158, 210},
	{110, 231, 214},
	{240, 170, 110},
}

// BatchColor returns a stable, vivid color for a material-indexed batch.
func BatchColor(material int) [3]uint8 {
	return palette[material%len(palette)]
}

// CompareImages computes channel-level error statistics over RGB channels.
func CompareImages(a, b *image.RGBA) Quality {
	bounds := a.Bounds()
	var q Quality
	var absSum, sqSum float64
	pixels := bounds.Dx() * bounds.Dy()
	changed := make([]bool, pixels)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			off := a.PixOffset(x, y)
			pixelChanged := false
			for ch := 0; ch < 3; ch++ {
				av := int(a.Pix[off+ch])
				bv := int(b.Pix[off+ch])
				delta := av - bv
				if delta < 0 {
					delta = -delta
				}
				if delta > q.MaxChannelDelta {
					q.MaxChannelDelta = delta
				}
				absSum += float64(delta)
				sqSum += float64(delta * delta)
				if delta != 0 {
					pixelChanged = true
				}
			}
			idx := y*bounds.Dx() + x
			changed[idx] = pixelChanged
			if pixelChanged {
				q.ChangedPixels++
			}
		}
	}

	q.ChangedRatio = float64(q.ChangedPixels) / float64(pixels)
	q.MeanAbsError = absSum / float64(pixels*3)
	q.MSE = sqSum / float64(pixels*3)
	q.RMSE = math.Sqrt(q.MSE)
	if q.MSE == 0 {
		q.PSNR = 99
	} else {
		q.PSNR = 10 * (math.Log10(255*255) - math.Log10(q.MSE))
	}
	return q
}

// DiffImage amplifies per-pixel differences so small regressions stay visible.
func DiffImage(a, b *image.RGBA, gain int) *image.RGBA {
	bounds := a.Bounds()
	out := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			off := a.PixOffset(x, y)
			o := out.PixOffset(x, y)
			for ch := 0; ch < 3; ch++ {
				delta := int(a.Pix[off+ch]) - int(b.Pix[off+ch])
				if delta < 0 {
					delta = -delta
				}
				v := delta * gain
				if v > 255 {
					v = 255
				}
				out.Pix[o+ch] = uint8(v)
			}
			out.Pix[o+3] = 255
		}
	}
	return out
}

// Evaluate applies the quality gate and triangle/coverage consistency checks.
func Evaluate(q Quality, before, after FrameStats, policy QualityPolicy) (bool, []string) {
	reasons := make([]string, 0)
	if q.ChangedPixels > policy.MaxChangedPixels {
		reasons = append(reasons, "changed pixel count exceeds policy")
	}
	if q.MeanAbsError > policy.MaxMeanAbsError {
		reasons = append(reasons, "mean absolute error exceeds policy")
	}
	if policy.RequireCoveragePreserved && before.CoveredPixels != after.CoveredPixels {
		reasons = append(reasons, "pixel coverage changed after optimization")
	}
	if policy.RequireTrianglesPreserved && before.TrianglesSubmitted != after.TrianglesSubmitted {
		reasons = append(reasons, "submitted triangle count changed after optimization")
	}
	if policy.RequireTrianglesPreserved && before.TrianglesRasterized != after.TrianglesRasterized {
		reasons = append(reasons, "rasterized triangle count changed after optimization")
	}
	return len(reasons) == 0, reasons
}
