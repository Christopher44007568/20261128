package mathutil

func Halton(index, base int) float64 {
	f := 1.0
	result := 0.0
	i := index
	for i > 0 {
		f /= float64(base)
		result += f * float64(i%base)
		i /= base
	}
	return result
}

func Jitter(frame int) (x, y float64) {
	// Radical inverse starts at 1 so frame zero is not exactly on the pixel center.
	i := frame%32 + 1
	return Halton(i, 2) - 0.5, Halton(i, 3) - 0.5
}
