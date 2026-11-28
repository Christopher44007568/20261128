package road

import "math"

// farSeed stands in for infinity in the distance transform. It is large
// compared with any real squared-pixel distance but finite, which keeps the
// parabola-envelope arithmetic numerically stable.
const farSeed = 1e18

// DistanceField is a top-down (X-Y plane) signed distance field for the road
// footprint. Positive values are inside the road, negative outside, in meters.
type DistanceField struct {
	Grid    [][]float64 // [row][col], row 0 = minY
	OriginX float64
	OriginY float64
	Pixel   float64 // meters per pixel
	Cols    int
	Rows    int
	Inside  [][]bool
}

// footprintPolygons returns one quad per station span using the two outer
// shoulder edges projected onto the X-Y plane.
func footprintPolygons(mesh *RoadMesh) [][][2]float64 {
	n := len(mesh.Frames)
	m := len(mesh.Profile)
	polys := make([][][2]float64, 0, n)
	xy := func(top bool, station, j int) [2]float64 {
		var p Vec3
		if top {
			p = mesh.Top[station][j]
		} else {
			p = mesh.Bottom[station][j]
		}
		return [2]float64{p.X, p.Y}
	}
	spans := n
	if !mesh.Closed {
		spans = n - 1
	}
	for i := 0; i < spans; i++ {
		next := i + 1
		if mesh.Closed {
			next = (i + 1) % n
		}
		poly := [][2]float64{
			xy(true, i, 0),
			xy(true, next, 0),
			xy(true, next, m-1),
			xy(true, i, m-1),
		}
		polys = append(polys, poly)
	}
	return polys
}

// pointInPolygon is the classic ray-crossing test.
func pointInPolygon(poly [][2]float64, x, y float64) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		xi, yi := poly[i][0], poly[i][1]
		xj, yj := poly[j][0], poly[j][1]
		if (yi > y) != (yj > y) {
			intersectX := (xj-xi)*(y-yi)/(yj-yi) + xi
			if x < intersectX {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

// BuildDistanceField rasterizes the footprint and computes the exact squared
// Euclidean distance transform with the Felzenszwalb 1D parabola envelope,
// applied along columns then rows. No external imaging dependency is needed.
func BuildDistanceField(mesh *RoadMesh, pixel float64, padding int) *DistanceField {
	polys := footprintPolygons(mesh)
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, poly := range polys {
		for _, p := range poly {
			minX = math.Min(minX, p[0])
			maxX = math.Max(maxX, p[0])
			minY = math.Min(minY, p[1])
			maxY = math.Max(maxY, p[1])
		}
	}
	originX := minX - float64(padding)*pixel
	originY := minY - float64(padding)*pixel
	cols := int(math.Ceil((maxX-minX)/pixel)) + 2*padding + 1
	rows := int(math.Ceil((maxY-minY)/pixel)) + 2*padding + 1

	inside := make([][]bool, rows)
	grid := make([][]float64, rows)
	for r := 0; r < rows; r++ {
		inside[r] = make([]bool, cols)
		grid[r] = make([]float64, cols)
		y := originY + (float64(r)+0.5)*pixel
		for c := 0; c < cols; c++ {
			x := originX + (float64(c)+0.5)*pixel
			hit := false
			for _, poly := range polys {
				if pointInPolygon(poly, x, y) {
					hit = true
					break
				}
			}
			inside[r][c] = hit
			if hit {
				grid[r][c] = 0
			} else {
				grid[r][c] = farSeed
			}
		}
	}

	// Outside distance: road pixels are the zero seeds.
	edt1d(grid)
	outside := make([][]float64, rows)
	for r := 0; r < rows; r++ {
		outside[r] = append([]float64(nil), grid[r]...)
	}

	// Inside distance: invert the seed set so background pixels become the zero
	// boundary, then run the same squared Euclidean transform.
	inner := make([][]float64, rows)
	for r := 0; r < rows; r++ {
		inner[r] = make([]float64, cols)
		for c := 0; c < cols; c++ {
			if inside[r][c] {
				inner[r][c] = farSeed
			}
		}
	}
	// Seed the raster border as zero so every road pixel has a finite boundary
	// to measure against, even when the loop fully encloses a background hole.
	for c := 0; c < cols; c++ {
		inner[0][c], inner[rows-1][c] = 0, 0
	}
	for r := 0; r < rows; r++ {
		inner[r][0], inner[r][cols-1] = 0, 0
	}
	edt1d(inner)

	// Signed metric distance: positive inside the road, negative outside.
	df := &DistanceField{
		Grid: make([][]float64, rows), OriginX: originX, OriginY: originY,
		Pixel: pixel, Cols: cols, Rows: rows, Inside: inside,
	}
	for r := 0; r < rows; r++ {
		df.Grid[r] = make([]float64, cols)
		for c := 0; c < cols; c++ {
			if inside[r][c] {
				df.Grid[r][c] = math.Sqrt(inner[r][c]) * pixel
			} else {
				df.Grid[r][c] = -math.Sqrt(outside[r][c]) * pixel
			}
		}
	}
	return df
}

// edt1d applies the squared distance transform in two passes over the grid.
func edt1d(grid [][]float64) {
	rows, cols := len(grid), len(grid[0])
	col := make([]float64, rows)
	for c := 0; c < cols; c++ {
		for r := 0; r < rows; r++ {
			col[r] = grid[r][c]
		}
		squaredDistance1d(col)
		for r := 0; r < rows; r++ {
			grid[r][c] = col[r]
		}
	}
	row := make([]float64, cols)
	for r := 0; r < rows; r++ {
		copy(row, grid[r])
		squaredDistance1d(row)
		copy(grid[r], row)
	}
}

// squaredDistance1d computes min_j f[j] + (i-j)^2 using a lower envelope of
// parabolas in O(n).
func squaredDistance1d(f []float64) {
	n := len(f)
	v := make([]int, n)
	z := make([]float64, n+1)
	k := 0
	v[0] = 0
	z[0] = math.Inf(-1)
	z[1] = math.Inf(1)
	for q := 1; q < n; q++ {
		s := intersection(f, v[k], q)
		for s <= z[k] {
			k--
			s = intersection(f, v[k], q)
		}
		k++
		v[k] = q
		z[k] = s
		z[k+1] = math.Inf(1)
	}
	out := make([]float64, n)
	k = 0
	for q := 0; q < n; q++ {
		for z[k+1] < float64(q) {
			k++
		}
		delta := float64(q - v[k])
		out[q] = f[v[k]] + delta*delta
	}
	copy(f, out)
}

func intersection(f []float64, i, j int) float64 {
	return (f[j] + float64(j*j) - f[i] - float64(i*i)) /
		(2 * float64(j-i))
}
