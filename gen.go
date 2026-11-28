package main

import (
	"math"
	"math/rand"
)

// GenScene builds a synthetic HDR test scene: a vertical sky gradient,
// a bright "sun" blob, sinusoidal detail, then injects NaN, Inf,
// negative and super-bright defects.
func GenScene(w, h int, seed int64) *FloatImage {
	img := NewFloatImage(w, h, true)
	sunX, sunY := 0.68*float64(w), 0.30*float64(h)
	sunR := 0.16 * float64(h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fx, fy := float64(x), float64(y)
			t := fy / float64(h)
			dx, dy := fx-sunX, fy-sunY
			sun := 40 * math.Exp(-(dx*dx+dy*dy)/(2*sunR*sunR))
			wave := 0.15 * (1 + math.Sin(fx*0.11)*math.Sin(fy*0.07))
			r := 0.05 + 1.2*(1-t) + sun + wave
			g := 0.08 + 0.9*(1-t) + 0.9*sun + wave
			b := 0.15 + 0.6*t + 0.5*sun + wave
			img.SetBits(x, y, 0, math.Float32bits(float32(r)))
			img.SetBits(x, y, 1, math.Float32bits(float32(g)))
			img.SetBits(x, y, 2, math.Float32bits(float32(b)))
		}
	}

	rng := rand.New(rand.NewSource(seed))
	n := w * h

	// Scattered NaN pixels (~0.4%).
	for i := 0; i < n/250; i++ {
		x, y := rng.Intn(w), rng.Intn(h)
		c := rng.Intn(3)
		img.SetBits(x, y, c, 0x7fc00000) // quiet NaN
	}
	// A few +Inf samples.
	for i := 0; i < n/2000+1; i++ {
		x, y := rng.Intn(w), rng.Intn(h)
		img.SetBits(x, y, rng.Intn(3), 0x7f800000)
	}
	// Negative-value rectangle.
	rx, ry := w/8, h*3/5
	for y := ry; y < ry+h/10 && y < h; y++ {
		for x := rx; x < rx+w/6 && x < w; x++ {
			img.SetBits(x, y, 0, math.Float32bits(float32(-0.5-rng.Float64())))
		}
	}
	// Super-bright blob (1e30) away from the sun.
	bx, by := w/4, h/4
	for y := by - 6; y <= by+6; y++ {
		for x := bx - 6; x <= bx+6; x++ {
			if x >= 0 && y >= 0 && x < w && y < h {
				img.SetBits(x, y, 1, math.Float32bits(float32(1e30)))
			}
		}
	}
	return img
}
