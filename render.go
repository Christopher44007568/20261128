package main

// RenderScene shades the scene with Lambert lighting, per-light shadow
// lookups into the atlas, and distance attenuation.
func RenderScene(fb *Framebuffer, tris []Triangle, lights []Light, a *Atlas, camMVP Mat4) {
	ambient := Vec3{0.10, 0.10, 0.12}
	shader := func(v Varying) Vec3 {
		acc := ambient
		for _, l := range lights {
			toL := l.Pos.Sub(v.World)
			d := toL.Len()
			dir := toL.Scale(1 / d)
			lambert := v.Normal.Dot(dir)
			if lambert <= 0 {
				continue
			}
			atten := 1 / (1 + 0.012*d*d)
			s := l.ShadowAt(a, v.World, v.Normal)
			acc = acc.Add(l.Color.Scale(lambert * atten * s))
		}
		c := v.Color
		return Vec3{
			toneMap(acc.X * c.X),
			toneMap(acc.Y * c.Y),
			toneMap(acc.Z * c.Z),
		}
	}
	RasterizeColor(fb, tris, camMVP, shader)
}

func toneMap(x float32) float32 {
	return x / (1 + x)
}
