package upscale

// Bilinear performs center-aligned bilinear magnification. Alpha is filtered
// as fractional coverage and color is filtered in premultiplied space, so
// transparent pixels cannot introduce a dark fringe.
func Bilinear(src *Frame, scale int) *Frame {
	dst := newOutput(src, scale)
	for y := 0; y < dst.Height; y++ {
		sy := targetCoord(y, scale)
		for x := 0; x < dst.Width; x++ {
			sx := targetCoord(x, scale)
			i := dst.Index(x, y)
			dst.Pixels[i] = bilinear(src, sx, sy)
			dst.Depth[i] = nearestDepth(src, sx, sy)
		}
	}
	return dst
}

func newOutput(src *Frame, scale int) *Frame {
	if scale <= 0 {
		panic("upscale: scale must be positive")
	}
	return NewFrame(src.Width*scale, src.Height*scale)
}
