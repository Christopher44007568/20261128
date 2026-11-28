package main

import (
	"math"
	"math/rand"
)

// branchDir rotates dir by tilt away from itself, at azimuth az
// around it, producing a child branch direction.
func branchDir(dir Vec3, az, tilt float64) Vec3 {
	up := dir.Norm()
	helper := V(0, 1, 0)
	if math.Abs(up.Y) > 0.9 {
		helper = V(1, 0, 0)
	}
	u := up.Cross(helper).Norm()
	v := up.Cross(u)
	return up.Mul(math.Cos(tilt)).
		Add(u.Mul(math.Cos(az) * math.Sin(tilt))).
		Add(v.Mul(math.Sin(az) * math.Sin(tilt)))
}

// generateTree grows a deterministic recursive branching skeleton.
// Radii taper along each segment and shrink with depth, so the
// outermost twigs are thin features that stress-test the tracer.
func generateTree(seed int64, depth int) []Segment {
	rng := rand.New(rand.NewSource(seed))
	segs := make([]Segment, 0, 1024)

	var grow func(pos, dir Vec3, length, radius float64, level int)
	grow = func(pos, dir Vec3, length, radius float64, level int) {
		end := pos.Add(dir.Mul(length))
		tipR := radius * 0.62
		if level == depth {
			tipR = radius * 0.35
		}
		segs = append(segs, Segment{A: pos, B: end, R0: radius, R1: tipR})
		if level >= depth {
			return
		}
		n := 2
		if level == 0 || rng.Float64() < 0.55 {
			n = 3
		}
		for i := 0; i < n; i++ {
			az := rng.Float64() * 2 * math.Pi
			tilt := 0.35 + rng.Float64()*0.45
			nd := branchDir(dir, az, tilt).Norm()
			nl := length * (0.62 + rng.Float64()*0.18)
			grow(end, nd, nl, tipR*0.9, level+1)
		}
	}
	grow(V(0, 0, 0), V(0, 1, 0), 2.6, 0.34, 0)
	return segs
}
