package imagediff

import (
	"image"
)

// categoryColor is the legend/overlay color per error source.
var categoryColor = [5][3]uint8{
	CatNone:         {80, 80, 80},
	CatGeometry:     {255, 64, 64},   // red: structural displacement
	CatAntiAliasing: {255, 184, 32},  // amber: edge coverage
	CatTexture:      {80, 200, 255},  // cyan: high-frequency detail
	CatColor:        {120, 255, 120}, // green: tone/balance shift
}

// nrgbaCanvas is a tiny drawing wrapper over an NRGBA image.
type nrgbaCanvas struct{ img *image.NRGBA }

func newCanvas(w, h int) *nrgbaCanvas {
	return &nrgbaCanvas{img: image.NewNRGBA(image.Rect(0, 0, w, h))}
}

func (c *nrgbaCanvas) set(x, y int, col [3]uint8) {
	if x < 0 || y < 0 || x >= c.img.Bounds().Dx() || y >= c.img.Bounds().Dy() {
		return
	}
	i := c.img.PixOffset(x, y)
	c.img.Pix[i], c.img.Pix[i+1], c.img.Pix[i+2], c.img.Pix[i+3] =
		col[0], col[1], col[2], 255
}

func (c *nrgbaCanvas) get(x, y int) [3]uint8 {
	i := c.img.PixOffset(x, y)
	return [3]uint8{c.img.Pix[i], c.img.Pix[i+1], c.img.Pix[i+2]}
}

// fillRect paints a solid rectangle (clipped to bounds).
func (c *nrgbaCanvas) fillRect(r image.Rectangle, col [3]uint8) {
	b := c.img.Bounds()
	r = r.Intersect(b)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c.set(x, y, col)
		}
	}
}

// drawRect renders a one-pixel outline.
func (c *nrgbaCanvas) drawRect(r image.Rectangle, col [3]uint8) {
	for x := r.Min.X; x < r.Max.X; x++ {
		c.set(x, r.Min.Y, col)
		c.set(x, r.Max.Y-1, col)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		c.set(r.Min.X, y, col)
		c.set(r.Max.X-1, y, col)
	}
}

func blend(dst [3]uint8, src [3]uint8, alpha float64) [3]uint8 {
	var out [3]uint8
	for k := 0; k < 3; k++ {
		v := float64(dst[k])*(1-alpha) + float64(src[k])*alpha
		out[k] = clamp8(v)
	}
	return out
}

// RenderHeatmap draws the reference image dimmed to 45% as context, overlays
// every differing pixel in its category color (alpha scaled by error
// magnitude), outlines the labeled regions and adds a legend.
func RenderHeatmap(golden, current *image.NRGBA, d *diffBuffer,
	t Thresholds, regions []Region) *image.NRGBA {

	w, h := d.w, d.h
	c := newCanvas(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			gr, gg, gb := pixel(golden, x, y)
			base := [3]uint8{gr, gg, gb}
			if d.bad[idx] {
				intensity := (d.dist[idx] - t.PixelThreshold) /
					(255 - t.PixelThreshold)
				intensity = clampF(intensity, 0.25, 1)
				base = blend(base, categoryColor[d.cat[idx]], 0.35+0.45*intensity)
			} else {
				base = blend(base, [3]uint8{0, 0, 0}, 0.55)
			}
			c.set(x, y, base)
		}
	}
	for _, r := range regions {
		c.drawRect(r.Bounds, categoryColor[r.Category])
	}
	drawLegend(c, len(regions))
	return c.img
}

func drawLegend(c *nrgbaCanvas, regionTotal int) {
	entries := []struct {
		tag string
		cat Category
	}{
		{"G:GEOMETRY", CatGeometry},
		{"A:ANTIALIAS", CatAntiAliasing},
		{"T:TEXTURE", CatTexture},
		{"C:COLOR", CatColor},
	}
	scale := 1
	boxW := 14
	lineH := 12
	panelW := 134
	panelH := 8 + lineH*(len(entries)+1)
	x0 := c.img.Bounds().Dx() - panelW - 4
	c.fillRect(image.Rect(x0, 4, x0+panelW, 4+panelH), [3]uint8{16, 16, 16})
	y := 8
	for _, e := range entries {
		c.fillRect(image.Rect(x0+5, y+1, x0+5+boxW, y+10), categoryColor[e.cat])
		drawText(c, x0+5+boxW+4, y+2, scale, e.tag, [3]uint8{235, 235, 235})
		y += lineH
	}
	drawText(c, x0+5, y, scale,
		"REGIONS:"+itoa(regionTotal), [3]uint8{200, 200, 200})
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
