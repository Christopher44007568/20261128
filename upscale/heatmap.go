package upscale

import "math"

// ErrorHeatmap turns an ErrorMap into an opaque false-color image. Low errors
// are nearly black; medium errors are orange and the largest errors are pale
// yellow. The returned frame has no depth guide.
func ErrorHeatmap(e *ErrorMap, gain float64) *Frame {
	if gain <= 0 {
		gain = 1
	}
	out := NewFrame(e.Width, e.Height)
	for i, err := range e.Pixel {
		t := clamp(math.Sqrt(clamp(err*gain, 0, 1)), 0, 1)
		out.Pixels[i] = heatColor(t)
	}
	return out
}

func heatColor(t float64) Color {
	switch {
	case t < 0.33:
		u := t / 0.33
		return Color{R: 0.015 + 0.42*u, G: 0.025 + 0.09*u, B: 0.045 + 0.015*u, A: 1}
	case t < 0.70:
		u := (t - 0.33) / 0.37
		return Color{R: 0.435 + 0.50*u, G: 0.115 + 0.43*u, B: 0.060 + 0.02*u, A: 1}
	default:
		u := (t - 0.70) / 0.30
		return Color{R: 0.935 + 0.065*u, G: 0.545 + 0.40*u, B: 0.080 + 0.78*u, A: 1}
	}
}
