package main

import (
	"image"
	"math"
)

const (
	// grainHold is how many output frames one grain pattern is held for.
	// Patterns crossfade between holds, so consecutive frames are strongly
	// correlated and the grain reads as texture instead of flicker noise.
	grainHold = 6
	// grainStrength is the peak grain amplitude (fraction of full range).
	grainStrength = 0.07
	// edgeProtectK controls how strongly high-contrast edges (text
	// strokes) suppress grain to preserve readability.
	edgeProtectK = 10.0
)

// channelAmp gives each color channel its own grain amplitude; blue is
// grainier than green, mimicking real film stock behavior.
var channelAmp = [3]float64{1.0, 0.85, 1.25}

// hash4 is a deterministic integer-mix hash -> [0,1). The same
// (x, y, channel, pattern index) always yields the same value, which makes
// frames reproducible and lets "grain off" restore the exact original.
func hash4(x, y, ch, k int) float64 {
	h := uint64(int64(x))*0x9E3779B97F4A7C15 ^
		uint64(int64(y))*0xC2B2AE3D27D4EB4F ^
		uint64(int64(ch))*0x165667B19E3779F9 ^
		uint64(int64(k))*0x27D4EB2F165667C5
	h ^= h >> 33
	h *= 0xFF51AFD7ED558CCD
	h ^= h >> 33
	h *= 0xC4CEB9FE1A85EC53
	h ^= h >> 33
	return float64(h>>11) / float64(uint64(1)<<53)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func smoothstep(t float64) float64 { return t * t * (3 - 2*t) }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// valueNoise is bilinearly interpolated lattice noise, used as a coarse
// octave so grain clumps like film instead of being pure white noise.
func valueNoise(x, y float64, ch, k int) float64 {
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	fx := smoothstep(x - float64(x0))
	fy := smoothstep(y - float64(y0))
	n00 := hash4(x0, y0, ch, k)
	n10 := hash4(x0+1, y0, ch, k)
	n01 := hash4(x0, y0+1, ch, k)
	n11 := hash4(x0+1, y0+1, ch, k)
	return lerp(lerp(n00, n10, fx), lerp(n01, n11, fx), fy)
}

// grainField holds the per-pixel, per-channel grain signal in [-0.5, 0.5]
// for one frame. It depends only on (size, frame), not on image content.
type grainField struct {
	w, h int
	data [3][]float64
}

// newGrainField builds the grain signal for a frame. The temporal seed is
// k = frame/grainHold: within a hold the pattern is frozen, and between
// holds it crossfades smoothly, giving temporally correlated grain.
func newGrainField(w, h, frame int) *grainField {
	g := float64(frame) / float64(grainHold)
	k0 := int(math.Floor(g))
	ft := smoothstep(g - float64(k0))
	gf := &grainField{w: w, h: h}
	for ch := 0; ch < 3; ch++ {
		buf := make([]float64, w*h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				fine0 := hash4(x, y, ch, k0)
				fine1 := hash4(x, y, ch, k0+1)
				coarse0 := valueNoise(float64(x)/2.75, float64(y)/2.75, ch+16, k0)
				coarse1 := valueNoise(float64(x)/2.75, float64(y)/2.75, ch+16, k0+1)
				n0 := 0.55*fine0 + 0.45*coarse0
				n1 := 0.55*fine1 + 0.45*coarse1
				buf[y*w+x] = lerp(n0, n1, ft) - 0.5
			}
		}
		gf.data[ch] = buf
	}
	return gf
}

// lumaMod modulates grain amplitude by luminance: strongest in lower
// midtones, attenuated in deep blacks and blown highlights, with a floor
// so shadows keep visible texture.
func lumaMod(l float64) float64 {
	d := (l - 0.4) / 0.45
	return 0.35 + 0.65*math.Exp(-d*d)
}

func luminanceOf(r, g, b uint8) float64 {
	return (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255
}

// edgeProtect returns a per-pixel factor in (0,1] that suppresses grain
// near high-contrast edges so text stays readable.
func edgeProtect(lum []float64, w, h int) []float64 {
	out := make([]float64, w*h)
	for y := 0; y < h; y++ {
		ym := max(y-1, 0)
		yp := min(y+1, h-1)
		for x := 0; x < w; x++ {
			xm := max(x-1, 0)
			xp := min(x+1, w-1)
			gx := lum[y*w+xp] - lum[y*w+xm]
			gy := lum[yp*w+x] - lum[ym*w+x]
			grad := math.Abs(gx) + math.Abs(gy)
			out[y*w+x] = 1 / (1 + edgeProtectK*grad)
		}
	}
	return out
}

// applyGrain returns a new image with grain applied. The source is never
// mutated; with enabled=false it returns an exact clean copy, so toggling
// the effect off restores the untouched original.
func applyGrain(src *image.RGBA, gf *grainField, enabled bool) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if !enabled {
		copy(dst.Pix, src.Pix)
		return dst
	}
	lum := make([]float64, w*h)
	for i := 0; i < w*h; i++ {
		lum[i] = luminanceOf(src.Pix[4*i], src.Pix[4*i+1], src.Pix[4*i+2])
	}
	prot := edgeProtect(lum, w, h)
	for i := 0; i < w*h; i++ {
		m := grainStrength * lumaMod(lum[i]) * prot[i]
		for ch := 0; ch < 3; ch++ {
			v := float64(src.Pix[4*i+ch])/255 + m*channelAmp[ch]*gf.data[ch][i]
			dst.Pix[4*i+ch] = uint8(clamp01(v)*255 + 0.5)
		}
		dst.Pix[4*i+3] = src.Pix[4*i+3]
	}
	return dst
}

// correlation computes the Pearson correlation of two equal-length signals.
func correlation(a, b []float64) float64 {
	n := float64(len(a))
	var sa, sb, sab, saa, sbb float64
	for i := range a {
		sa += a[i]
		sb += b[i]
		sab += a[i] * b[i]
		saa += a[i] * a[i]
		sbb += b[i] * b[i]
	}
	num := sab - sa*sb/n
	den := math.Sqrt((saa - sa*sa/n) * (sbb - sb*sb/n))
	if den == 0 {
		return 0
	}
	return num / den
}
