package upscale

import "math"

// NeighborhoodConfig controls color-and-coverage weighted magnification. It
// does not use the depth guide: nearby samples only contribute when their
// color is close to the local anchor and their coverage does not collapse.
type NeighborhoodConfig struct {
	Radius       int
	SpatialSigma float64
	ColorSigma   float64
	AlphaSigma   float64
}

// DefaultNeighborhoodConfig is a compact bilateral kernel for 2x upsampling.
func DefaultNeighborhoodConfig() NeighborhoodConfig {
	return NeighborhoodConfig{
		Radius:       1,
		SpatialSigma: 1.20,
		ColorSigma:   0.20,
		AlphaSigma:   0.20,
	}
}

// NeighborhoodWeighted magnifies using a local color-similarity kernel. The
// strongest, nearest opaque sample acts as the anchor. Background samples that
// differ in color or coverage receive negligible weight, while output alpha is
// bilinear and therefore retains fractional edge coverage.
func NeighborhoodWeighted(src *Frame, scale int, cfg NeighborhoodConfig) *Frame {
	cfg = cfg.withDefaults()
	dst := newOutput(src, scale)
	for y := 0; y < dst.Height; y++ {
		sy := targetCoord(y, scale)
		for x := 0; x < dst.Width; x++ {
			sx := targetCoord(x, scale)
			i := dst.Index(x, y)
			base := bilinear(src, sx, sy)
			dst.Pixels[i] = neighborhoodColor(src, sx, sy, base, cfg)
			dst.Depth[i] = nearestDepth(src, sx, sy)
		}
	}
	return dst
}

func neighborhoodColor(src *Frame, sx, sy float64, fallback Color, cfg NeighborhoodConfig) Color {
	anchor, ok := neighborhoodAnchor(src, sx, sy, cfg)
	if !ok {
		return fallback
	}
	minX := maxInt(0, int(math.Floor(sx))-cfg.Radius+1)
	maxX := minInt(src.Width-1, int(math.Floor(sx))+cfg.Radius)
	minY := maxInt(0, int(math.Floor(sy))-cfg.Radius+1)
	maxY := minInt(src.Height-1, int(math.Floor(sy))+cfg.Radius)

	inv2S2 := 1 / (2 * cfg.SpatialSigma * cfg.SpatialSigma)
	inv2C2 := 1 / (2 * cfg.ColorSigma * cfg.ColorSigma)
	inv2A2 := 1 / (2 * cfg.AlphaSigma * cfg.AlphaSigma)
	var sumR, sumG, sumB, sumA, weightSum float64
	for yy := minY; yy <= maxY; yy++ {
		for xx := minX; xx <= maxX; xx++ {
			c := src.At(xx, yy)
			if c.A <= 1e-8 {
				continue
			}
			dr := c.R - anchor.R
			dg := c.G - anchor.G
			db := c.B - anchor.B
			colorDist2 := dr*dr + dg*dg + db*db
			alphaDiff := c.A - anchor.A
			dx := float64(xx) - sx
			dy := float64(yy) - sy
			ws := math.Exp(-(dx*dx + dy*dy) * inv2S2)
			wc := math.Exp(-colorDist2 * inv2C2)
			wa := math.Exp(-(alphaDiff * alphaDiff) * inv2A2)
			w := ws * wc * wa * c.A
			if w <= 1e-12 {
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

func neighborhoodAnchor(src *Frame, sx, sy float64, cfg NeighborhoodConfig) (Color, bool) {
	nx := int(math.Floor(clamp(sx, 0, float64(src.Width-1)) + 0.5))
	ny := int(math.Floor(clamp(sy, 0, float64(src.Height-1)) + 0.5))
	nx = minInt(maxInt(nx, 0), src.Width-1)
	ny = minInt(maxInt(ny, 0), src.Height-1)
	anchor := src.At(nx, ny)
	if anchor.A > 1e-6 {
		return anchor, true
	}

	// A transparent nearest sample can occur just outside a soft edge. Pick
	// the most covered nearby sample so the RGB edge still has a stable guide.
	minX := maxInt(0, nx-cfg.Radius)
	maxX := minInt(src.Width-1, nx+cfg.Radius)
	minY := maxInt(0, ny-cfg.Radius)
	maxY := minInt(src.Height-1, ny+cfg.Radius)
	for yy := minY; yy <= maxY; yy++ {
		for xx := minX; xx <= maxX; xx++ {
			c := src.At(xx, yy)
			if c.A > anchor.A {
				anchor = c
			}
		}
	}
	return anchor, anchor.A > 1e-6
}

func (c NeighborhoodConfig) withDefaults() NeighborhoodConfig {
	if c.Radius <= 0 {
		c.Radius = 1
	}
	if c.SpatialSigma <= 0 {
		c.SpatialSigma = 1.20
	}
	if c.ColorSigma <= 0 {
		c.ColorSigma = 0.20
	}
	if c.AlphaSigma <= 0 {
		c.AlphaSigma = 0.20
	}
	return c
}
