package main

// rng is a tiny deterministic LCG so the simulation needs no external deps
// and produces identical trees across runs.
type rng struct {
	state uint64
}

func newRng(seed int64) *rng {
	return &rng{state: uint64(seed)*6364136223846793005 + 1442695040888963407}
}

func (r *rng) next() uint64 {
	r.state = r.state*6364136223846793005 + 1442695040888963407
	return r.state
}

func (r *rng) float() float64 {
	return float64(r.next()>>11) / float64(uint64(1)<<53)
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
