// Package road models polyline roads, their clearance mask and the set of
// scatter chunks affected when a road is edited.
package road

import (
	"math"
)

// Road is a polyline with a full width (paved part) plus an extra soft
// margin in which vegetation density fades back in.
type Road struct {
	Points [][2]float64
	Width  float64 // hard clearance, no vegetation at all
	Margin float64 // soft fade band outside Width
}

// New builds a road through the given waypoints.
func New(width, margin float64, pts ...[2]float64) *Road {
	return &Road{Points: pts, Width: width, Margin: margin}
}

// distToSegment returns the distance from p to segment ab.
func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	var t float64
	if l2 > 0 {
		t = ((px-ax)*dx + (py-ay)*dy) / l2
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
	}
	cx, cy := ax+t*dx, ay+t*dy
	return math.Hypot(px-cx, py-cy)
}

// Distance returns the distance from (x, y) to the road centerline.
func (r *Road) Distance(x, y float64) float64 {
	if len(r.Points) == 0 {
		return math.Inf(1)
	}
	best := math.Inf(1)
	for i := 0; i+1 < len(r.Points); i++ {
		a, b := r.Points[i], r.Points[i+1]
		if d := distToSegment(x, y, a[0], a[1], b[0], b[1]); d < best {
			best = d
		}
	}
	return best
}

// Factor returns the vegetation multiplier at (x, y): 0 on the road,
// smoothly rising to 1 across the margin.
func (r *Road) Factor(x, y float64) float64 {
	d := r.Distance(x, y)
	half := r.Width / 2
	if d <= half {
		return 0
	}
	if r.Margin <= 0 || d >= half+r.Margin {
		return 1
	}
	t := (d - half) / r.Margin
	return t * t * (3 - 2*t)
}

// OnRoad reports whether the point is inside the hard clearance.
func (r *Road) OnRoad(x, y float64) bool {
	return r.Distance(x, y) <= r.Width/2
}

// AffectedChunks returns the chunk coordinates (chunk size cs) touched by
// the road dilated by Width/2+Margin. Used to invalidate the scatter cache
// when the road moves.
func (r *Road) AffectedChunks(cs float64) map[[2]int]struct{} {
	out := make(map[[2]int]struct{})
	pad := r.Width/2 + r.Margin
	mark := func(minx, miny, maxx, maxy float64) {
		cx0 := int(math.Floor((minx - pad) / cs))
		cy0 := int(math.Floor((miny - pad) / cs))
		cx1 := int(math.Floor((maxx + pad) / cs))
		cy1 := int(math.Floor((maxy + pad) / cs))
		for cx := cx0; cx <= cx1; cx++ {
			for cy := cy0; cy <= cy1; cy++ {
				out[[2]int{cx, cy}] = struct{}{}
			}
		}
	}
	for i := 0; i+1 < len(r.Points); i++ {
		a, b := r.Points[i], r.Points[i+1]
		mark(math.Min(a[0], b[0]), math.Min(a[1], b[1]),
			math.Max(a[0], b[0]), math.Max(a[1], b[1]))
	}
	return out
}
