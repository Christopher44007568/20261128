package icecrack

import "math"

// Tip is an active crack front. The network is a forest of these fronts that
// only merge through the connectivity-protected addCell path.
type Tip struct {
	X, Y     int
	Heading  float64
	Energy   float64
	Depth    float64
	Branches int
	Steps    int
	MaxSteps int
	Length   int // cells grown from this front's origin
	Reach    int // length beyond which the depth envelope tapers to zero
}

type tips struct {
	items []*Tip
}

func (w *World) spawnTip(fromCell int, heading, energy, depth float64) *Tip {
	w.TipCount++
	t := &Tip{
		X:        fromCell % w.N,
		Y:        fromCell / w.N,
		Heading:  normalizeAngle(heading),
		Energy:   energy,
		Depth:    depth,
		MaxSteps: w.N,
		Reach:    int(energy * float64(w.N) * 0.16),
	}
	w.active.items = append(w.active.items, t)
	return t
}

// grow advances every crack front in rounds until none can move.
func (w *World) grow() {
	for len(w.active.items) > 0 {
		next := w.active.items[:0]
		for _, t := range w.active.items {
			if alive := w.advance(t); alive {
				next = append(next, t)
			}
		}
		w.active.items = next
	}
}

// advance performs one growth step for a single tip.
func (w *World) advance(t *Tip) bool {
	if t.Energy <= 0.02 || t.Steps >= t.MaxSteps || t.Depth <= 0.02 {
		return false
	}

	// Steering: blend momentum with the local tensile-stress direction. When a
	// front is blocked by the topology guard, try progressively wider headings
	// so cracks bend around obstacles instead of dying on first contact.
	var target int
	found := false
	for _, wiggle := range []float64{0.4, 0.85, 1.3, 1.9} {
		heading := t.Heading + w.Rng.Range(-wiggle, wiggle)
		if k := w.Lake.At(t.X, t.Y); k >= 0 && w.Lake.Inside[k] {
			heading = angleLerp(heading, w.Stress.Angle[k], 0.1)
		}
		candidate, ok := w.chooseTarget(t, heading)
		if ok && w.canRemove(candidate) {
			target, found, t.Heading = candidate, true, normalizeAngle(heading)
			break
		}
	}
	if !found {
		return false
	}

	// Reaching the bank: the front terminates at the shore-adjacent cell.
	if w.Lake.Shore[target] {
		t.Energy = 0
	}

	// Depth profile: deepen under high stress early on, then taper with the
	// front's length envelope so crack tips thin out instead of every long crack
	// penetrating the full ice thickness.
	t.Length++
	envelope := 1.0
	if t.Reach > 0 && t.Length > t.Reach/2 {
		envelope = clamp(2.0*(1.0-float64(t.Length)/float64(t.Reach)), 0.08, 1.0)
	}
	newDepth := (t.Depth + 0.022*w.Stress.Magnitude[target] + w.Rng.Range(-0.01, 0.01)) * envelope
	newDepth = clamp(newDepth, 0.05, 1)
	accepted, junction := w.addCell(target, newDepth)
	if !accepted {
		return false
	}

	t.X, t.Y = target%w.N, target/w.N
	t.Depth = w.Depth[target]
	t.Steps++

	// Growth cost rises with depth; shallow cracks have limited reach.
	t.Energy -= 0.006 + 0.012*t.Depth

	if junction {
		t.Energy *= 0.85
	}

	// Branching: each front may split at most twice, more readily under high stress.
	if t.Branches < 2 && t.Energy > 0.25 && t.Steps > 2 {
		chance := 0.08 + 0.16*w.Stress.Magnitude[target]
		if w.Rng.Float64() < chance {
			w.branch(t)
		}
	}
	return t.Energy > 0.02 && t.Steps < t.MaxSteps
}

// chooseTarget picks the valid 4-connected neighbor best aligned with heading.
func (w *World) chooseTarget(t *Tip, heading float64) (int, bool) {
	type candidate struct {
		k     int
		score float64
	}
	var best [2]candidate
	found := 0
	for _, d := range neighbor4 {
		nx, ny := t.X+d.dx, t.Y+d.dy
		k := w.Lake.At(nx, ny)
		if k < 0 || !w.Lake.Inside[k] || w.Crack[k] {
			continue
		}
		cellAngle := math.Atan2(float64(d.dy), float64(d.dx))
		delta := normalizeAngle(cellAngle - heading)
		if delta > math.Pi {
			delta -= 2 * math.Pi
		}
		align := 1.0 - math.Abs(delta)/math.Pi
		score := align + 0.25*w.Stress.Magnitude[k] + w.Rng.Range(0, 0.15)
		if found < 2 || score > best[1].score {
			entry := candidate{k, score}
			if found == 0 || score > best[0].score {
				best[1] = best[0]
				best[0] = entry
			} else {
				best[1] = entry
			}
			if found < 2 {
				found++
			}
		}
	}
	if found == 0 {
		return -1, false
	}
	return best[0].k, true
}

// branch spawns a child front at a typical Y-junction angle and keeps both alive.
func (w *World) branch(t *Tip) {
	t.Branches++
	w.BranchCount++
	sign := 1.0
	if w.Rng.Float64() < 0.5 {
		sign = -1
	}
	child := w.spawnTip(w.Lake.At(t.X, t.Y),
		normalizeAngle(t.Heading+sign*w.Rng.Range(0.5, 1.15)),
		t.Energy*w.Rng.Range(0.55, 0.8),
		t.Depth*0.9)
	child.Branches = t.Branches
	t.Heading = normalizeAngle(t.Heading - sign*w.Rng.Range(0.2, 0.55))
	t.Energy *= 0.75
}
