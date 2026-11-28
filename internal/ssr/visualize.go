package ssr

import (
	"image"
	"image/color"
)

// Palette used by the fallback mask. Each category has a distinct hue.
var (
	maskHit       = color.RGBA{26, 178, 165, 255} // teal: SSR accepted
	maskOffScreen = color.RGBA{255, 159, 28, 255} // amber: ray left screen
	maskThickness = color.RGBA{239, 71, 111, 255} // red: thickness guard
	maskMaxSteps  = color.RGBA{120, 92, 200, 255} // violet: budget exhausted
	maskBehind    = color.RGBA{94, 114, 128, 255} // gray: behind camera
	maskNonRefl   = color.RGBA{33, 38, 45, 255}   // dark: non reflective/sky
	maskGuardMark = color.RGBA{255, 240, 90, 255} // yellow guard marker
	white         = color.RGBA{235, 238, 242, 255}
	darkPanel     = color.RGBA{18, 21, 27, 235}
)

// ReflectionView shows the resolved reflection buffer; environment fallback
// pixels keep their procedural environment color so the boundary is visible.
func ReflectionView(f *Frame) *image.RGBA {
	return ImageFromBuffer(f.Reflection, f.W, f.H)
}

// MaskView renders the color-coded fallback mask. A small hatching overlay is
// applied on fallback regions and thickness-guard pixels get a yellow mark.
func MaskView(f *Frame) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := y*f.W + x
			c := reasonColor(f.MaskReason[i])
			setPx(img, x, y, c)
			if f.MaskReason[i] != FallbackNone && f.MaskReason[i] != FallbackNonReflect && (x+y)%8 < 2 {
				setPx(img, x, y, shadeColor(c, 1.35))
			}
			if f.GuardPixels[i] && (x+y)%4 == 0 {
				setPx(img, x, y, maskGuardMark)
			}
		}
	}
	return img
}

func reasonColor(reason int) color.RGBA {
	switch reason {
	case FallbackNone:
		return maskHit
	case FallbackOffScreen:
		return maskOffScreen
	case FallbackThickness:
		return maskThickness
	case FallbackMaxSteps:
		return maskMaxSteps
	case FallbackBehindCam:
		return maskBehind
	default:
		return maskNonRefl
	}
}

func shadeColor(c color.RGBA, k float64) color.RGBA {
	scale := func(v uint8) uint8 {
		r := int(float64(v) * k)
		if r > 255 {
			r = 255
		}
		return uint8(r)
	}
	return color.RGBA{scale(c.R), scale(c.G), scale(c.B), 255}
}

// ConfidenceView maps the scalar confidence to a blue -> cyan -> green ->
// yellow -> red heat scale. Zero confidence is dark.
func ConfidenceView(f *Frame) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	for i, conf := range f.Confidence {
		setPx(img, i%f.W, i/f.W, heatColor(conf))
	}
	return img
}

func heatColor(t float64) color.RGBA {
	if t <= 0 {
		return color.RGBA{24, 26, 32, 255}
	}
	stops := []color.RGBA{
		{40, 70, 160, 255},
		{30, 160, 200, 255},
		{60, 190, 90, 255},
		{240, 200, 60, 255},
		{235, 80, 70, 255},
	}
	p := t * float64(len(stops)-1)
	lo := int(p)
	if lo >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	frac := p - float64(lo)
	a, b := stops[lo], stops[lo+1]
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*frac),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*frac),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*frac),
		A: 255,
	}
}

// CompositeView returns the final shaded frame with an optional fallback-range
// overlay: fallback reflective pixels get translucent amber hatch so the UI
// explicitly shows where SSR handed back to the environment.
func CompositeView(f *Frame, overlay bool) *image.RGBA {
	img := ImageFromBuffer(f.Composite, f.W, f.H)
	if !overlay {
		return img
	}
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := y*f.W + x
			reason := f.MaskReason[i]
			if reason == FallbackNone || reason == FallbackNonReflect {
				continue
			}
			if (x+y)%10 < 3 {
				base := img.RGBAAt(x, y)
				setPx(img, x, y, blendRGBA(base, maskOffScreen, 0.45))
			}
			if f.GuardPixels[i] && (x+y)%5 == 0 {
				setPx(img, x, y, maskGuardMark)
			}
		}
	}
	return img
}

func blendRGBA(a, b color.RGBA, t float64) color.RGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x) + (float64(y)-float64(x))*t)
	}
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}
