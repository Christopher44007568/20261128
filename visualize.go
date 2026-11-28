package main

import (
	"image"
	"image/color"
	"math"
)

// shadowMapImage encodes a depth map as grayscale, stretched per map so the
// occluder silhouette is visible regardless of the absolute depth range.
func shadowMapImage(sm *ShadowMap) (*image.RGBA, float64, float64) {
	lo, hi := minMax(sm.Depth)
	if hi-lo < 1e-6 {
		hi = lo + 1
	}
	img := image.NewRGBA(image.Rect(0, 0, sm.Size, sm.Size))
	for i, d := range sm.Depth {
		t := clamp01((d - lo) / (hi - lo))
		// Empty texels sit at the far plane (t=1) and read as white paper;
		// closer occluders read as progressively darker ink.
		g := toByte(1 - 0.92*t)
		img.Pix[i*4+0] = g
		img.Pix[i*4+1] = g
		img.Pix[i*4+2] = g
		img.Pix[i*4+3] = 255
	}
	return img, lo, hi
}

var cascadeTint = [3]color.RGBA{
	{R: 90, G: 200, B: 255, A: 255},
	{R: 120, G: 230, B: 140, A: 255},
	{R: 255, G: 190, B: 90, A: 255},
}

// overlayCascades tints pixels by cascade index while retaining luminance detail.
func overlayCascades(fb *FrameBuffer) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fb.W, fb.H))
	for i, c := range fb.Pix {
		tint := cascadeTint[fb.Cascade[i]]
		lum := clamp01(0.25*c.X + 0.55*c.Y + 0.20*c.Z)
		img.Pix[i*4+0] = toByte(float64(tint.R) / 255 * (0.35 + 0.65*lum))
		img.Pix[i*4+1] = toByte(float64(tint.G) / 255 * (0.35 + 0.65*lum))
		img.Pix[i*4+2] = toByte(float64(tint.B) / 255 * (0.35 + 0.65*lum))
		img.Pix[i*4+3] = 255
	}
	return img
}

// hardSeamImage renders with per-cascade PCF but NO boundary blend, exposing
// the abrupt hard/soft transition the fused path is designed to remove.
func hardSeamImage(cam Camera, lightDir Vec3, cascades []*Cascade, tris []Tri, w, h int) *FrameBuffer {
	fb := NewFrameBuffer(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			origin, dir := cameraRay(cam, x, y, w, h)
			hit, ok := castRay(origin, dir, tris)
			if !ok {
				fb.set(x, y, Vec3{0.10, 0.12, 0.16})
				continue
			}
			dist := hit.Point.Sub(cam.Eye).Len()
			idx := selectCascade(cascades, dist)
			diff := maxf(hit.Normal.Dot(lightDir.Scale(-1)), 0)
			base := hit.Color.Scale(0.22 + 0.78*diff)
			vis, _ := shadowVisibility(cascades[idx], hit.Point, hit.Normal, cascades[idx].PCFRadius)
			fb.set(x, y, base.Scale(0.25+0.75*vis))
			i := x + y*w
			fb.Cascade[i] = byte(idx)
			fb.Vis[i] = vis
		}
	}
	return fb
}

// edgeDifference highlights pixels whose visibility differs between the
// stabilized and naive light-space placement, i.e. the shimmering edge set.
func edgeDifference(stable, naive *FrameBuffer) (*image.RGBA, int) {
	img := image.NewRGBA(image.Rect(0, 0, stable.W, stable.H))
	diffCount := 0
	for i := range stable.Pix {
		d := math.Abs(stable.Vis[i] - naive.Vis[i])
		if d > 0.05 {
			diffCount++
		}
		intensity := clamp01(d * 3)
		img.Pix[i*4+0] = toByte(0.15 + 0.85*intensity)
		img.Pix[i*4+1] = toByte(0.12 + 0.20*(1-intensity))
		img.Pix[i*4+2] = toByte(0.55 * (1 - intensity*0.7))
		img.Pix[i*4+3] = 255
	}
	return img, diffCount
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// seamMetric measures luminance discontinuity along cascade split lines.
// Lower values mean softer, better-fused boundaries.
func seamMetric(fb *FrameBuffer) float64 {
	total, count := 0.0, 0.0
	for y := 1; y < fb.H; y++ {
		for x := 1; x < fb.W; x++ {
			i := y*fb.W + x
			j := i - 1
			if fb.Cascade[i] != fb.Cascade[j] {
				total += math.Abs(fb.Vis[i] - fb.Vis[j])
				count++
			}
		}
	}
	if count == 0 {
		return 0
	}
	return total / count
}
