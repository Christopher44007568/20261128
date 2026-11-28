package main

import (
	"math"
	"sort"
)

// PixClass describes why a sample is considered bad.
type PixClass int

const (
	Good PixClass = iota
	ClassNaN
	ClassInf
	ClassNegative
	ClassSuperBright
)

func (c PixClass) String() string {
	switch c {
	case ClassNaN:
		return "NaN"
	case ClassInf:
		return "Inf"
	case ClassNegative:
		return "negative"
	case ClassSuperBright:
		return "super-bright"
	}
	return "good"
}

// classifyBits inspects one raw float32 sample.
func classifyBits(bits uint32, maxBright float32) PixClass {
	f := float64(math.Float32frombits(bits))
	switch {
	case math.IsNaN(f):
		return ClassNaN
	case math.IsInf(f, 0):
		return ClassInf
	case f < 0:
		return ClassNegative
	case f > float64(maxBright):
		return ClassSuperBright
	}
	return Good
}

// DetectBad returns a per-pixel mask; a pixel is bad if any channel is
// bad, with priority NaN > Inf > negative > super-bright.
func DetectBad(img *FloatImage, maxBright float32) []PixClass {
	mask := make([]PixClass, img.Width*img.Height)
	ch := img.Channels()
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			worst := Good
			for c := 0; c < ch; c++ {
				if k := classifyBits(img.Bits(x, y, c), maxBright); k > worst {
					worst = k
				}
			}
			mask[y*img.Width+x] = worst
		}
	}
	return mask
}

// CountClasses tallies mask entries per class.
func CountClasses(mask []PixClass) map[PixClass]int {
	out := map[PixClass]int{}
	for _, m := range mask {
		if m != Good {
			out[m]++
		}
	}
	return out
}

// neighborMedian collects good samples around (x,y,c) in expanding
// square rings and returns their median.
func neighborMedian(img *FloatImage, x, y, c int, maxBright float32) (float32, bool) {
	const maxRadius = 8
	for r := 1; r <= maxRadius; r++ {
		var vals []float32
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx == 0 && dy == 0 {
					continue
				}
				nx, ny := x+dx, y+dy
				if nx < 0 || ny < 0 || nx >= img.Width || ny >= img.Height {
					continue
				}
				b := img.Bits(nx, ny, c)
				if classifyBits(b, maxBright) == Good {
					vals = append(vals, math.Float32frombits(b))
				}
			}
		}
		if len(vals) > 0 {
			sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
			return vals[len(vals)/2], true
		}
	}
	return 0, false
}

// Repair replaces every bad sample in img (modified in place) with the
// median of good neighbors, falling back to the per-channel global
// median of good samples. Good samples are never touched.
func Repair(img *FloatImage, mask []PixClass, maxBright float32) {
	ch := img.Channels()

	fallback := make([]float32, ch)
	for c := 0; c < ch; c++ {
		var vals []float32
		for y := 0; y < img.Height; y++ {
			for x := 0; x < img.Width; x++ {
				b := img.Bits(x, y, c)
				if classifyBits(b, maxBright) == Good {
					vals = append(vals, math.Float32frombits(b))
				}
			}
		}
		if len(vals) > 0 {
			sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
			fallback[c] = vals[len(vals)/2]
		}
	}

	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			if mask[y*img.Width+x] == Good {
				continue
			}
			for c := 0; c < ch; c++ {
				if classifyBits(img.Bits(x, y, c), maxBright) == Good {
					continue
				}
				v, ok := neighborMedian(img, x, y, c, maxBright)
				if !ok {
					v = fallback[c]
				}
				img.SetBits(x, y, c, math.Float32bits(v))
			}
		}
	}
}
