package imagediff

import "image"

// features holds the per-pixel structural information used to attribute a
// difference to geometry, anti-aliasing, texture or color.
type features struct {
	w, h int
	luma []float64
	mag  []float64
	edge []bool
	near []bool    // edge dilated by Thresholds.EdgeWidth
	vari []float64 // local luminance variance
}

// computeFeatures derives the structural feature planes for one image.
func computeFeatures(img *image.NRGBA, t Thresholds) *features {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	mag, edge := Sobel(img, 60)
	lum := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl := pixel(img, x, y)
			lum[y*w+x] = luma(r, g, bl)
		}
	}
	return &features{
		w: w, h: h, luma: lum, mag: mag, edge: edge,
		near: dilate(edge, w, h, t.EdgeWidth),
		vari: localVariance(lum, w, h, t.TextureWindow),
	}
}

// dilate grows a boolean mask by radius pixels (4-neighborhood sweeps).
func dilate(mask []bool, w, h, radius int) []bool {
	out := append([]bool(nil), mask...)
	for step := 0; step < radius; step++ {
		next := append([]bool(nil), out...)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				idx := y*w + x
				if out[idx] {
					continue
				}
				if (x > 0 && out[idx-1]) || (x+1 < w && out[idx+1]) ||
					(y > 0 && out[idx-w]) || (y+1 < h && out[idx+w]) {
					next[idx] = true
				}
			}
		}
		out = next
	}
	return out
}

// localVariance computes windowed luminance variance with summed-area tables
// in O(n) regardless of window size.
func localVariance(lum []float64, w, h, radius int) []float64 {
	sum := make([]float64, (w+1)*(h+1))
	sq := make([]float64, (w+1)*(h+1))
	for y := 1; y <= h; y++ {
		var rowSum, rowSq float64
		for x := 1; x <= w; x++ {
			v := lum[(y-1)*w+(x-1)]
			rowSum += v
			rowSq += v * v
			sum[y*(w+1)+x] = sum[(y-1)*(w+1)+x] + rowSum
			sq[y*(w+1)+x] = sq[(y-1)*(w+1)+x] + rowSq
		}
	}
	out := make([]float64, w*h)
	rect := func(tab []float64, x0, y0, x1, y1 int) float64 {
		return tab[y1*(w+1)+x1] - tab[y0*(w+1)+x1] -
			tab[y1*(w+1)+x0] + tab[y0*(w+1)+x0]
	}
	for y := 0; y < h; y++ {
		y0, y1 := maxInt(y-radius, 0), minInt(y+radius+1, h)
		for x := 0; x < w; x++ {
			x0, x1 := maxInt(x-radius, 0), minInt(x+radius+1, w)
			n := float64((x1 - x0) * (y1 - y0))
			mean := rect(sum, x0, y0, x1, y1) / n
			meanSq := rect(sq, x0, y0, x1, y1) / n
			v := meanSq - mean*mean
			if v < 0 {
				v = 0
			}
			out[y*w+x] = v
		}
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
