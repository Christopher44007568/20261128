package main

import "math"

// field is the static cloud density volume plus a coarse macro grid used
// for empty-space skipping. Everything is built once and shared by all
// quality presets so every image shows the same cloud.
type field struct {
	min, max   vec3
	invSize    vec3
	nx, ny, nz int
	cell       vec3
	maxD       []float64
	occ        []bool
}

const macroCell = 0.26

func newField() *field {
	f := &field{
		min: vec3{-6.0, 0.0, -4.0},
		max: vec3{6.0, 4.0, 4.0},
	}
	size := f.max.sub(f.min)
	f.nx = int(math.Ceil(size.x / macroCell))
	f.ny = int(math.Ceil(size.y / macroCell))
	f.nz = int(math.Ceil(size.z / macroCell))
	f.cell = vec3{size.x / float64(f.nx), size.y / float64(f.ny), size.z / float64(f.nz)}
	f.invSize = vec3{1.0 / f.cell.x, 1.0 / f.cell.y, 1.0 / f.cell.z}
	n := f.nx * f.ny * f.nz
	f.maxD = make([]float64, n)
	f.occ = make([]bool, n)
	f.buildGrid()
	return f
}

func (f *field) index(ix, iy, iz int) int {
	return (ix*f.ny+iy)*f.nz + iz
}

// densityAt evaluates the analytic cloud density in [0,1]. All shaping
// uses smoothstep ramps, so the volume has no hard cut-off surfaces.
func (f *field) densityAt(p vec3) float64 {
	size := f.max.sub(f.min)
	q := p.sub(f.min)
	q = vec3{q.x/size.x*2.0 - 1.0, q.y/size.y*2.0 - 1.0, q.z/size.z*2.0 - 1.0}
	r2 := q.x*q.x + q.y*q.y*1.2 + q.z*q.z

	env := 1.0 - smoothstep(0.45, 1.0, r2)
	env *= smoothstep(-1.05, -0.55, q.y)
	env *= 1.0 - smoothstep(0.45, 1.0, q.y)
	if env <= 0 {
		return 0
	}

	base := fbm(p.x*0.26, p.y*0.26, p.z*0.26, 5, 17.0)
	detail := fbm(p.x*0.75+5.1, p.y*0.75-2.3, p.z*0.75+0.7, 3, 42.0)
	n := base*0.72 + detail*0.28
	core := smoothstep(0.50, 0.60, n)
	return core * env
}

func (f *field) buildGrid() {
	for ix := 0; ix < f.nx; ix++ {
		for iy := 0; iy < f.ny; iy++ {
			for iz := 0; iz < f.nz; iz++ {
				idx := f.index(ix, iy, iz)
				lo := vec3{
					f.min.x + float64(ix)*f.cell.x,
					f.min.y + float64(iy)*f.cell.y,
					f.min.z + float64(iz)*f.cell.z,
				}
				// Corners + center: enough to catch the analytic soft edges.
				md := 0.0
				for sx := 0; sx <= 1; sx++ {
					for sy := 0; sy <= 1; sy++ {
						for sz := 0; sz <= 1; sz++ {
							p := lo.add(vec3{
								float64(sx) * f.cell.x,
								float64(sy) * f.cell.y,
								float64(sz) * f.cell.z,
							})
							if d := f.densityAt(p); d > md {
								md = d
							}
						}
					}
				}
				center := lo.add(f.cell.scale(0.5))
				if d := f.densityAt(center); d > md {
					md = d
				}
				f.maxD[idx] = md
				// A small positive threshold keeps the soft fringe occupied
				// so empty skipping never clips the smooth boundary.
				f.occ[idx] = md > 0.002
			}
		}
	}
}

// rayBox intersects a ray with the cloud box, returning entry/exit distance.
func (f *field) rayBox(o, d vec3) (t0, t1 float64, hit bool) {
	tmin, tmax := 0.0, math.Inf(1)
	for axis := 0; axis < 3; axis++ {
		var oa, da, lo, hi float64
		switch axis {
		case 0:
			oa, da, lo, hi = o.x, d.x, f.min.x, f.max.x
		case 1:
			oa, da, lo, hi = o.y, d.y, f.min.y, f.max.y
		default:
			oa, da, lo, hi = o.z, d.z, f.min.z, f.max.z
		}
		if math.Abs(da) < 1e-9 {
			if oa < lo || oa > hi {
				return 0, 0, false
			}
			continue
		}
		a := (lo - oa) / da
		b := (hi - oa) / da
		if a > b {
			a, b = b, a
		}
		if a > tmin {
			tmin = a
		}
		if b < tmax {
			tmax = b
		}
	}
	if tmax < tmin {
		return 0, 0, false
	}
	return tmin, tmax, true
}
