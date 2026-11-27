package tonecurve

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
)

// RenderGrayGradient draws a neutral horizontal ramp: each column x holds the
// normalized value x/(width-1), replicated over every row. It is the canonical
// test image because any color cast is immediately visible.
func RenderGrayGradient(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		v := float64(x) / float64(width-1)
		c := color.RGBA{
			R: to8(v), G: to8(v), B: to8(v), A: 255,
		}
		for y := 0; y < height; y++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// RenderCurveOnGradient applies the tone curve to every pixel of a neutral
// gradient through the hue-preserving RGB path.
func RenderCurveOnGradient(curve *Curve, width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		v := float64(x) / float64(width-1)
		r, g, b := AdjustRGB(curve, v, v, v)
		c := color.RGBA{R: to8(r), G: to8(g), B: to8(b), A: 255}
		for y := 0; y < height; y++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// RenderDifference visualizes |adjusted - original| per channel. Differences
// are amplified by gain so subtle junction changes stay visible; the same gain
// is applied to all channels, therefore a neutral input still renders neutral.
// gain is clamped to at least 1.
func RenderDifference(orig, adjusted *image.RGBA, gain float64) *image.RGBA {
	if gain < 1 {
		gain = 1
	}
	b := orig.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			po := orig.RGBAAt(x, y)
			pa := adjusted.RGBAAt(x, y)
			dr := abs8(pa.R, po.R) * gain
			dg := abs8(pa.G, po.G) * gain
			db := abs8(pa.B, po.B) * gain
			out.SetRGBA(x, y, color.RGBA{
				R: clamp8(dr), G: clamp8(dg), B: clamp8(db), A: 255,
			})
		}
	}
	return out
}

// WritePNG encodes an image as PNG using only the standard library.
func WritePNG(w io.Writer, img image.Image) error {
	return png.Encode(w, img)
}

// RenderDifferenceFloat builds a difference map directly from normalized
// float samples rather than quantized 8-bit pixels, then writes it into a
// 16-bit PNG so the smooth shape of the delta is visible without confusing
// 8-bit quantization noise for a junction seam. The three channels receive
// the same gain, so a neutral input stays neutral in the visualization.
func RenderDifferenceFloat(curve *Curve, width, height int, gain float64) *image.NRGBA64 {
	if gain < 1 {
		gain = 1
	}
	img := image.NewNRGBA64(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		v := float64(x) / float64(width-1)
		delta := math.Abs(curve.Apply(v)-v) * gain
		if delta > 1 {
			delta = 1
		}
		lvl := uint16(delta*65535 + 0.5)
		c := color.NRGBA64{R: lvl, G: lvl, B: lvl, A: 65535}
		for y := 0; y < height; y++ {
			img.SetNRGBA64(x, y, c)
		}
	}
	return img
}

func to8(v float64) uint8 {
	return clamp8(v*255 + 0.5)
}

func clamp8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}

func abs8(a, b uint8) float64 {
	if a > b {
		return float64(a - b)
	}
	return float64(b - a)
}
