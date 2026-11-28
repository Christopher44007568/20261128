package road

import "math"

// BankKey is an explicit superelevation keyframe: bank angle (radians) at arc
// length S. Angles between keys are interpolated with a smoothstep ease so the
// cross-section never jumps.
type BankKey struct {
	S    float64
	Bank float64
}

// BankConfig controls automatic superelevation from centerline curvature.
type BankConfig struct {
	MaxBank    float64 // maximum bank angle, radians
	FullCurveK float64 // curvature (1/m) at which MaxBank is reached
	NeutralK   float64 // curvature below this stays flat
	SlewRate   float64 // max |d(bank)/ds|, rad per meter (runout slope)
	Keys       []BankKey
}

// angleFromKappa maps curvature magnitude to a target bank angle. Curvature
// between NeutralK and FullCurveK ramps linearly; beyond FullCurveK it clamps.
func angleFromKappa(kappa float64, cfg BankConfig) float64 {
	if kappa <= cfg.NeutralK {
		return 0
	}
	t := (kappa - cfg.NeutralK) / (cfg.FullCurveK - cfg.NeutralK)
	return cfg.MaxBank * math.Min(1, t)
}

func interpKeys(keys []BankKey, s float64, total float64, closed bool) (float64, bool) {
	if len(keys) == 0 {
		return 0, false
	}
	if !closed {
		if s <= keys[0].S {
			return keys[0].Bank, true
		}
		for i := 1; i < len(keys); i++ {
			if s <= keys[i].S {
				u := (s - keys[i-1].S) / (keys[i].S - keys[i-1].S)
				return keys[i-1].Bank + (keys[i].Bank-keys[i-1].Bank)*smoothstep(u), true
			}
		}
		return keys[len(keys)-1].Bank, true
	}
	// Cyclic interpolation: wrap keys across the seam and treat it as periodic.
	k0 := keys[len(keys)-1]
	k0.S -= total
	kLast := keys[0]
	kLast.S += total
	ext := append([]BankKey{k0}, keys...)
	ext = append(ext, kLast)
	for i := 1; i < len(ext); i++ {
		if s <= ext[i].S {
			u := (s - ext[i-1].S) / (ext[i].S - ext[i-1].S)
			return ext[i-1].Bank + (ext[i].Bank-ext[i-1].Bank)*smoothstep(u), true
		}
	}
	return keys[0].Bank, true
}

// limitSlew walks targets in travel order, limiting how fast the bank can
// change. Closed loops iterate twice so the seam converges to one consistent
// value; open routes are relaxed to flat at both ends.
func limitSlew(target []float64, ds, slew float64, closed bool) []float64 {
	n := len(target)
	bank := make([]float64, n)
	maxStep := slew * ds

	if closed {
		// Seed with the target and alternate forward/backward sweeps. The seam
		// is pinned (station n-1 is always reconciled with station 0) so the
		// relaxed profile converges to a single periodic, slew-limited signal.
		copy(bank, target)
		for pass := 0; pass < 4*n; pass++ {
			for k := 0; k < n; k++ {
				prev := bank[(k-1+n)%n]
				bank[k] = clampTo(bank[k], prev-maxStep, prev+maxStep)
			}
			for k := n - 1; k >= 0; k-- {
				next := bank[(k+1)%n]
				bank[k] = clampTo(bank[k], next-maxStep, next+maxStep)
			}
			// Pin the seam to the average of the two boundary candidates.
			mid := 0.5 * (bank[0] + bank[n-1])
			bank[0], bank[n-1] = mid, mid
		}
		return bank
	}

	bank[0] = 0
	for k := 1; k < n; k++ {
		bank[k] = clampTo(target[k], bank[k-1]-maxStep, bank[k-1]+maxStep)
	}
	// End relaxation: flatten the tail, then sweep forward again to keep the
	// slew limit while honoring the flat end.
	bank[n-1] = 0
	for k := n - 2; k >= 0; k-- {
		bank[k] = clampTo(bank[k], bank[k+1]-maxStep, bank[k+1]+maxStep)
	}
	for k := 1; k < n; k++ {
		bank[k] = clampTo(bank[k], bank[k-1]-maxStep, bank[k-1]+maxStep)
	}
	return bank
}

func clampTo(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Superelevation computes the bank angle (radians) per station. Positive angle
// raises the outer edge of the curve so the vehicle sits on the road instead
// of hanging over it. Explicit keyframes override the curvature model.
func Superelevation(stations []Station, frames []Frame, total float64, cfg BankConfig, closed bool) []float64 {
	n := len(stations)
	ds := total / float64(map[bool]int{true: n, false: n - 1}[closed])

	target := make([]float64, n)
	for i := range stations {
		if v, ok := interpKeys(cfg.Keys, stations[i].S, total, closed); ok {
			target[i] = v
			continue
		}
		angle := angleFromKappa(stations[i].Kappa, cfg)
		// Sign: bank toward the center of curvature. The curvature vector points
		// toward the inside of the bend, so its projection on the lateral axis
		// selects the sign (R points to the right of travel).
		sign := stations[i].CurveVec.Dot(frames[i].R)
		if sign < 0 {
			angle = -angle
		}
		target[i] = angle
	}

	if cfg.SlewRate <= 0 {
		return target
	}
	return limitSlew(target, ds, cfg.SlewRate, closed)
}
