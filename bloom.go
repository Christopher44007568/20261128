package main

// BloomParams controls the bloom chain. Radius is expressed as a
// fraction of the image height so the visual halo size is stable
// when the render resolution changes.
type BloomParams struct {
	Enabled   bool
	Threshold float32 // linear luminance knee start
	SoftKnee  float32 // 0..1, width of the soft threshold transition
	Intensity float32 // final additive strength of the bloom term
	Radius    float32 // halo radius as a fraction of image height
	MaxMips   int     // cap on the downsample chain length
}

func DefaultBloomParams() BloomParams {
	return BloomParams{
		Enabled:   true,
		Threshold: 1.0,
		SoftKnee:  0.5,
		Intensity: 1.0,
		Radius:    0.06,
		MaxMips:   6,
	}
}

// thresholdPrefilter extracts the above-threshold energy with a
// soft knee (Unity-style quadratic) so highlights roll off smoothly
// instead of clipping into a hard-edged disc.
func thresholdPrefilter(src *Image, threshold, softKnee float32) *Image {
	out := NewImage(src.W, src.H)
	knee := threshold * softKnee
	for i := 0; i < len(src.Pix); i += 3 {
		r, g, b := src.Pix[i], src.Pix[i+1], src.Pix[i+2]
		brightness := maxf(r, maxf(g, b))
		if brightness <= 0 {
			continue
		}
		soft := brightness - threshold + knee
		soft = clampf(soft, 0, 2*knee)
		soft = soft * soft / (4*knee + 1e-5)
		contribution := maxf(soft, brightness-threshold) / maxf(brightness, 1e-5)
		out.Pix[i] = r * contribution
		out.Pix[i+1] = g * contribution
		out.Pix[i+2] = b * contribution
	}
	return out
}

// downsample halves the resolution with a 2x2 box average. Averaging
// (not summing) keeps mean brightness constant across mip levels.
func downsample(src *Image) *Image {
	w, h := src.W/2, src.H/2
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	out := NewImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var acc [3]float32
			var n float32
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					sx, sy := 2*x+dx, 2*y+dy
					if sx >= src.W || sy >= src.H {
						continue
					}
					si := (sy*src.W + sx) * 3
					acc[0] += src.Pix[si]
					acc[1] += src.Pix[si+1]
					acc[2] += src.Pix[si+2]
					n++
				}
			}
			di := (y*w + x) * 3
			out.Pix[di] = acc[0] / n
			out.Pix[di+1] = acc[1] / n
			out.Pix[di+2] = acc[2] / n
		}
	}
	return out
}
// upsampleTent doubles the resolution with a bilinear (tent) filter.
// Each destination pixel gathers with weights summing to exactly 1,
// so mean brightness — and therefore total energy per unit area — is
// preserved across the upsample instead of amplifying highlights.
func upsampleTent(src *Image, w, h int) *Image {
	out := NewImage(w, h)
	for y := 0; y < h; y++ {
		fy := (float32(y)+0.5)*float32(src.H)/float32(h) - 0.5
		y0 := floori(fy)
		ty := fy - float32(y0)
		for x := 0; x < w; x++ {
			fx := (float32(x)+0.5)*float32(src.W)/float32(w) - 0.5
			x0 := floori(fx)
			tx := fx - float32(x0)
			var acc [3]float32
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					sx := clampi(x0+dx, 0, src.W-1)
					sy := clampi(y0+dy, 0, src.H-1)
					wgt := (1 - absf(tx-float32(dx))) * (1 - absf(ty-float32(dy)))
					si := (sy*src.W + sx) * 3
					acc[0] += src.Pix[si] * wgt
					acc[1] += src.Pix[si+1] * wgt
					acc[2] += src.Pix[si+2] * wgt
				}
			}
			di := (y*w + x) * 3
			out.Pix[di] = acc[0]
			out.Pix[di+1] = acc[1]
			out.Pix[di+2] = acc[2]
		}
	}
	return out
}

// mipWeights distributes the bloom energy across mip levels so the
// effective halo matches Radius (fraction of image height). Wider
// radii push weight toward deeper (blurrier) mips; the weights are
// normalized so total injected energy stays constant.
func mipWeights(radius float32, mips int) []float32 {
	raw := make([]float32, mips)
	center := radius * 16 // heuristic: radius 1/16 -> peak at mip 1
	var sum float32
	for i := range raw {
		d := float32(i+1) - center
		raw[i] = expf(-0.5 * d * d / 1.8)
		sum += raw[i]
	}
	for i := range raw {
		raw[i] /= sum
	}
	return raw
}

// BloomResult carries the composited image plus diagnostics.
type BloomResult struct {
	Composited *Image   // src + bloom (src untouched)
	Bloom      *Image   // the bloom term alone, at src resolution
	Mips       []*Image // thresholded mip chain (for error maps)
}

// ApplyBloom runs threshold -> mip chain -> energy-conserving
// upsample -> additive composite. The input is never written to;
// with Enabled=false the bloom term is zero and Composited is a
// plain copy of the source.
func ApplyBloom(src *Image, p BloomParams) *BloomResult {
	if !p.Enabled {
		return &BloomResult{
			Composited: src.Clone(),
			Bloom:      NewImage(src.W, src.H),
		}
	}
	mips := []*Image{thresholdPrefilter(src, p.Threshold, p.SoftKnee)}
	for len(mips) < p.MaxMips {
		next := downsample(mips[len(mips)-1])
		if next.W < 2 || next.H < 2 {
			break
		}
		mips = append(mips, next)
	}
	weights := mipWeights(p.Radius, len(mips))
	bloom := NewImage(src.W, src.H)
	for level := 1; level < len(mips); level++ {
		up := upsampleTent(mips[level], src.W, src.H)
		w := weights[level]
		for i := range bloom.Pix {
			bloom.Pix[i] += up.Pix[i] * w
		}
	}
	return &BloomResult{
		Composited: AddScaled(src, bloom, p.Intensity),
		Bloom:      bloom,
		Mips:       mips,
	}
}
