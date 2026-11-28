package main

// rng 可重复的确定性伪随机源（xorshift64*，无需第三方组件）
type rng struct {
	state uint64
}

func newRNG(seed int64) *rng {
	s := uint64(seed)
	if s == 0 {
		s = 0x9E3779B97F4A7C15
	}
	return &rng{state: s}
}

func (r *rng) next() uint64 {
	x := r.state
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.state = x
	return x * 0x2545F4914F6CDD1D
}

// intn 返回 [0,n)
func (r *rng) intn(n int) int {
	if n <= 0 {
		panic("intn: non-positive bound")
	}
	return int(r.next() % uint64(n))
}

// chance 返回 true 的概率为 p
func (r *rng) chance(p float64) bool {
	return float64(r.next()>>11)/float64(uint64(1)<<53) < p
}
