package main

// Image is a linear-space HDR RGB buffer backed by float32.
type Image struct {
	W, H int
	Pix  []float32 // RGB interleaved, len = W*H*3
}

func NewImage(w, h int) *Image {
	return &Image{W: w, H: h, Pix: make([]float32, w*h*3)}
}

func (im *Image) Clone() *Image {
	out := NewImage(im.W, im.H)
	copy(out.Pix, im.Pix)
	return out
}

// AddScaled returns a fresh image holding a + b*scale.
// The sources are never mutated, so the bloom-off path leaves the
// original buffer bit-identical.
func AddScaled(a, b *Image, scale float32) *Image {
	out := NewImage(a.W, a.H)
	for i := range out.Pix {
		out.Pix[i] = a.Pix[i] + b.Pix[i]*scale
	}
	return out
}

// Energy returns the total summed channel energy of the buffer.
func (im *Image) Energy() float64 {
	var sum float64
	for i := 0; i < len(im.Pix); i += 3 {
		sum += float64(im.Pix[i]) + float64(im.Pix[i+1]) + float64(im.Pix[i+2])
	}
	return sum
}
