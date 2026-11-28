// Package imagediff implements multi-resolution golden-image comparison with
// per-channel difference metrics, region-level error classification
// (geometry / texture / color / anti-aliasing) and heatmap rendering.
//
// It depends only on the Go standard library.
package imagediff

import "image"

// Category identifies the attributed source of a pixel difference.
type Category uint8

const (
	// CatNone marks pixels that match within tolerance.
	CatNone Category = iota
	// Geometry: displaced edges / silhouettes between the two render paths.
	CatGeometry
	// AntiAliasing: mild, isolated edge-pixel differences (AA coverage).
	CatAntiAliasing
	// Texture: high-frequency interior detail differences (patterns/noise).
	CatTexture
	// Color: interior differences with stable structure (tone/balance shift).
	CatColor
)

// String returns the stable lowercase name used in reports and file names.
func (c Category) String() string {
	switch c {
	case CatGeometry:
		return "geometry"
	case CatAntiAliasing:
		return "antialiasing"
	case CatTexture:
		return "texture"
	case CatColor:
		return "color"
	default:
		return "none"
	}
}

// Channel metrics for one color channel at one pyramid level.
type ChannelMetric struct {
	Channel  string  `json:"channel"`
	MAE      float64 `json:"mae"`      // mean absolute error, 0..255
	RMSE     float64 `json:"rmse"`     // root mean square error, 0..255
	Max      float64 `json:"max"`      // largest absolute error, 0..255
	BadPct   float64 `json:"badPct"`   // percent of pixels over PixelThreshold
	MeanBias float64 `json:"meanBias"` // signed mean (current-golden), 0..255
}

// LevelMetrics describes comparison results at one pyramid resolution.
type LevelMetrics struct {
	Level     int              `json:"level"`
	Width     int              `json:"width"`
	Height    int              `json:"height"`
	Channels  [3]ChannelMetric `json:"channels"`
	MeanRGB   float64          `json:"meanRgbDistance"`
	BadPixels int              `json:"badPixels"`
	BadPct    float64          `json:"badPct"`
	CatPixels [5]int           `json:"categoryPixels"`
	CatPct    [5]float64       `json:"categoryPct"`
}

// Region is a connected component of differing pixels at base resolution.
type Region struct {
	ID       int             `json:"id"`
	Category Category        `json:"category"`
	Label    string          `json:"label"`
	Pixels   int             `json:"pixels"`
	Bounds   image.Rectangle `json:"bounds"`
	Centroid [2]float64      `json:"centroid"`
	MeanRgb  float64         `json:"meanRgbDistance"`
	MaxRgb   float64         `json:"maxRgbDistance"`
	CatMix   map[string]int  `json:"categoryMix"`
}

// Thresholds control classification and pass/fail verdicts. All distance
// values are 0..255 color-space units.
type Thresholds struct {
	// PixelThreshold: RGB distance above which a pixel counts as different.
	PixelThreshold float64 `json:"pixelThreshold"`
	// EdgeWidth: radius (px) around edges used for geometry/AA attribution.
	EdgeWidth int `json:"edgeWidth"`
	// AAMaxDiff: edge differences below this are anti-aliasing, above geometry.
	AAMaxDiff float64 `json:"aaMaxDiff"`
	// TextureVar: local-variance level that marks an interior region textured.
	TextureVar float64 `json:"textureVar"`
	// TextureWindow: square window radius for local variance.
	TextureWindow int `json:"textureWindow"`
	// BadPctFail: overall bad-pixel percentage that fails the comparison.
	BadPctFail float64 `json:"badPctFail"`
	// CatPctFail: per-category bad-pixel percentage that fails that category.
	CatPctFail map[string]float64 `json:"catPctFail"`
}

// DefaultThresholds returns the tuned defaults used when zero values are given.
func DefaultThresholds() Thresholds {
	return Thresholds{
		PixelThreshold: 18,
		EdgeWidth:      2,
		AAMaxDiff:      55,
		TextureVar:     90,
		TextureWindow:  3,
		BadPctFail:     1.0,
		CatPctFail: map[string]float64{
			"geometry":     0.5,
			"antialiasing": 2.0,
			"texture":      1.5,
			"color":        1.5,
		},
	}
}
