package main

import "math"

const extinction = 1.1

// march integrates one view ray: macro-grid empty skipping, density-driven
// adaptive steps, and a fixed light march toward the sun at every sample.
func march(f *field, o, d, sun vec3, q quality, px, py int) vec3 {
	t0, t1, hit := f.rayBox(o, d)
	if !hit {
		return sky(d, sun)
	}
	t0 = math.Max(t0, 0.0)

	// Deterministic per-pixel start jitter (pixel-derived, not frame-derived)
	// removes banding without creating temporal hard edges.
	jit := hash01(px, py, 7)
	t := t0 + jit*q.stepMin*0.5

	trans := 1.0
	col := vec3{}

	for t < t1 {
		p := o.add(d.scale(t))
		cell := f.cellAt(p)
		if !f.inBounds(cell) {
			break
		}
		idx := f.index(cell[0], cell[1], cell[2])
		if !f.occ[idx] {
			// Empty-space jump: DDA walk to the next occupied cell.
			ddaState := f.newDDA(o, d, cell)
			for {
				t = f.advanceCell(&ddaState, o, d)
				if t >= t1 || !f.inBounds(ddaState.cell) {
					break
				}
				next := f.index(ddaState.cell[0], ddaState.cell[1], ddaState.cell[2])
				if f.occ[next] {
					break
				}
			}
			continue
		}

		density := f.densityAt(p)
		cellMax := f.maxD[idx]

		// Adaptive step: long steps in thin/far regions, short steps in the
		// dense core. The mapping is continuous, so tier changes never pop.
		fill := 0.0
		if cellMax > 0 {
			fill = density / cellMax
		}
		step := q.stepMax + (q.stepMin-q.stepMax)*smoothstep(0.02, 0.9, fill)
		// Deterministic position-based micro jitter decorrelates neighboring
		// pixels so coarse steps do not lock into the macro grid and form
		// visible rectangles. It is independent of the sun direction.
		micro := 0.85 + 0.3*hash01(int(math.Floor(p.x*9.7)), int(math.Floor(p.y*9.7)), int(math.Floor(p.z*9.7)))
		step *= micro

		if density > 1e-3 {
			sunTrans, ambient := lightMarch(f, p, sun, q)
			cosT := sun.dot(d)
			phase := henyey(cosT, 0.55)

			sunCol := vec3{1.12, 1.0, 0.82}
			ambCol := vec3{0.68, 0.76, 0.88}
			lit := sunCol.scale(phase * sunTrans * 2.0).add(ambCol.scale(ambient * 0.45))

			dt := density * extinction * step
			alpha := 1.0 - math.Exp(-dt)
			col = col.add(lit.scale(alpha * trans))
			trans *= 1.0 - alpha
			if trans < 0.015 {
				break
			}
		}

		// The next iteration re-derives its cell from the new position and
		// exits on out-of-bounds, so long steps stay safe across cell edges.
		t += step
	}

	// Remaining transmittance composites the sky behind the cloud.
	return col.add(sky(d, sun).scale(trans))
}

// lightMarch integrates optical depth toward the sun. Jitter comes from the
// sample position hash only, so rotating the sun never disorients sampling
// and shading stays continuous across sun angles.
func lightMarch(f *field, p, sun vec3, q quality) (sunTrans, ambient float64) {
	jit := hash01(int(math.Floor(p.x*13.1)), int(math.Floor(p.y*13.1)), int(math.Floor(p.z*13.1)))
	depth := 0.0
	for i := 0; i < q.lightSteps; i++ {
		// Advance along the sun ray by real arc distance. A sub-step jitter
		// breaks banding but the sample positions move with the ray, so the
		// integral is continuous as the sun rotates.
		dist := (float64(i) + 0.25 + 0.5*jit) * q.lightStep
		sp := p.add(sun.scale(dist))
		depth += f.densityAt(sp) * q.lightStep
	}
	sunTrans = math.Exp(-depth * extinction)

	// Ambient grows with local density depth too, keeping shadowed cloud
	// readable instead of collapsing to black.
	ambient = 0.3 + 0.7*math.Exp(-depth*extinction*0.5)
	return sunTrans, ambient
}

func henyey(cosT, g float64) float64 {
	g2 := g * g
	num := 1.0 - g2
	den := 4.0 * math.Pi * math.Pow(1.0+g2-2.0*g*cosT, 1.5)
	return num / den
}

// sky draws a soft vertical gradient plus a broad sun glow; no hard disc.
func sky(d, sun vec3) vec3 {
	h := clamp01(d.y*0.5 + 0.5)
	top := vec3{0.32, 0.52, 0.82}
	horizon := vec3{0.78, 0.83, 0.90}
	base := horizon.add(top.sub(horizon).scale(smoothstep(0.05, 0.9, h)))
	glow := math.Pow(math.Max(0, d.dot(sun)), 12.0) * 0.35
	return base.add(vec3{glow, glow * 0.95, glow * 0.8})
}

// tonemap applies a filmic-ish rolloff and sRGB gamma, both smooth.
func tonemap(c vec3) vec3 {
	mapc := func(v float64) float64 {
		v = v / (1.0 + v)
		return math.Pow(clamp01(v), 1.0/2.2)
	}
	return vec3{mapc(c.x), mapc(c.y), mapc(c.z)}
}

// sunDir builds a normalized sun direction from elevation and azimuth.
func sunDir(elev, azim float64) vec3 {
	return vec3{
		math.Cos(elev) * math.Cos(azim),
		math.Sin(elev),
		math.Cos(elev) * math.Sin(azim),
	}.norm()
}
