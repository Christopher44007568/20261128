package main

import (
	"math"
	"testing"
)

// naiveMarch disables empty skipping and adaptive sizing, marching the
// tier's finest step through every point of the slab (including empty
// space). This is the quality-matched baseline whose cost the skip grid
// and adaptive step are meant to remove.
func naiveMarch(f *field, o, d, sun vec3, q quality, px, py int) vec3 {
	t0, t1, hit := f.rayBox(o, d)
	if !hit {
		return sky(d, sun)
	}
	trans := 1.0
	col := vec3{}
	for t := math.Max(t0, 0.0); t < t1; t += q.stepMin {
		p := o.add(d.scale(t))
		density := f.densityAt(p)
		if density <= 1e-3 {
			continue
		}
		sunTrans, ambient := lightMarch(f, p, sun, q)
		cosT := sun.dot(d)
		phase := henyey(cosT, 0.55)
		lit := vec3{1.12, 1.0, 0.82}.scale(phase * sunTrans * 2.0).
			add(vec3{0.68, 0.76, 0.88}.scale(ambient * 0.45))
		dt := density * extinction * q.stepMin
		alpha := 1.0 - math.Exp(-dt)
		col = col.add(lit.scale(alpha * trans))
		trans *= 1.0 - alpha
		if trans < 0.015 {
			break
		}
	}
	return col.add(sky(d, sun).scale(trans))
}

func BenchmarkAdaptive(b *testing.B) {
	f := newField()
	cam := newCamera()
	sun := sunDir(0.62, 0.4)
	q := qualities[2]
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		for y := 0; y < q.height; y += 4 {
			for x := 0; x < q.width; x += 4 {
				o, d := cam.ray(x, y, q.width, q.height)
				march(f, o, d, sun, q, x, y)
			}
		}
	}
}

func BenchmarkNaive(b *testing.B) {
	f := newField()
	cam := newCamera()
	sun := sunDir(0.62, 0.4)
	q := qualities[2]
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		for y := 0; y < q.height; y += 4 {
			for x := 0; x < q.width; x += 4 {
				o, d := cam.ray(x, y, q.width, q.height)
				naiveMarch(f, o, d, sun, q, x, y)
			}
		}
	}
}
