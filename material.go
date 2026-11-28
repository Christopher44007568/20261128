package main

import "math"

func smoothstep(edge0, edge1, x float64) float64 {
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

func fract(x float64) float64 {
	return x - math.Floor(x)
}

func tileEdge(p float64, scale float64) float64 {
	d := fract(p / scale)
	return math.Min(d, 1-d) * scale
}

func (m Material) SurfaceColor(point Vec3) Color {
	switch m.Texture {
	case TextureFloor:
		tile := 1.25
		ix := int(math.Floor(point.X / tile))
		iz := int(math.Floor(point.Z / tile))
		c := m.Albedo
		if (ix+iz)&1 != 0 {
			c = m.Albedo.Lerp(m.Accent, 0.22)
		}
		edgeX := tileEdge(point.X, tile)
		edgeZ := tileEdge(point.Z, tile)
		grid := 1 - smoothstep(0.018, 0.055, math.Min(edgeX, edgeZ))
		wear := 0.5 + 0.5*math.Sin(point.X*0.83+point.Z*0.37)
		return c.Lerp(m.Accent, 0.55*grid+0.04*wear)

	case TexturePanel:
		jointX := 1 - smoothstep(0.012, 0.04, tileEdge(point.X, 1.45))
		jointY := 1 - smoothstep(0.012, 0.04, tileEdge(point.Y, 0.92))
		joints := math.Max(jointX, jointY)
		band := 0.5 + 0.5*math.Sin(point.Y*6.0)
		return m.Albedo.
			Lerp(m.Accent, 0.45*joints+0.06*band)

	case TextureBrick:
		row := math.Floor(point.Y / 0.30)
		offset := 0.0
		if int(row)&1 != 0 {
			offset = 0.31
		}
		mortarY := 1 - smoothstep(0.012, 0.035, tileEdge(point.Y, 0.30))
		mortarX := 1 - smoothstep(0.012, 0.035, tileEdge(point.X+offset, 0.62))
		brickTone := 0.5 + 0.5*math.Sin(point.X*3.7+row*1.3)
		c := m.Albedo.Lerp(m.Accent, 0.16*brickTone)
		return c.Lerp(Color{0.075, 0.065, 0.06}, 0.65*math.Max(mortarX, mortarY))

	case TextureMetal:
		streak := 0.5 + 0.5*math.Sin(point.Y*23+point.X*7)
		return m.Albedo.Lerp(m.Accent, 0.18*streak)

	default:
		return m.Albedo
	}
}
