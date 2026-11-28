package main

import (
	"math"
)

// LeafSample is the continuous source truth at one point in leaf space.
// Alpha is conservative coverage (1 = fully opaque), Vein is a stylistic
// mask shared by the colour render and the shadow coverage budget.
type LeafSample struct {
	Alpha float64
	Vein  float64
	Edge  float64
	Hole  float64
	Tone  float64
}

const (
	leafTipY     = -0.98
	leafBaseY    = 0.92
	stemEndY     = 1.07
	baseAlpha    = 0.285
	veinAlpha    = 0.965
	clipAlpha    = 0.52
	leafWidth    = 0.447
	leafTeeth    = 9.0
	veinPairs    = 11
	shadowScale  = 132.0
	textureScale = 112.0
)

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func smoothstep(lo, hi, x float64) float64 {
	if hi == lo {
		if x < lo {
			return 0
		}
		return 1
	}
	t := clamp((x-lo)/(hi-lo), 0, 1)
	return t * t * (3 - 2*t)
}

func mix(a, b, t float64) float64 {
	return a + (b-a)*t
}

func centerLine(v float64) float64 {
	return 0.016*math.Sin(2.25*(v+0.10)) + 0.007*math.Sin(5.1*v)
}

// leafHalfWidth describes the serrated silhouette in leaf-normalized space.
func leafHalfWidth(v float64) float64 {
	if v <= leafTipY || v >= leafBaseY {
		return 0
	}
	t := (v - leafTipY) / (leafBaseY - leafTipY)
	profile := math.Pow(math.Sin(math.Pi*t), 0.58)
	profile *= 1 - 0.10*math.Pow(t, 3)
	envelope := smoothstep(0, 0.075, t) * smoothstep(0, 0.085, 1-t)
	wave := 0.5 + 0.5*math.Cos(2*math.Pi*leafTeeth*t+0.30)
	tooth := 0.032 * envelope * math.Pow(wave, 1.65)
	return leafWidth*profile + tooth
}

func holeWeights(u, v float64) float64 {
	type hole struct {
		x, y, rx, ry, angle float64
	}
	holes := [...]hole{
		{-0.285, -0.245, 0.118, 0.156, -0.24},
		{0.213, 0.148, 0.103, 0.132, 0.35},
	}
	mask := 0.0
	for _, h := range holes {
		dx, dy := u-h.x, v-h.y
		c, s := math.Cos(h.angle), math.Sin(h.angle)
		x := c*dx + s*dy
		y := -s*dx + c*dy
		q := math.Hypot(x/h.rx, y/h.ry)
		// Soft rims are deliberately several texture pixels wide so the
		// penumbra has an analytically resolvable transmission value.
		w := 1 - smoothstep(0.91, 1.08, q)
		if w > mask {
			mask = w
		}
	}
	return mask
}

func segmentDistance(px, py, ax, ay, bx, by float64) (float64, float64) {
	vx, vy := bx-ax, by-ay
	den := vx*vx + vy*vy
	t := 0.0
	if den > 1e-12 {
		t = clamp(((px-ax)*vx+(py-ay)*vy)/den, 0, 1)
	}
	qx, qy := ax+t*vx, ay+t*vy
	return math.Hypot(px-qx, py-qy), t
}

func softLine(d, half, feather float64) float64 {
	return 1 - smoothstep(half-feather, half+feather, d)
}

// veinMask evaluates the midrib, lateral veins and a short petiole.
func veinMask(u, v float64) float64 {
	cx := centerLine(v)
	centralWidth := 0.0125 + 0.0030*(1-smoothstep(-0.5, 0.9, v))
	central := softLine(math.Abs(u-cx), centralWidth, 0.0035)
	if v > 0.58 {
		stemWidth := 0.0105 + 0.0025*(1-smoothstep(0.6, stemEndY, v))
		stem := softLine(math.Abs(u-cx), stemWidth, 0.0025)
		stem *= smoothstep(0.56, 0.76, v) * (1 - smoothstep(stemEndY-0.025, stemEndY+0.025, v))
		central = math.Max(central, stem)
	}

	lateral := 0.0
	for i := 0; i < veinPairs; i++ {
		t := float64(i) / float64(veinPairs-1)
		y0 := mix(-0.79, 0.66, t)
		err := float64(i%2) * 0.004
		y1 := y0 - 0.195 - 0.012*math.Sin(float64(i)*1.7)
		wx := leafHalfWidth(y1)
		ex := (0.88 + 0.05*math.Sin(float64(i)*2.3)) * math.Max(0.004, wx)
		side := 1.0
		if i%2 == 1 {
			side = -1.0
		}
		ax, ay := centerLine(y0)+side*err, y0
		bx, by := side*ex, y1
		d, along := segmentDistance(u, v, ax, ay, bx, by)
		width := mix(0.0067, 0.0035, along)
		w := softLine(d, width, 0.0024)
		w *= 0.93
		if w > lateral {
			lateral = w
		}
	}
	return clamp(math.Max(central, 0.86*lateral), 0, 1)
}

func textureMottle(u, v float64) float64 {
	n := math.Sin(91*u+37*v+1.7) * math.Sin(53*v-21*u+0.4)
	n += 0.55 * math.Sin(147*u-83*v+2.1)
	n += 0.25 * math.Sin(249*u+191*v)
	return 0.5 + 0.5*n/1.8
}

func sampleLeaf(u, v float64) LeafSample {
	if v < leafTipY-0.02 || v > stemEndY+0.03 || math.Abs(u) > leafWidth+0.07 {
		return LeafSample{}
	}
	hw := leafHalfWidth(v)
	inside := math.Abs(u) < hw

	if !inside {
		if v < leafBaseY-0.04 || v > stemEndY+0.02 {
			return LeafSample{}
		}
		sm := softLine(math.Abs(u-centerLine(v)), 0.010, 0.0025)
		sm *= smoothstep(leafBaseY-0.035, leafBaseY+0.025, v)
		sm *= 1 - smoothstep(stemEndY-0.025, stemEndY+0.02, v)
		if sm <= 0 {
			return LeafSample{}
		}
		tone := textureMottle(u, v)
		return LeafSample{Alpha: veinAlpha * sm, Vein: sm, Edge: sm, Tone: tone}
	}

	hole := holeWeights(u, v)
	edge := smoothstep(0, 1, clamp((hw-math.Abs(u))/0.016, 0, 1))
	vein := veinMask(u, v)
	vein *= 1 - hole
	tone := textureMottle(u, v)
	base := baseAlpha*(0.93+0.11*tone) + 0.018*edge*edge
	alpha := base
	if vein > 0 {
		alpha = math.Max(alpha, veinAlpha*vein)
	}
	alpha *= 1 - hole
	return LeafSample{Alpha: clamp(alpha, 0, 1), Vein: vein, Edge: edge, Hole: hole, Tone: tone}
}

func leafColor(s LeafSample) (float64, float64, float64) {
	n := 0.5 * (s.Tone - 0.5)
	r := 0.58 + 0.06*n
	g := 0.70 + 0.05*n
	b := 0.47 + 0.04*n
	vr, vg, vb := 0.12, 0.64, 0.14
	w := clamp(s.Vein*1.08, 0, 1)
	r = mix(r, vr, w)
	g = mix(g, vg, w)
	b = mix(b, vb, w)
	// The midrib catches a little more light than the surrounding tissue.
	r += 0.025 * s.Vein
	g += 0.045 * s.Vein
	b += 0.018 * s.Vein
	return clamp(r, 0, 1), clamp(g, 0, 1), clamp(b, 0, 1)
}
