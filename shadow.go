package main

// ShadowGrid stores RGB transmittance toward a directional light at every
// lattice point. RGB tint comes from extinction only; emission is irrelevant.
type ShadowGrid struct {
	Bounds        Bounds
	Resolution    [3]int
	Transmittance []Vec3
	BudgetMask    []bool
}

func BuildShadowGrid(
	medium Medium,
	bounds Bounds,
	resolution [3]int,
	lightDirection Vec3,
	config MarchConfig,
) *ShadowGrid {
	if resolution[0] < 2 {
		resolution[0] = 2
	}
	if resolution[1] < 2 {
		resolution[1] = 2
	}
	if resolution[2] < 2 {
		resolution[2] = 2
	}

	count := resolution[0] * resolution[1] * resolution[2]
	grid := &ShadowGrid{
		Bounds:        bounds,
		Resolution:    resolution,
		Transmittance: make([]Vec3, count),
		BudgetMask:    make([]bool, count),
	}
	direction := lightDirection.Normalize()
	marcher := RayMarcher{Medium: medium, Config: config}
	size := bounds.Size()

	for z := 0; z < resolution[2]; z++ {
		fz := float64(z) / float64(resolution[2]-1)
		for y := 0; y < resolution[1]; y++ {
			fy := float64(y) / float64(resolution[1]-1)
			for x := 0; x < resolution[0]; x++ {
				fx := float64(x) / float64(resolution[0]-1)
				point := Vec3{
					X: bounds.Min.X + size.X*fx,
					Y: bounds.Min.Y + size.Y*fy,
					Z: bounds.Min.Z + size.Z*fz,
				}
				ray := NewRay(point, direction)
				_, far, hit := bounds.Intersect(ray)
				distance := 0.0
				if hit {
					distance = far + 1e-4
				}
				result := marcher.Transmittance(ray, distance)
				index := grid.index(x, y, z)
				grid.Transmittance[index] = result.Transmittance
				grid.BudgetMask[index] = result.BudgetExceeded
			}
		}
	}
	return grid
}

func (grid *ShadowGrid) index(x, y, z int) int {
	return (z*grid.Resolution[1]+y)*grid.Resolution[0] + x
}

func (grid *ShadowGrid) Sample(point Vec3) Vec3 {
	value, _ := grid.SampleWithStatus(point)
	return value
}

func (grid *ShadowGrid) SampleWithStatus(point Vec3) (Vec3, bool) {
	if grid == nil || !grid.Bounds.Contains(point) {
		return Vec3{1, 1, 1}, false
	}

	size := grid.Bounds.Size()
	u := (point.X - grid.Bounds.Min.X) / size.X * float64(grid.Resolution[0]-1)
	v := (point.Y - grid.Bounds.Min.Y) / size.Y * float64(grid.Resolution[1]-1)
	w := (point.Z - grid.Bounds.Min.Z) / size.Z * float64(grid.Resolution[2]-1)
	x0, tx := gridCoordinate(u, grid.Resolution[0])
	y0, ty := gridCoordinate(v, grid.Resolution[1])
	z0, tz := gridCoordinate(w, grid.Resolution[2])
	x1 := x0 + 1
	y1 := y0 + 1
	z1 := z0 + 1

	get := func(x, y, z int) (Vec3, bool) {
		index := grid.index(x, y, z)
		return grid.Transmittance[index], grid.BudgetMask[index]
	}

	t000, l000 := get(x0, y0, z0)
	t100, l100 := get(x1, y0, z0)
	t010, l010 := get(x0, y1, z0)
	t110, l110 := get(x1, y1, z0)
	t001, l001 := get(x0, y0, z1)
	t101, l101 := get(x1, y0, z1)
	t011, l011 := get(x0, y1, z1)
	t111, l111 := get(x1, y1, z1)

	t00 := LerpVec3(t000, t100, tx)
	t10 := LerpVec3(t010, t110, tx)
	t01 := LerpVec3(t001, t101, tx)
	t11 := LerpVec3(t011, t111, tx)
	value := LerpVec3(LerpVec3(t00, t10, ty), LerpVec3(t01, t11, ty), tz)

	limited := l000 || l100 || l010 || l110 || l001 || l101 || l011 || l111
	return value, limited
}
