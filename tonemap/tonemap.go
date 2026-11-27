package tonemap

import (
	"image"
	"image/color"
	"math"

	"pfmtool/pfm"
)

// Options controls the display mapping. HDR values themselves are never
// modified: mapping only affects the 8-bit preview raster.
type Options struct {
	// Exposure scales scene radiance before the Reinhard operator.
	Exposure float64
	// Gamma for display encoding; 2.2 is a typical default.
	Gamma float64
	// NaNColor is used for every channel-NaN pixel.
	NaNColor color.RGBA
	// MarkHighlights tints pixels whose physical value exceeds 1 red so
	// highlights remain visually distinguishable without clipping.
	MarkHighlights bool
}

// DefaultOptions returns a conventional display configuration.
func DefaultOptions() Options {
	return Options{
		Exposure:       1,
		Gamma:          2.2,
		NaNColor:       color.RGBA{R: 255, G: 0, B: 255, A: 255},
		MarkHighlights: true,
	}
}

// Render maps an HDR image to an 8-bit RGBA preview. Pixels with NaN use the
// dedicated NaN color; finite values including >1 highlights pass through the
// Reinhard operator and are never truncated before mapping.
func Render(im *pfm.Image, opts Options) *image.RGBA {
	if opts.Gamma <= 0 {
		opts.Gamma = 2.2
	}
	if opts.Exposure <= 0 {
		opts.Exposure = 1
	}
	out := image.NewRGBA(image.Rect(0, 0, im.Width, im.Height))
	for y := 0; y < im.Height; y++ {
		for x := 0; x < im.Width; x++ {
			if im.IsNaN(x, y) {
				out.SetRGBA(x, y, opts.NaNColor)
				continue
			}
			base := (y*im.Width + x) * int(im.Channels)
			if im.Channels == pfm.Grayscale {
				v := reinhard(float64(im.Pix[base]) * opts.Exposure)
				c := encodeGamma(v, opts.Gamma)
				out.SetRGBA(x, y, color.RGBA{R: c, G: c, B: c, A: 255})
			} else {
				highlight := opts.MarkHighlights && maxChannel(im.Pix[base:base+3]) > 1
				cols := [3]uint8{}
				for c := 0; c < 3; c++ {
					v := reinhard(float64(im.Pix[base+c]) * opts.Exposure)
					cols[c] = encodeGamma(v, opts.Gamma)
				}
				px := color.RGBA{R: cols[0], G: cols[1], B: cols[2], A: 255}
				if highlight {
					px = blend(px, color.RGBA{R: 255, G: 0, B: 0, A: 255}, 0.35)
				}
				out.SetRGBA(x, y, px)
			}
		}
	}
	return out
}

// reinhard applies the bounded global operator v/(1+v). Negative radiance is
// treated as black; the physical HDR buffer is left untouched.
func reinhard(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, -1) || v <= 0 {
		return 0
	}
	if math.IsInf(v, 1) {
		return 1
	}
	return v / (1 + v)
}

func encodeGamma(v, gamma float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(math.Round(255 * math.Pow(v, 1/gamma)))
}

func maxChannel(v []float32) float32 {
	m := v[0]
	for _, c := range v[1:] {
		if c > m {
			m = c
		}
	}
	return m
}

func blend(dst, src color.RGBA, t float64) color.RGBA {
	mix := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a)*(1-t) + float64(b)*t))
	}
	return color.RGBA{R: mix(dst.R, src.R), G: mix(dst.G, src.G), B: mix(dst.B, src.B), A: 255}
}
