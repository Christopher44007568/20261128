package main

// EnergyErrorMap measures where the downsample/upsample round trip
// fails to conserve local energy. For each mip level it compares the
// mip against the tent-upsampled next-deeper mip; the per-pixel
// relative residual is accumulated (max over levels) onto a
// full-resolution field, then normalized to 0..1 for display.
func EnergyErrorMap(mips []*Image, w, h int) *Image {
	field := NewImage(w, h)
	for level := 0; level+1 < len(mips); level++ {
		hi := mips[level]
		up := upsampleTent(mips[level+1], hi.W, hi.H)
		res := NewImage(hi.W, hi.H)
		for i := 0; i < len(hi.Pix); i += 3 {
			for c := 0; c < 3; c++ {
				a, b := hi.Pix[i+c], up.Pix[i+c]
				res.Pix[i+c] = absf(a-b) / (absf(a) + 1e-4)
			}
		}
		upRes := upsampleTent(res, w, h)
		for i := 0; i < len(field.Pix); i += 3 {
			v := maxf(upRes.Pix[i], maxf(upRes.Pix[i+1], upRes.Pix[i+2]))
			if v > field.Pix[i] {
				field.Pix[i] = v
				field.Pix[i+1] = v
				field.Pix[i+2] = v
			}
		}
	}
	var maxV float32
	for i := 0; i < len(field.Pix); i += 3 {
		maxV = maxf(maxV, field.Pix[i])
	}
	if maxV > 0 {
		for i := range field.Pix {
			field.Pix[i] /= maxV
		}
	}
	return field
}
