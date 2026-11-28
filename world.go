package main

import "math/rand"

// Point is a grid cell coordinate.
type Point struct {
	X, Y int
}

// World is the routing grid: walls are blocked, occupancy tracks
// cells reserved by placed pipes (dilated by connection radius).
type World struct {
	W, H     int
	wall     []bool
	occupied []int // 0 = free, otherwise pipe ID that reserved the cell
}

func NewWorld(w, h int) *World {
	return &World{
		W:        w,
		H:        h,
		wall:     make([]bool, w*h),
		occupied: make([]int, w*h),
	}
}

func (w *World) idx(p Point) int { return p.Y*w.W + p.X }

func (w *World) InBounds(p Point) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < w.W && p.Y < w.H
}

func (w *World) IsWall(p Point) bool {
	return w.InBounds(p) && w.wall[w.idx(p)]
}

func (w *World) SetWall(p Point) {
	if w.InBounds(p) {
		w.wall[w.idx(p)] = true
	}
}

func (w *World) Occupant(p Point) int {
	if !w.InBounds(p) {
		return -1
	}
	return w.occupied[w.idx(p)]
}

// Free reports whether a pipe may pass through p (not a wall, not
// reserved by another pipe's occupancy volume).
func (w *World) Free(p Point) bool {
	return w.InBounds(p) && !w.wall[w.idx(p)] && w.occupied[w.idx(p)] == 0
}

// AddRandomWalls scatters n random axis-aligned wall rectangles,
// keeping a 1-cell border ring clear so endpoints stay reachable.
func (w *World) AddRandomWalls(rng *rand.Rand, n int) {
	for i := 0; i < n; i++ {
		rw := 2 + rng.Intn(max(2, w.W/6))
		rh := 2 + rng.Intn(max(2, w.H/6))
		x0 := 1 + rng.Intn(max(1, w.W-rw-2))
		y0 := 1 + rng.Intn(max(1, w.H-rh-2))
		for y := y0; y < y0+rh && y < w.H-1; y++ {
			for x := x0; x < x0+rw && x < w.W-1; x++ {
				w.SetWall(Point{x, y})
			}
		}
	}
}

// RandomFreeCell returns a random non-wall, non-occupied cell.
func (w *World) RandomFreeCell(rng *rand.Rand) (Point, bool) {
	for tries := 0; tries < 1000; tries++ {
		p := Point{rng.Intn(w.W), rng.Intn(w.H)}
		if w.Free(p) {
			return p, true
		}
	}
	return Point{}, false
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
