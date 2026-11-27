package upscale

import (
	"math"
	"sort"
)

// ErrorMap is a per-pixel premultiplied RGBA reconstruction error. Error is in
// [0, 1], where 1 is the largest possible color-plus-coverage difference.
type ErrorMap struct {
	Width  int
	Height int
	Pixel  []float64
	Edge   []bool

	Mean          float64
	EdgeMean      float64
	P95           float64
	Max           float64
	CoverageError float64
}

// Compare evaluates got against ref. Gray errors are computed with alpha
// coverage included, not only visible RGB, so losing a soft transparent edge
// counts as an error. The edge mask comes from reference depth, alpha, and
// premultiplied color gradients.
func Compare(got, ref *Frame) *ErrorMap {
	if got.Width != ref.Width || got.Height != ref.Height {
		panic("upscale: error comparison dimensions differ")
	}
	e := &ErrorMap{
		Width:  ref.Width,
		Height: ref.Height,
		Pixel:  make([]float64, len(ref.Pixels)),
		Edge:   make([]bool, len(ref.Pixels)),
	}

	var sum, edgeSum float64
	var edgeCount int
	var alphaGot, alphaRef float64
	for i := range ref.Pixels {
		gotC := got.Pixels[i]
		refC := ref.Pixels[i]
		dr := gotC.R*gotC.A - refC.R*refC.A
		dg := gotC.G*gotC.A - refC.G*refC.A
		db := gotC.B*gotC.A - refC.B*refC.A
		da := gotC.A - refC.A
		err := math.Sqrt((dr*dr + dg*dg + db*db + da*da) / 4)
		e.Pixel[i] = err
		sum += err
		if err > e.Max {
			e.Max = err
		}
		alphaGot += gotC.A
		alphaRef += refC.A
	}
	e.markEdges(ref)
	for i, isEdge := range e.Edge {
		if isEdge {
			edgeSum += e.Pixel[i]
			edgeCount++
		}
	}

	e.Mean = sum / float64(len(e.Pixel))
	if edgeCount > 0 {
		e.EdgeMean = edgeSum / float64(edgeCount)
	}
	if alphaRef > 1e-12 {
		e.CoverageError = math.Abs(alphaGot-alphaRef) / alphaRef
	}
	e.P95 = percentile(e.Pixel, 0.95)
	return e
}

func (e *ErrorMap) markEdges(ref *Frame) {
	gradient := make([]bool, len(ref.Pixels))
	for y := 0; y < ref.Height; y++ {
		for x := 0; x < ref.Width; x++ {
			i := ref.Index(x, y)
			if x+1 < ref.Width {
				j := ref.Index(x+1, y)
				if edgeDifference(ref, i, j) {
					gradient[i], gradient[j] = true, true
				}
			}
			if y+1 < ref.Height {
				j := ref.Index(x, y+1)
				if edgeDifference(ref, i, j) {
					gradient[i], gradient[j] = true, true
				}
			}
		}
	}

	// One-pixel dilation includes the reconstructed side of the contour.
	for y := 0; y < ref.Height; y++ {
		for x := 0; x < ref.Width; x++ {
			if !gradient[ref.Index(x, y)] {
				continue
			}
			for yy := maxInt(0, y-1); yy <= minInt(ref.Height-1, y+1); yy++ {
				for xx := maxInt(0, x-1); xx <= minInt(ref.Width-1, x+1); xx++ {
					e.Edge[ref.Index(xx, yy)] = true
				}
			}
		}
	}
}

func edgeDifference(f *Frame, a, b int) bool {
	ca, cb := f.Pixels[a], f.Pixels[b]
	if absFloat(f.Depth[a]-f.Depth[b]) > 0.25 {
		return true
	}
	if absFloat(ca.A-cb.A) > 0.035 {
		return true
	}
	dr := ca.R*ca.A - cb.R*cb.A
	dg := ca.G*ca.A - cb.G*cb.A
	db := ca.B*ca.A - cb.B*cb.A
	return math.Sqrt(dr*dr+dg*dg+db*db) > 0.10
}

func percentile(values []float64, q float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := minInt(lo+1, len(sorted)-1)
	t := pos - float64(lo)
	return sorted[lo]*(1-t) + sorted[hi]*t
}
