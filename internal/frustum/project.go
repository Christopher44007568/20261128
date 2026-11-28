package frustum

import (
	"math"

	"frustumdiag/internal/geom"
)

// ScreenRect is an axis-aligned rectangle in normalized screen coordinates
// where X and Y range from 0 (left/bottom) to 1 (right/top).
type ScreenRect struct {
	X0, Y0, X1, Y1 float64
	Visible        bool
}

// ProjectBox projects the eight box corners into normalized screen space and
// returns their bounding rectangle. Boxes fully behind the near plane report
// Visible=false.
func ProjectBox(c geom.Camera, box geom.AABB) ScreenRect {
	forward := c.LookAt.Sub(c.Eye).Normalize()
	right := forward.Cross(c.Up).Normalize()
	up := right.Cross(forward).Normalize()

	tanHalfHeight := math.Tan(c.FOVY * 0.5)
	tanHalfWidth := tanHalfHeight * c.Aspect

	minX, minY := 1.0, 1.0
	maxX, maxY := 0.0, 0.0
	sawVisible := false

	for _, corner := range box.Vertices() {
		rel := corner.Sub(c.Eye)
		depth := rel.Dot(forward)
		if depth < c.Near || depth > c.Far {
			continue
		}
		ndcX := rel.Dot(right) / (depth * tanHalfWidth)
		ndcY := rel.Dot(up) / (depth * tanHalfHeight)
		if ndcX < -1 || ndcX > 1 || ndcY < -1 || ndcY > 1 {
			// Corner outside the frustum side planes; clamp so a boundary
			// box still contributes coverage up to the screen edge.
			ndcX = math.Max(-1, math.Min(1, ndcX))
			ndcY = math.Max(-1, math.Min(1, ndcY))
		}
		sx := (ndcX + 1) * 0.5
		sy := (ndcY + 1) * 0.5
		if !sawVisible {
			minX, maxX, minY, maxY = sx, sx, sy, sy
			sawVisible = true
			continue
		}
		minX = math.Min(minX, sx)
		maxX = math.Max(maxX, sx)
		minY = math.Min(minY, sy)
		maxY = math.Max(maxY, sy)
	}

	return ScreenRect{X0: minX, Y0: minY, X1: maxX, Y1: maxY, Visible: sawVisible}
}

// Rasterize fills the grid cells overlapped by rect. The grid has cols x
// rows cells indexed [row][col].
func Rasterize(rect ScreenRect, cols, rows int, grid [][]bool) {
	if !rect.Visible {
		return
	}
	c0 := int(math.Floor(rect.X0 * float64(cols)))
	c1 := int(math.Ceil(rect.X1*float64(cols))) - 1
	r0 := int(math.Floor(rect.Y0 * float64(rows)))
	r1 := int(math.Ceil(rect.Y1*float64(rows))) - 1
	c0 = clampInt(c0, 0, cols-1)
	c1 = clampInt(c1, 0, cols-1)
	r0 = clampInt(r0, 0, rows-1)
	r1 = clampInt(r1, 0, rows-1)
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			grid[r][c] = true
		}
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// CoverageFraction returns the fraction of grid cells that are set.
func CoverageFraction(grid [][]bool) float64 {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	set := 0
	total := 0
	for _, row := range grid {
		for _, cell := range row {
			total++
			if cell {
				set++
			}
		}
	}
	return float64(set) / float64(total)
}
