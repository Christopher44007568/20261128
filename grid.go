package main

// VolumeGrid samples a procedural medium once and then serves cheap
// trilinear lookups during camera and shadow integration.
type VolumeGrid struct {
	Bounds     Bounds
	Resolution [3]int
	Density    []float64
	Emission   []Vec3
}

func NewVolumeGrid(medium Medium, bounds Bounds, resolution [3]int) *VolumeGrid {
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
	grid := &VolumeGrid{
		Bounds:     bounds,
		Resolution: resolution,
		Density:    make([]float64, count),
		Emission:   make([]Vec3, count),
	}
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
				sample := medium.Sample(point)
				index := grid.index(x, y, z)
				grid.Density[index] = sample.Density
				grid.Emission[index] = sample.Emission
			}
		}
	}
	return grid
}

func (grid *VolumeGrid) index(x, y, z int) int {
	return (z*grid.Resolution[1]+y)*grid.Resolution[0] + x
}

func (grid *VolumeGrid) Sample(point Vec3) Sample {
	if grid == nil || !grid.Bounds.Contains(point) {
		return Sample{}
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

	d000 := grid.Density[grid.index(x0, y0, z0)]
	d100 := grid.Density[grid.index(x1, y0, z0)]
	d010 := grid.Density[grid.index(x0, y1, z0)]
	d110 := grid.Density[grid.index(x1, y1, z0)]
	d001 := grid.Density[grid.index(x0, y0, z1)]
	d101 := grid.Density[grid.index(x1, y0, z1)]
	d011 := grid.Density[grid.index(x0, y1, z1)]
	d111 := grid.Density[grid.index(x1, y1, z1)]

	d00 := mix(d000, d100, tx)
	d10 := mix(d010, d110, tx)
	d01 := mix(d001, d101, tx)
	d11 := mix(d011, d111, tx)
	density := mix(mix(d00, d10, ty), mix(d01, d11, ty), tz)

	e00 := LerpVec3(grid.Emission[grid.index(x0, y0, z0)], grid.Emission[grid.index(x1, y0, z0)], tx)
	e10 := LerpVec3(grid.Emission[grid.index(x0, y1, z0)], grid.Emission[grid.index(x1, y1, z0)], tx)
	e01 := LerpVec3(grid.Emission[grid.index(x0, y0, z1)], grid.Emission[grid.index(x1, y0, z1)], tx)
	e11 := LerpVec3(grid.Emission[grid.index(x0, y1, z1)], grid.Emission[grid.index(x1, y1, z1)], tx)
	e0 := LerpVec3(e00, e10, ty)
	e1 := LerpVec3(e01, e11, ty)
	emission := LerpVec3(e0, e1, tz)

	return Sample{Density: density, Emission: emission}
}

// SampleDensity performs the same interpolation but skips emission. Shadow
// rays use this path because emitted radiance must not affect transmittance.
func (grid *VolumeGrid) SampleDensity(point Vec3) float64 {
	if grid == nil || !grid.Bounds.Contains(point) {
		return 0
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

	d000 := grid.Density[grid.index(x0, y0, z0)]
	d100 := grid.Density[grid.index(x1, y0, z0)]
	d010 := grid.Density[grid.index(x0, y1, z0)]
	d110 := grid.Density[grid.index(x1, y1, z0)]
	d001 := grid.Density[grid.index(x0, y0, z1)]
	d101 := grid.Density[grid.index(x1, y0, z1)]
	d011 := grid.Density[grid.index(x0, y1, z1)]
	d111 := grid.Density[grid.index(x1, y1, z1)]

	d00 := mix(d000, d100, tx)
	d10 := mix(d010, d110, tx)
	d01 := mix(d001, d101, tx)
	d11 := mix(d011, d111, tx)
	return mix(mix(d00, d10, ty), mix(d01, d11, ty), tz)
}

func gridCoordinate(value float64, count int) (int, float64) {
	base := int(value)
	if base < 0 {
		return 0, 0
	}
	if base >= count-1 {
		return count - 2, 1
	}
	return base, clamp(value-float64(base), 0, 1)
}

// GridMedium adds a constant spectral extinction profile to a sampled grid.
type GridMedium struct {
	Grid           *VolumeGrid
	ExtinctionTint Vec3
}

func (medium *GridMedium) Sample(point Vec3) Sample {
	return medium.Grid.Sample(point)
}

func (medium *GridMedium) Extinction() Vec3 {
	if medium.ExtinctionTint.Length() < 1e-12 {
		return Vec3{1, 1, 1}
	}
	return medium.ExtinctionTint
}

// DensityGridMedium exposes only density for shadow and transmittance rays.
type DensityGridMedium struct {
	Grid           *VolumeGrid
	ExtinctionTint Vec3
}

func (medium *DensityGridMedium) Sample(point Vec3) Sample {
	return Sample{Density: medium.Grid.SampleDensity(point)}
}

func (medium *DensityGridMedium) Extinction() Vec3 {
	if medium.ExtinctionTint.Length() < 1e-12 {
		return Vec3{1, 1, 1}
	}
	return medium.ExtinctionTint
}
