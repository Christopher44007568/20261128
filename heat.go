package main

import (
	"image"
	"image/color"
	"math"
)

func coverageDiff(a, truth []float64) []float64 {
	n := min(len(a), len(truth))
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		out[i] = math.Abs(a[i] - truth[i])
	}
	return out
}

func mae(a, b []float64) float64 {
	n := min(len(a), len(b))
	if n == 0 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += math.Abs(a[i] - b[i])
	}
	return sum / float64(n)
}

func rmse(a, b []float64) float64 {
	n := min(len(a), len(b))
	if n == 0 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		d := a[i] - b[i]
		sum += d * d
	}
	return math.Sqrt(sum / float64(n))
}

func heatColor(t float64) color.RGBA {
	type stop struct {
		t       float64
		r, g, b uint8
	}
	stops := []stop{
		{0.00, 25, 31, 132},
		{0.20, 38, 63, 190},
		{0.42, 91, 52, 153},
		{0.62, 205, 61, 52},
		{0.80, 249, 137, 31},
		{1.00, 255, 247, 190},
	}
	t = clamp(t, 0, 1)
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].t {
			a, b := stops[i-1], stops[i]
			f := (t - a.t) / (b.t - a.t)
			return color.RGBA{
				R: uint8(clamp(mix(float64(a.r), float64(b.r), f), 0, 255)),
				G: uint8(clamp(mix(float64(a.g), float64(b.g), f), 0, 255)),
				B: uint8(clamp(mix(float64(a.b), float64(b.b), f), 0, 255)),
				A: 255,
			}
		}
	}
	return color.RGBA{255, 247, 190, 255}
}

func heatImage(values []float64, w, h int, maxValue float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, v := range values {
		if i >= w*h {
			break
		}
		t := 0.0
		if maxValue > 1e-12 {
			t = v / maxValue
		}
		img.SetRGBA(i%w, i/w, heatColor(t))
	}
	return img
}

func varianceMap(frames [][]float64, w, h int) ([]float64, float64) {
	if len(frames) == 0 {
		return make([]float64, w*h), 0
	}
	n := float64(len(frames))
	mean := make([]float64, w*h)
	for _, f := range frames {
		for i := 0; i < len(mean) && i < len(f); i++ {
			mean[i] += f[i]
		}
	}
	for i := range mean {
		mean[i] /= n
	}
	out := make([]float64, w*h)
	for _, f := range frames {
		for i := range out {
			if i >= len(f) {
				continue
			}
			d := f[i] - mean[i]
			out[i] += d * d
		}
	}
	avg := 0.0
	for i := range out {
		out[i] /= n
		avg += out[i]
	}
	avg /= float64(len(out))
	return out, avg
}

func hardFlipRate(frames [][]float64, w, h int) float64 {
	if len(frames) < 2 {
		return 0
	}
	flips, total := 0, 0
	for f := 1; f < len(frames); f++ {
		for i := 0; i < w*h; i++ {
			a, b := frames[f-1][i], frames[f][i]
			hardA := a <= 1e-9 || a >= 1-1e-9
			hardB := b <= 1e-9 || b >= 1-1e-9
			if hardA && hardB && ((a <= 1e-9) != (b <= 1e-9)) {
				flips++
			}
			total++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(flips) / float64(total)
}

func coverageMass(cov []float64, mask func(i int, v float64) bool) float64 {
	sum := 0.0
	for i, v := range cov {
		if mask(i, v) {
			sum += v
		}
	}
	return sum
}
