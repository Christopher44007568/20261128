package imagediff

import "image"

// labelRegions groups bad pixels into 8-connected components and returns
// region statistics ordered by size. Dominant category labels the region;
// the full category mix is retained for the report.
func labelRegions(d *diffBuffer, maxRegions int) []Region {
	w, h := d.w, d.h
	labels := make([]int, w*h)
	for i := range labels {
		labels[i] = -1
	}
	type acc struct {
		cat                    [5]int
		pixels                 int
		minX, minY, maxX, maxY int
		sumX, sumY             float64
		sumDist, maxDist       float64
	}
	var regions []*acc
	var stack []int

	for start := 0; start < w*h; start++ {
		if !d.bad[start] || labels[start] != -1 {
			continue
		}
		id := len(regions)
		a := &acc{minX: w, minY: h, maxX: -1, maxY: -1}
		regions = append(regions, a)
		labels[start] = id
		stack = append(stack[:0], start)
		for len(stack) > 0 {
			idx := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := idx%w, idx/w
			c := d.cat[idx]
			a.cat[c]++
			a.pixels++
			a.sumX += float64(x)
			a.sumY += float64(y)
			a.sumDist += d.dist[idx]
			if d.dist[idx] > a.maxDist {
				a.maxDist = d.dist[idx]
			}
			if x < a.minX {
				a.minX = x
			}
			if x > a.maxX {
				a.maxX = x
			}
			if y < a.minY {
				a.minY = y
			}
			if y > a.maxY {
				a.maxY = y
			}
			x0, x1 := maxInt(x-1, 0), minInt(x+2, w)
			y0, y1 := maxInt(y-1, 0), minInt(y+2, h)
			for ny := y0; ny < y1; ny++ {
				for nx := x0; nx < x1; nx++ {
					ni := ny*w + nx
					if d.bad[ni] && labels[ni] == -1 {
						labels[ni] = id
						stack = append(stack, ni)
					}
				}
			}
		}
	}

	out := make([]Region, 0, len(regions))
	for id, a := range regions {
		dominant, domCount := CatNone, -1
		mix := map[string]int{}
		for c := CatGeometry; c <= CatColor; c++ {
			if a.cat[c] > 0 {
				mix[c.String()] = a.cat[c]
			}
			if a.cat[int(c)] > domCount {
				domCount, dominant = a.cat[int(c)], c
			}
		}
		out = append(out, Region{
			ID:       id + 1,
			Category: dominant,
			Label:    dominant.String(),
			Pixels:   a.pixels,
			Bounds:   image.Rect(a.minX, a.minY, a.maxX+1, a.maxY+1),
			Centroid: [2]float64{a.sumX / float64(a.pixels),
				a.sumY / float64(a.pixels)},
			MeanRgb: a.sumDist / float64(a.pixels),
			MaxRgb:  a.maxDist,
			CatMix:  mix,
		})
	}
	sortRegionsBySize(out)
	if maxRegions > 0 && len(out) > maxRegions {
		out = out[:maxRegions]
	}
	return out
}

// sortRegionsBySize orders regions descending by pixel count (insertion sort,
// region counts are typically small; avoids sort package allocations).
func sortRegionsBySize(r []Region) {
	for i := 1; i < len(r); i++ {
		for j := i; j > 0 && r[j].Pixels > r[j-1].Pixels; j-- {
			r[j], r[j-1] = r[j-1], r[j]
		}
	}
}
