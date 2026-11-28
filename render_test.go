package main

import (
	"math"
	"testing"
)

func TestRayBox(t *testing.T) {
	f := newField()
	// Ray straight through the box center.
	o := vec3{0, 2, 12}
	d := vec3{0, 0, -1}
	t0, t1, hit := f.rayBox(o, d)
	if !hit {
		t.Fatal("central ray should hit the box")
	}
	if math.Abs(t0-8.0) > 1e-6 || math.Abs(t1-16.0) > 1e-6 {
		t.Fatalf("unexpected interval %.3f..%.3f", t0, t1)
	}

	// Ray that misses the box entirely.
	miss := vec3{100, 100, 0}
	if _, _, hit := f.rayBox(o, miss.norm()); hit {
		t.Fatal("distant ray must not intersect")
	}
}

func TestDDAWalksOnlyOccupied(t *testing.T) {
	f := newField()
	o := vec3{0, 2, 12}
	d := vec3{0, 0, -1}
	cell := f.cellAt(o.add(d.scale(8.01)))
	s := f.newDDA(o, d, cell)
	steps := 0
	occupied := 0
	for f.inBounds(s.cell) && steps < 1000 {
		idx := f.index(s.cell[0], s.cell[1], s.cell[2])
		if f.occ[idx] {
			occupied++
		}
		f.advanceCell(&s, o, d)
		steps++
	}
	if steps == 0 || occupied == 0 {
		t.Fatalf("expected to traverse cells and find cloud, steps=%d occupied=%d", steps, occupied)
	}
	// Walking straight down z must touch the full nz column depth.
	if steps < f.nz {
		t.Fatalf("DDA only took %d steps for a %d-deep column", steps, f.nz)
	}
}

func TestDensityIsSoftAtFringe(t *testing.T) {
	f := newField()
	// No sample anywhere should hit an abrupt full-density wall: scan the
	// field and confirm density ramps through intermediate values.
	sawMid := false
	for ix := 0; ix < f.nx; ix++ {
		for iy := 0; iy < f.ny; iy++ {
			for iz := 0; iz < f.nz; iz++ {
				p := vec3{
					f.min.x + (float64(ix)+0.5)*f.cell.x,
					f.min.y + (float64(iy)+0.5)*f.cell.y,
					f.min.z + (float64(iz)+0.5)*f.cell.z,
				}
				d := f.densityAt(p)
				if d > 0.15 && d < 0.85 {
					sawMid = true
				}
				if d < 0 || d > 1 {
					t.Fatalf("density out of range: %.3f", d)
				}
			}
		}
	}
	if !sawMid {
		t.Fatal("expected a soft density ramp through mid-range values")
	}
}

func TestAdaptiveStepBounded(t *testing.T) {
	for _, q := range qualities {
		if q.stepMin >= q.stepMax || q.stepMin <= 0 {
			t.Fatalf("tier %s has invalid step bounds", q.name)
		}
		if q.lightSteps < 1 || q.lightStep <= 0 {
			t.Fatalf("tier %s has invalid light march config", q.name)
		}
	}
}
