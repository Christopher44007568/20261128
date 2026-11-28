package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// upscale resamples a linear-color frame to the target size with a smooth
// 3x3 tent filter, so coarse tiers never expose hard pixel blocks.
func upscale(fr *frame, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	fx := float64(fr.q.width) / float64(w)
	fy := float64(fr.q.height) / float64(h)
	for y := 0; y < h; y++ {
		sy := (float64(y)+0.5)*fy - 0.5
		y0 := int(math.Floor(sy))
		wy := sy - float64(y0)
		for x := 0; x < w; x++ {
			sx := (float64(x)+0.5)*fx - 0.5
			x0 := int(math.Floor(sx))
			wx := sx - float64(x0)
			wx0, wx1, wx2 := tentWeights(wx)
			wy0, wy1, wy2 := tentWeights(wy)
			xw := [3]float64{wx0, wx1, wx2}
			yw := [3]float64{wy0, wy1, wy2}
			c := vec3{}
			for ky := 0; ky < 3; ky++ {
				for kx := 0; kx < 3; kx++ {
					c = c.add(sample(fr, x0+kx-1, y0+ky-1).scale(xw[kx] * yw[ky]))
				}
			}
			setColor(out, x, y, tonemap(c))
		}
	}
	return out
}

// tentWeights returns normalized 3-tap weights for a fractional position.
func tentWeights(t float64) (lo, mid, hi float64) {
	lo = 0.5 * (1 - t) * (1 - t)
	mid = 0.5 + t*(1-t)
	hi = 0.5 * t * t
	sum := lo + mid + hi
	return lo / sum, mid / sum, hi / sum
}

func sample(fr *frame, x, y int) vec3 {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= fr.q.width {
		x = fr.q.width - 1
	}
	if y >= fr.q.height {
		y = fr.q.height - 1
	}
	return fr.pix[y*fr.q.width+x]
}

func setColor(img *image.RGBA, x, y int, c vec3) {
	img.Set(x, y, color.RGBA{
		R: uint8(clamp01(c.x) * 255),
		G: uint8(clamp01(c.y) * 255),
		B: uint8(clamp01(c.z) * 255),
		A: 255,
	})
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// heatColor maps a normalized [0,1] cost to a blue->red scale.
func heatColor(v float64) color.RGBA {
	v = clamp01(v)
	stops := []struct {
		t float64
		c [3]float64
	}{
		{0.0, [3]float64{0.05, 0.10, 0.35}},
		{0.35, [3]float64{0.15, 0.45, 0.75}},
		{0.65, [3]float64{0.95, 0.75, 0.25}},
		{1.0, [3]float64{0.85, 0.15, 0.10}},
	}
	for i := 1; i < len(stops); i++ {
		if v <= stops[i].t {
			a, b := stops[i-1], stops[i]
			k := (v - a.t) / (b.t - a.t)
			return color.RGBA{
				R: uint8(255 * lerp(a.c[0], b.c[0], k)),
				G: uint8(255 * lerp(a.c[1], b.c[1], k)),
				B: uint8(255 * lerp(a.c[2], b.c[2], k)),
				A: 255,
			}
		}
	}
	s := stops[len(stops)-1].c
	return color.RGBA{uint8(255 * s[0]), uint8(255 * s[1]), uint8(255 * s[2]), 255}
}

func colorRGB(r, g, b uint8) color.RGBA { return color.RGBA{r, g, b, 255} }
