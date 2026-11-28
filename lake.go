package icecrack

import "math"

// Point is a world-space coordinate measured in grid cells.
type Point struct {
	X, Y float64
}

// Lake describes an irregular frozen lake and its rasterization on a square grid.
type Lake struct {
	N        int
	Poly     []Point
	Inside   []bool // length N*N, true for cells whose centre lies in the lake
	Shore    []bool // inside cell 4-adjacent to an outside cell
	Dist     []int  // BFS distance (cells) from the shore, -1 outside the lake
	InsideCt int
}

func idx(n, x, y int) int { return y*n + x }

// GenLake builds a star-shaped, roughly elliptical lake with an irregular shoreline.
func GenLake(n int, rng *Rng) *Lake {
	const verts = 18
	poly := make([]Point, verts)
	phase := rng.Float64() * 2 * math.Pi
	baseA := float64(n) * 0.42
	baseB := float64(n) * 0.34
	tilt := (rng.Float64() - 0.5) * 0.8
	ct, st := math.Cos(tilt), math.Sin(tilt)
	harm1 := 3 + rng.Intn(3)
	harm2 := 6 + rng.Intn(4)
	for i := 0; i < verts; i++ {
		a := float64(i) * 2 * math.Pi / verts
		rad := 1.0 +
			0.10*math.Sin(float64(harm1)*a+phase) +
			0.06*math.Cos(float64(harm2)*a+2*phase) +
			0.03*(rng.Float64()*2-1)
		ex := baseA * rad * math.Cos(a)
		ey := baseB * rad * math.Sin(a)
		poly[i] = Point{
			X: float64(n)/2 + ct*ex - st*ey,
			Y: float64(n)/2 + st*ex + ct*ey,
		}
	}

	lake := &Lake{N: n, Poly: poly}
	lake.rasterize()
	lake.distanceField()
	return lake
}

// pointInPolygon reports whether a point lies inside the polygon (ray casting).
func pointInPolygon(poly []Point, p Point) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		pi, pj := poly[i], poly[j]
		if (pi.Y > p.Y) != (pj.Y > p.Y) {
			hitX := (pj.X-pi.X)*(p.Y-pi.Y)/(pj.Y-pi.Y) + pi.X
			if p.X < hitX {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

func (l *Lake) rasterize() {
	n := l.N
	l.Inside = make([]bool, n*n)
	l.Shore = make([]bool, n*n)
	l.Dist = make([]int, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			hit := pointInPolygon(l.Poly, Point{X: float64(x) + 0.5, Y: float64(y) + 0.5})
			l.Inside[idx(n, x, y)] = hit
			if hit {
				l.InsideCt++
			}
		}
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			k := idx(n, x, y)
			if !l.Inside[k] {
				continue
			}
			for _, d := range neighbor4 {
				nx, ny := x+d.dx, y+d.dy
				if nx < 0 || ny < 0 || nx >= n || ny >= n || !l.Inside[idx(n, nx, ny)] {
					l.Shore[k] = true
					break
				}
			}
		}
	}
}

// distanceField computes the BFS distance of every inside cell from the shore.
func (l *Lake) distanceField() {
	n := l.N
	for k := range l.Dist {
		if l.Inside[k] {
			l.Dist[k] = -1
		} else {
			l.Dist[k] = -2
		}
	}
	type cell struct{ x, y int }
	queue := make([]cell, 0, l.InsideCt)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			k := idx(n, x, y)
			if l.Shore[k] {
				l.Dist[k] = 0
				queue = append(queue, cell{x, y})
			}
		}
	}
	head := 0
	for head < len(queue) {
		c := queue[head]
		head++
		k := idx(n, c.x, c.y)
		for _, d := range neighbor4 {
			nx, ny := c.x+d.dx, c.y+d.dy
			if nx < 0 || ny < 0 || nx >= n || ny >= n {
				continue
			}
			nk := idx(n, nx, ny)
			if l.Dist[nk] == -1 {
				l.Dist[nk] = l.Dist[k] + 1
				queue = append(queue, cell{nx, ny})
			}
		}
	}
}

// At returns the flat index for a cell, or -1 if it is outside the grid.
func (l *Lake) At(x, y int) int {
	if x < 0 || y < 0 || x >= l.N || y >= l.N {
		return -1
	}
	return idx(l.N, x, y)
}

var neighbor4 = [4]struct{ dx, dy int }{
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
}
