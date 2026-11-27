package upscale

import "math"

// DepthConfig controls depth-guided joint filtering. DepthTolerance is the
// maximum depth difference that may contribute to one output pixel. Samples
// across a depth discontinuation are rejected outright rather than merely
// attenuated, preventing a foreground contour from growing a background halo.
type DepthConfig struct {
	Radius         int
	SpatialSigma   float64
	DepthTolerance float64
	ColorSigma     float64
}

// DefaultDepthConfig is tuned for a 2x reconstruction of anti-aliased UI
// layers and thin geometry.
func DefaultDepthConfig() DepthConfig {
	return DepthConfig{
		Radius:         1,
		SpatialSigma:   0.80,
		DepthTolerance: 0.20,
		ColorSigma:     0.14,
	}
}

// DepthGuided performs a joint bilateral magnification whose range kernel is
// the depth guide. Coverage is always taken from bilinear alpha; only the
// straight RGB estimate is depth filtered. As a result partial coverage at a
// transparent edge survives without becoming foreground-colored haze.
func DepthGuided(src *Frame, scale int, cfg DepthConfig) *Frame {
	cfg = cfg.withDefaults()
	dst := newOutput(src, scale)
	for y := 0; y < dst.Height; y++ {
		sy := targetCoord(y, scale)
		for x := 0; x < dst.Width; x++ {
			sx := targetCoord(x, scale)
			i := dst.Index(x, y)
			base := bilinear(src, sx, sy)
			guide := nearestDepth(src, sx, sy)
			dst.Pixels[i] = depthFilteredColor(src, sx, sy, guide, base, cfg)
			dst.Depth[i] = guide
		}
	}
	return dst
}

func depthFilteredColor(src *Frame, sx, sy, guide float64, fallback Color, cfg DepthConfig) Color {
	minX := maxInt(0, int(math.Floor(sx))-cfg.Radius+1)
	maxX := minInt(src.Width-1, int(math.Floor(sx))+cfg.Radius)
	minY := maxInt(0, int(math.Floor(sy))-cfg.Radius+1)
	maxY := minInt(src.Height-1, int(math.Floor(sy))+cfg.Radius)

	var sumR, sumG, sumB, sumA, weightSum float64
	inv2S2 := 1 / (2 * cfg.SpatialSigma * cfg.SpatialSigma)
	inv2C2 := 1 / (2 * cfg.ColorSigma * cfg.ColorSigma)
	for yy := minY; yy <= maxY; yy++ {
		for xx := minX; xx <= maxX; xx++ {
			c := src.At(xx, yy)
			if c.A <= 1e-8 {
				continue
			}
			depthDiff := absFloat(src.DepthAt(xx, yy) - guide)
			if depthDiff > cfg.DepthTolerance {
				continue
			}
			dx := float64(xx) - sx
			dy := float64(yy) - sy
			ws := math.Exp(-(dx*dx + dy*dy) * inv2S2)
			wd := 1 - depthDiff/cfg.DepthTolerance
			dr := c.R - fallback.R
			dg := c.G - fallback.G
			db := c.B - fallback.B
			wc := math.Exp(-(dr*dr + dg*dg + db*db) * inv2C2)
			w := ws * wd * wc * c.A
			if w <= 0 {
				continue
			}
			sumR += c.R * c.A * w
			sumG += c.G * c.A * w
			sumB += c.B * c.A * w
			sumA += c.A * w
			weightSum += w
		}
	}
	if weightSum <= 1e-12 || sumA <= 1e-12 {
		return fallback
	}
	return Color{
		R: clamp(sumR/sumA, 0, 1),
		G: clamp(sumG/sumA, 0, 1),
		B: clamp(sumB/sumA, 0, 1),
		A: fallback.A,
	}
}

func (c DepthConfig) withDefaults() DepthConfig {
	if c.Radius <= 0 {
		c.Radius = 1
	}
	if c.SpatialSigma <= 0 {
		c.SpatialSigma = 0.80
	}
	if c.DepthTolerance <= 0 {
		c.DepthTolerance = 0.20
	}
	if c.ColorSigma <= 0 {
		c.ColorSigma = 0.14
	}
	return c
}
