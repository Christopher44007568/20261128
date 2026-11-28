package main

// Scene couples the tree BVH with an analytic ground plane. The
// minimum of exact distances is again an exact distance, so sphere
// tracing stays conservative.
type Scene struct {
	Tree    *BVH
	GroundY float64
	Ground  bool
}

func (s *Scene) Dist(p Vec3) float64 {
	d := s.Tree.Dist(p)
	if s.Ground {
		if g := p.Y - s.GroundY; g < d {
			d = g
		}
	}
	return d
}

type TraceConfig struct {
	EpsAbs   float64 // absolute hit threshold (safe, feature-aware)
	EpsRel   float64 // per-unit-distance growth of the coarse threshold
	MaxSteps int
	TMax     float64
}

type TraceResult struct {
	Hit    bool
	T      float64
	Steps  int  // sphere-tracing steps taken (drives the heatmap)
	Inside bool // ray started inside the tree; T is the exit surface
}

// Trace marches a ray through the scene with hierarchical sphere
// tracing. Key properties:
//
//   - Step sizes come from exact SDF values accelerated by BVH
//     minimum distance bounds, so thin twigs are never overstepped.
//   - The coarse hit threshold grows with t (EpsRel), but every
//     candidate is refined against the fixed safe threshold EpsAbs;
//     a grazing ray whose closest approach never reaches EpsAbs is
//     classified as a near miss and keeps marching, so background
//     is never reported as a hit.
//   - Rays starting inside the tree (negative SDF) march on the
//     negated field and bisect the sign crossing to find the exit
//     surface.
func Trace(sc *Scene, ro, rd Vec3, cfg TraceConfig) TraceResult {
	inside := sc.Dist(ro) < 0
	t := 0.0
	prevT := 0.0
	steps := 0
	nearMisses := 0

	for steps < cfg.MaxSteps && t <= cfg.TMax {
		p := ro.Add(rd.Mul(t))
		d := sc.Dist(p)
		steps++

		if inside {
			if d > 0 {
				// Crossed the exit surface: bisect the sign change.
				lo, hi := prevT, t
				for i := 0; i < 48; i++ {
					mid := 0.5 * (lo + hi)
					if sc.Dist(ro.Add(rd.Mul(mid))) > 0 {
						hi = mid
					} else {
						lo = mid
					}
				}
				return TraceResult{Hit: true, T: 0.5 * (lo + hi), Steps: steps, Inside: true}
			}
			if -d < cfg.EpsAbs {
				return TraceResult{Hit: true, T: t, Steps: steps, Inside: true}
			}
			prevT = t
			t += -d
			continue
		}

		eps := cfg.EpsAbs + cfg.EpsRel*t
		if d < eps {
			hitT, resumeT, resumeD, ok := refineHit(sc, ro, rd, t, d, cfg, &steps)
			if ok {
				return TraceResult{Hit: true, T: hitT, Steps: steps}
			}
			// Near miss (typical for grazing rays): resume past the
			// closest approach with a guaranteed minimum advance.
			nearMisses++
			if nearMisses > 32 {
				return TraceResult{Hit: false, Steps: steps}
			}
			t = resumeT + maxF(resumeD, cfg.EpsAbs)
			continue
		}

		prevT = t
		t += d
	}
	return TraceResult{Hit: false, Steps: steps}
}

// refineHit continues marching from a coarse-threshold candidate
// with the strict safe threshold. A genuine surface converges
// geometrically; a grazing near miss bottoms out and the distance
// starts increasing again, which is detected and rejected.
func refineHit(sc *Scene, ro, rd Vec3, t, d float64, cfg TraceConfig, steps *int) (hitT, resumeT, resumeD float64, ok bool) {
	for i := 0; i < 48; i++ {
		if d < cfg.EpsAbs {
			return t, 0, 0, true
		}
		t += d
		if t > cfg.TMax {
			return 0, t, d, false
		}
		nd := sc.Dist(ro.Add(rd.Mul(t)))
		*steps++
		if nd > d && d > cfg.EpsAbs {
			return 0, t, nd, false // distance rising again: near miss
		}
		d = nd
	}
	return 0, t, d, false
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Normal estimates the SDF gradient with central differences.
func Normal(sc *Scene, p Vec3) Vec3 {
	const h = 1e-4
	dx := sc.Dist(p.Add(V(h, 0, 0))) - sc.Dist(p.Add(V(-h, 0, 0)))
	dy := sc.Dist(p.Add(V(0, h, 0))) - sc.Dist(p.Add(V(0, -h, 0)))
	dz := sc.Dist(p.Add(V(0, 0, h))) - sc.Dist(p.Add(V(0, 0, -h)))
	return V(dx, dy, dz).Norm()
}
