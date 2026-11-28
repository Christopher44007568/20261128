package main

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

type Camera struct {
	Origin     Vec3
	Fwd        Vec3
	Right      Vec3
	Up         Vec3
	TanHalfFov float64
	Aspect     float64
}

func NewCamera(from, to, up Vec3, fovDeg, aspect float64) Camera {
	fwd := to.Sub(from).Norm()
	right := fwd.Cross(up).Norm()
	return Camera{
		Origin:     from,
		Fwd:        fwd,
		Right:      right,
		Up:         right.Cross(fwd).Norm(),
		TanHalfFov: math.Tan(fovDeg * math.Pi / 360),
		Aspect:     aspect,
	}
}

// Ray maps normalized pixel coords (u, v in [0,1]) to a world ray.
func (c Camera) Ray(u, v float64) (Vec3, Vec3) {
	x := (2*u - 1) * c.TanHalfFov * c.Aspect
	y := (1 - 2*v) * c.TanHalfFov
	dir := c.Fwd.Add(c.Right.Mul(x)).Add(c.Up.Mul(y)).Norm()
	return c.Origin, dir
}

var lightDir = V(0.55, 0.8, 0.35).Norm()

func sky(rd Vec3) Vec3 {
	t := clamp(0.5*(rd.Y+1), 0, 1)
	col := lerp3(V(0.78, 0.82, 0.88), V(0.22, 0.45, 0.85), t)
	sun := math.Pow(math.Max(rd.Dot(lightDir), 0), 350)
	return col.Add(V(1, 0.95, 0.8).Mul(sun * 0.8))
}

func shade(sc *Scene, p, n, rd Vec3, shadows bool) Vec3 {
	if n.Dot(rd) > 0 {
		n = n.Mul(-1) // two-sided: interior exit surfaces face the camera
	}
	mat := V(0.42, 0.29, 0.19)
	if n.Y > 0.95 && p.Y < sc.GroundY+0.02 {
		checker := math.Mod(math.Floor(p.X)+math.Floor(p.Z), 2)
		mat = V(0.46, 0.50, 0.40).Mul(0.85 + 0.15*checker)
	}
	dif := math.Max(n.Dot(lightDir), 0)
	fill := 0.15 * math.Max(n.Dot(V(-0.6, 0.2, -0.4).Norm()), 0)
	sh := 1.0
	if shadows && dif > 0 {
		cfg := TraceConfig{EpsAbs: 1e-3, EpsRel: 1e-3, MaxSteps: 160, TMax: 60}
		if Trace(sc, p.Add(n.Mul(3e-3)), lightDir, cfg).Hit {
			sh = 0.25
		}
	}
	amb := 0.32 + 0.10*math.Max(n.Y, 0)
	col := mat.Mul(amb + fill + 0.9*dif*sh)
	half := lightDir.Sub(rd).Norm()
	spec := math.Pow(math.Max(n.Dot(half), 0), 24) * 0.12 * sh
	return col.Add(V(spec, spec, spec))
}

// heatColor maps a normalized step count to a blue->red palette.
func heatColor(t float64) Vec3 {
	t = clamp(t, 0, 1)
	stops := []Vec3{
		V(0.05, 0.05, 0.25),
		V(0.05, 0.45, 0.75),
		V(0.10, 0.75, 0.45),
		V(0.95, 0.85, 0.20),
		V(0.90, 0.15, 0.10),
	}
	x := t * float64(len(stops)-1)
	i := int(math.Min(x, float64(len(stops)-2)))
	return lerp3(stops[i], stops[i+1], x-float64(i))
}

func toRGBA(c Vec3, gamma bool) color.RGBA {
	conv := func(x float64) uint8 {
		x = clamp(x, 0, 1)
		if gamma {
			x = math.Pow(x, 1/2.2)
		}
		return uint8(x*255 + 0.5)
	}
	return color.RGBA{R: conv(c.X), G: conv(c.Y), B: conv(c.Z), A: 255}
}

// renderImage evaluates pixel(ro, rd) per sample over a w x h grid,
// parallelized across row bands. samples=1 disables supersampling.
func renderImage(w, h, samples int, cam Camera, gamma bool, pixel func(ro, rd Vec3) Vec3) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bands := runtime.NumCPU()
	if bands > h {
		bands = h
	}
	var wg sync.WaitGroup
	for b := 0; b < bands; b++ {
		y0 := b * h / bands
		y1 := (b + 1) * h / bands
		wg.Add(1)
		go func(y0, y1 int) {
			defer wg.Done()
			for y := y0; y < y1; y++ {
				for x := 0; x < w; x++ {
					acc := Vec3{}
					for sy := 0; sy < samples; sy++ {
						for sx := 0; sx < samples; sx++ {
							u := (float64(x) + (float64(sx)+0.5)/float64(samples)) / float64(w)
							v := (float64(y) + (float64(sy)+0.5)/float64(samples)) / float64(h)
							ro, rd := cam.Ray(u, v)
							acc = acc.Add(pixel(ro, rd))
						}
					}
					acc = acc.Mul(1 / float64(samples*samples))
					img.SetRGBA(x, y, toRGBA(acc, gamma))
				}
			}
		}(y0, y1)
	}
	wg.Wait()
	return img
}
