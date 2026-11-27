package tonecurve

// Rec. 709 luma coefficients used to define "lightness" in gamma space.
const (
	lumaR = 0.2126
	lumaG = 0.7152
	lumaB = 0.0722
)

// Luma returns the weighted luminance of a normalized RGB triple in [0,1].
func Luma(r, g, b float64) float64 {
	return lumaR*r + lumaG*g + lumaB*b
}

// AdjustRGB applies a tone curve while preserving hue and saturation.
//
// The curve acts on luma only: the new luma L' = curve(L) defines a gain, and
// the same gain scales every channel. Ratios between channels are retained, so
// the hue does not shift. A neutral pixel (r == g == b) maps to the same value
// in all channels and therefore never takes on a color cast.
//
// When the gain would push a channel past [0,1] (only possible for bright
// highlights on saturated colors) the excess/deficit is redistributed into the
// remaining channels without changing the target luma, keeping the result in
// gamut instead of hard-clipping the hue.
func AdjustRGB(curve *Curve, r, g, b float64) (or, og, ob float64) {
	r = clamp01(r)
	g = clamp01(g)
	b = clamp01(b)
	luma := Luma(r, g, b)
	target := curve.Apply(luma)

	if luma < 1e-12 {
		// Black stays black; no chroma information exists at zero light.
		return target, target, target
	}
	gain := target / luma
	if gain <= 1 {
		// Scaling down can never leave [0,1] for an in-gamut input.
		return r * gain, g * gain, b * gain
	}
	return fitGamut(r, g, b, luma, target, gain)
}

// fitGamut scales channels up toward the target luma and folds any overflow
// into the non-clipping channels. Fully saturated primaries cannot reach an
// arbitrary brighter luma (no headroom exists), in which case the result
// saturates gracefully instead of leaving gamut or shifting the hue hard.
func fitGamut(r, g, b, luma, target, gain float64) (or, og, ob float64) {
	scaled := [3]float64{r * gain, g * gain, b * gain}
	coeff := [3]float64{lumaR, lumaG, lumaB}

	overflowLuma := 0.0
	for i := range scaled {
		if scaled[i] > 1 {
			overflowLuma += coeff[i] * (scaled[i] - 1)
			scaled[i] = 1
		}
	}
	avail := 0.0
	for i := range scaled {
		if scaled[i] < 1 {
			avail += coeff[i] * (1 - scaled[i])
		}
	}
	if avail > 0 {
		// Greedily refill the clipped luma using each channel's headroom.
		// coeff*delta bookkeeping guarantees the exact amount is restored
		// while every channel stays inside [0,1].
		remaining := mathMin(overflowLuma, avail)
		for i := range scaled {
			if scaled[i] < 1 && remaining > 0 {
				headroom := 1 - scaled[i]
				delta := mathMin(headroom, remaining/coeff[i])
				scaled[i] += delta
				remaining -= coeff[i] * delta
			}
		}
	}
	return scaled[0], scaled[1], scaled[2]
}

func mathMin(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
