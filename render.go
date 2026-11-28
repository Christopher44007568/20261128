package main

import (
	"image"
	"image/color"
	"math"
)

// toneMap applies exposure (in EV), Reinhard compression and gamma.
// Only called for finite, non-negative samples.
func toneMap(v float32, ev float64) uint8 {
	x := float64(v) * math.Exp2(ev)
	if x < 0 {
		x = 0
	}
	x = x / (1 + x)
	x = math.Pow(x, 1.0/2.2)
	if x > 1 {
		x = 1
	}
	return uint8(x*255 + 0.5)
}

// classColors highlights each anomaly class in overlay renders.
var classColors = map[PixClass]color.RGBA{
	ClassNaN:         {255, 0, 255, 255}, // magenta
	ClassInf:         {255, 0, 0, 255},   // red
	ClassNegative:    {0, 255, 255, 255}, // cyan
	ClassSuperBright: {255, 255, 0, 255}, // yellow
}

// RenderToneMapped renders img at the given exposure. Bad pixels (per
// mask, may be nil) are drawn in their class color so anomalies stay
// visible instead of being silently clamped.
func RenderToneMapped(img *FloatImage, ev float64, mask []PixClass) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, img.Width, img.Height))
	ch := img.Channels()
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			if mask != nil && mask[y*img.Width+x] != Good {
				out.SetRGBA(x, y, classColors[mask[y*img.Width+x]])
				continue
			}
			var r, g, b uint8
			if ch == 3 {
				r = toneMap(math.Float32frombits(img.Bits(x, y, 0)), ev)
				g = toneMap(math.Float32frombits(img.Bits(x, y, 1)), ev)
				b = toneMap(math.Float32frombits(img.Bits(x, y, 2)), ev)
			} else {
				r = toneMap(math.Float32frombits(img.Bits(x, y, 0)), ev)
				g, b = r, r
			}
			out.SetRGBA(x, y, color.RGBA{r, g, b, 255})
		}
	}
	return out
}

// RenderOverlay draws the repaired tone-mapped image dimmed to 25%
// with every bad pixel replaced by its class color, so the anomaly
// footprint stands out clearly.
func RenderOverlay(repaired *FloatImage, mask []PixClass, ev float64) *image.RGBA {
	base := RenderToneMapped(repaired, ev, nil)
	for i := 0; i < len(base.Pix); i += 4 {
		base.Pix[i] /= 4
		base.Pix[i+1] /= 4
		base.Pix[i+2] /= 4
	}
	for y := 0; y < repaired.Height; y++ {
		for x := 0; x < repaired.Width; x++ {
			if k := mask[y*repaired.Width+x]; k != Good {
				base.SetRGBA(x, y, classColors[k])
			}
		}
	}
	return base
}

// Downscale box-averages img (linear light) so its width is at most
// maxW. Assumes the image has been repaired (all samples finite).
func Downscale(img *FloatImage, maxW int) *FloatImage {
	if img.Width <= maxW {
		return img.Clone()
	}
	factor := (img.Width + maxW - 1) / maxW
	nw, nh := img.Width/factor, img.Height/factor
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	out := NewFloatImage(nw, nh, img.Color)
	ch := img.Channels()
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			for c := 0; c < ch; c++ {
				var sum float64
				var n int
				for dy := 0; dy < factor; dy++ {
					for dx := 0; dx < factor; dx++ {
						sx, sy := x*factor+dx, y*factor+dy
						if sx >= img.Width || sy >= img.Height {
							continue
						}
						v := float64(math.Float32frombits(img.Bits(sx, sy, c)))
						if v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
							sum += float64(v)
							n++
						}
					}
				}
				if n > 0 {
					out.SetBits(x, y, c, math.Float32bits(float32(sum/float64(n))))
				}
			}
		}
	}
	return out
}

// RenderExposureStrip renders img once per EV and concatenates the
// results horizontally with 2 px separators.
func RenderExposureStrip(img *FloatImage, evs []float64) *image.RGBA {
	const sep = 2
	w := img.Width*len(evs) + sep*(len(evs)-1)
	out := image.NewRGBA(image.Rect(0, 0, w, img.Height))
	for i, ev := range evs {
		tile := RenderToneMapped(img, ev, nil)
		ox := i * (img.Width + sep)
		for y := 0; y < img.Height; y++ {
			for x := 0; x < img.Width; x++ {
				out.SetRGBA(ox+x, y, tile.RGBAAt(x, y))
			}
		}
	}
	return out
}
