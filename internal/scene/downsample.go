package scene

import "halfres-upscale/upscale"

// Downsample area-filters premultiplied color and alpha into a half-resolution
// frame. The depth guide keeps the nearest layer that contributed meaningful
// coverage, which prevents a silhouette from becoming a soft depth ramp.
func Downsample(src *upscale.Frame, factor int) *upscale.Frame {
	if factor <= 0 {
		panic("scene: downsample factor must be positive")
	}
	dst := upscale.NewFrame(src.Width/factor, src.Height/factor)
	invArea := 1 / float64(factor*factor)
	for y := 0; y < dst.Height; y++ {
		for x := 0; x < dst.Width; x++ {
			var pr, pg, pb, pa float64
			nearest := depthFar
			found := false
			for sy := y * factor; sy < (y+1)*factor; sy++ {
				for sx := x * factor; sx < (x+1)*factor; sx++ {
					c := src.At(sx, sy)
					pr += c.R * c.A
					pg += c.G * c.A
					pb += c.B * c.A
					pa += c.A
					if c.A > 1e-5 {
						found = true
						if src.DepthAt(sx, sy) < nearest {
							nearest = src.DepthAt(sx, sy)
						}
					}
				}
			}
			i := dst.Index(x, y)
			pa *= invArea
			if pa > 1e-12 {
				dst.Pixels[i] = upscale.Color{
					R: clamp((pr*invArea)/pa, 0, 1),
					G: clamp((pg*invArea)/pa, 0, 1),
					B: clamp((pb*invArea)/pa, 0, 1),
					A: clamp(pa, 0, 1),
				}
			}
			if found {
				dst.Depth[i] = nearest
			} else {
				dst.Depth[i] = depthFar
			}
		}
	}
	return dst
}
