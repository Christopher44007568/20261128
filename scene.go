package shotpack

import (
	"fmt"
	"math"
)

const (
	DemoSceneID = "studio-chart-v1"
)

// Scene is a deterministic, scene-referred linear-light test chart. It is
// deliberately independent of any exposure setting.
type Scene struct {
	Width       int
	Height      int
	ID          string
	Description string
}

func NewDemoScene(width, height int) (*Scene, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("scene dimensions must be positive, got %dx%d", width, height)
	}
	if width > 16384 || height > 16384 {
		return nil, fmt.Errorf("scene dimensions %dx%d exceed the 16384 pixel limit", width, height)
	}
	return &Scene{
		Width:  width,
		Height: height,
		ID:     DemoSceneID,
		Description: "neutral studio wall, tiled floor, color checker, gray ramp, " +
			"soft highlight, and a skin-tone reference patch",
	}, nil
}

func (s *Scene) Metadata() SceneMetadata {
	return SceneMetadata{
		ID:           s.ID,
		Description:  s.Description,
		Width:        s.Width,
		Height:       s.Height,
		RadianceUnit: "relative scene-referred linear radiance (reference white = 1.0)",
	}
}

// RadianceAt returns the scene linear RGB values at one pixel. Coordinates are
// in pixels with the origin at the top-left.
func (s *Scene) RadianceAt(x, y int) [3]float64 {
	u := (float64(x) + 0.5) / float64(s.Width)
	v := (float64(y) + 0.5) / float64(s.Height)

	rgb := wallColor(u, v)
	if v >= 0.70 {
		rgb = floorColor(u, v)
	}
	if panel, ok := chartColor(u, v); ok {
		rgb = panel
	}
	if ramp, ok := grayRampColor(u, v); ok {
		rgb = ramp
	}
	if skin, ok := skinPatchColor(u, v); ok {
		rgb = skin
	}

	dx := u - 0.82
	dy := (v - 0.20) * float64(s.Height) / float64(s.Width)
	glow := math.Exp(-(dx*dx + dy*dy) / 0.004)
	rgb[0] += 0.85 * glow
	rgb[1] += 0.78 * glow
	rgb[2] += 0.64 * glow
	return rgb
}

func wallColor(u, v float64) [3]float64 {
	gradient := 0.055 + 0.20*(1-v)
	vignette := 1 - 0.18*math.Pow((u-0.5)*1.6, 2)
	n := gradient * vignette
	return [3]float64{n * 0.98, n, n * 1.04}
}

func floorColor(u, v float64) [3]float64 {
	tile := int(math.Floor((u-0.5)*18)) + int(math.Floor((v-0.70)*24))
	level := 0.095
	if tile%2 == 0 {
		level = 0.18
	}
	perspective := 1 - 0.22*(v-0.70)/0.30
	n := level * perspective
	return [3]float64{n, n * 1.01, n * 1.03}
}

func chartColor(u, v float64) (color [3]float64, inside bool) {
	const (
		left   = 0.075
		right  = 0.555
		top    = 0.205
		bottom = 0.705
	)
	if u < left || u >= right || v < top || v >= bottom {
		return color, false
	}
	border := 0.012
	if u < left+border || u >= right-border || v < top+border || v >= bottom-border {
		return [3]float64{0.018, 0.018, 0.018}, true
	}

	cols, rows := 6, 4
	cu := int((u - left - border) / ((right - left - 2*border) / float64(cols)))
	cv := int((v - top - border) / ((bottom - top - 2*border) / float64(rows)))
	if cu < 0 {
		cu = 0
	} else if cu >= cols {
		cu = cols - 1
	}
	if cv < 0 {
		cv = 0
	} else if cv >= rows {
		cv = rows - 1
	}

	patches := [4][6][3]float64{
		{
			{0.36, 0.20, 0.12}, {0.62, 0.40, 0.29}, {0.18, 0.29, 0.46},
			{0.16, 0.38, 0.20}, {0.40, 0.21, 0.45}, {0.12, 0.42, 0.47},
		},
		{
			{0.70, 0.20, 0.20}, {0.74, 0.42, 0.15}, {0.80, 0.67, 0.16},
			{0.22, 0.54, 0.22}, {0.20, 0.30, 0.64}, {0.56, 0.26, 0.58},
		},
		{
			{0.020, 0.020, 0.020}, {0.045, 0.045, 0.045}, {0.090, 0.090, 0.090},
			{0.180, 0.180, 0.180}, {0.360, 0.360, 0.360}, {0.720, 0.720, 0.720},
		},
		{
			{0.60, 0.44, 0.35}, {0.72, 0.54, 0.43}, {0.38, 0.27, 0.21},
			{0.23, 0.15, 0.11}, {0.12, 0.085, 0.065}, {0.88, 0.88, 0.88},
		},
	}
	p := patches[cv][cu]
	return [3]float64{p[0], p[1], p[2]}, true
}

func grayRampColor(u, v float64) (color [3]float64, inside bool) {
	const (
		left   = 0.605
		right  = 0.925
		top    = 0.225
		bottom = 0.555
	)
	if u < left || u >= right || v < top || v >= bottom {
		return color, false
	}
	step := int((u - left) / ((right - left) / 6.0))
	if step < 0 {
		step = 0
	} else if step > 5 {
		step = 5
	}
	levels := [6]float64{0.015, 0.035, 0.070, 0.140, 0.280, 0.560}
	n := levels[step]
	return [3]float64{n, n, n}, true
}

func skinPatchColor(u, v float64) (color [3]float64, inside bool) {
	const (
		left   = 0.625
		right  = 0.905
		top    = 0.600
		bottom = 0.675
	)
	if u < left || u >= right || v < top || v >= bottom {
		return color, false
	}
	return [3]float64{0.47, 0.31, 0.24}, true
}
