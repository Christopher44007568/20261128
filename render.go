package main

import (
	"math"
	"time"
)

// quality defines one rendering tier. The same field and camera are used
// for every tier; only resolution, stepping budget and lighting change.
type quality struct {
	name       string
	width      int
	height     int
	stepMin    float64
	stepMax    float64
	lightSteps int
	lightStep  float64
}

var qualities = []quality{
	{"low", 240, 150, 0.42, 0.95, 3, 0.55},
	{"medium", 400, 250, 0.30, 0.75, 5, 0.4},
	{"high", 640, 400, 0.16, 0.45, 7, 0.34},
}

type camera struct {
	eye, target        vec3
	fov                float64
	forward, right, up vec3
}

func newCamera() *camera {
	c := &camera{
		eye:    vec3{0, 1.7, 11},
		target: vec3{0, 1.85, 0},
		fov:    45 * math.Pi / 180,
	}
	c.forward = c.target.sub(c.eye).norm()
	c.right = c.forward.cross(vec3{0, 1, 0}).norm()
	c.up = c.right.cross(c.forward).norm()
	return c
}

func (c *camera) ray(px, py, w, h int) (o, d vec3) {
	aspect := float64(w) / float64(h)
	scale := math.Tan(c.fov * 0.5)
	nx := (2.0*(float64(px)+0.5)/float64(w) - 1.0) * aspect * scale
	ny := (1.0 - 2.0*(float64(py)+0.5)/float64(h)) * scale
	return c.eye, c.forward.add(c.right.scale(nx)).add(c.up.scale(ny)).norm()
}

// dda tracks the current macro cell and distances to its boundaries.
type dda struct {
	cell         [3]int
	tMax, tDelta [3]float64
	stepSign     [3]int
}

func (f *field) cellAt(p vec3) [3]int {
	ix := int((p.x - f.min.x) * f.invSize.x)
	iy := int((p.y - f.min.y) * f.invSize.y)
	iz := int((p.z - f.min.z) * f.invSize.z)
	return [3]int{ix, iy, iz}
}

func (f *field) inBounds(c [3]int) bool {
	return c[0] >= 0 && c[0] < f.nx && c[1] >= 0 && c[1] < f.ny && c[2] >= 0 && c[2] < f.nz
}

func (f *field) newDDA(o, d vec3, cell [3]int) dda {
	var s dda
	s.cell = cell
	lo := [3]float64{f.min.x, f.min.y, f.min.z}
	cs := [3]float64{f.cell.x, f.cell.y, f.cell.z}
	od := [3]float64{o.x, o.y, o.z}
	dd := [3]float64{d.x, d.y, d.z}
	for a := 0; a < 3; a++ {
		if dd[a] > 0 {
			boundary := lo[a] + float64(cell[a]+1)*cs[a]
			s.tMax[a] = (boundary - od[a]) / dd[a]
			s.tDelta[a] = cs[a] / dd[a]
			s.stepSign[a] = 1
		} else if dd[a] < 0 {
			boundary := lo[a] + float64(cell[a])*cs[a]
			s.tMax[a] = (boundary - od[a]) / dd[a]
			s.tDelta[a] = cs[a] / -dd[a]
			s.stepSign[a] = -1
		} else {
			s.tMax[a] = math.Inf(1)
			s.tDelta[a] = math.Inf(1)
		}
	}
	return s
}

// advanceCell moves the DDA into the next cell, returning the distance at
// which the boundary is crossed.
func (f *field) advanceCell(s *dda, o, d vec3) float64 {
	axis := 0
	if s.tMax[1] < s.tMax[axis] {
		axis = 1
	}
	if s.tMax[2] < s.tMax[axis] {
		axis = 2
	}
	t := s.tMax[axis]
	s.cell[axis] += s.stepSign[axis]
	s.tMax[axis] += s.tDelta[axis]
	return t + 1e-6
}

// frame is a rendered image plus per-pixel wall-clock cost in nanoseconds.
type frame struct {
	q       quality
	pix     []vec3
	ns      []float64
	elapsed time.Duration
}

// render renders one tier. Sun elevation/azimuth are in radians.
func render(f *field, c *camera, q quality, sun vec3) *frame {
	fr := &frame{
		q:   q,
		pix: make([]vec3, q.width*q.height),
		ns:  make([]float64, q.width*q.height),
	}
	start := time.Now()
	for y := 0; y < q.height; y++ {
		for x := 0; x < q.width; x++ {
			t0 := time.Now()
			o, d := c.ray(x, y, q.width, q.height)
			fr.pix[y*q.width+x] = march(f, o, d, sun, q, x, y)
			fr.ns[y*q.width+x] = float64(time.Since(t0).Nanoseconds())
		}
	}
	fr.elapsed = time.Since(start)
	return fr
}
