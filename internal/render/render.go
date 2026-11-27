package render

import (
	"image"
	"math"
	"sync"
)

type RenderConfig struct {
	Width, Height int
	Shadow        ShadowSettings
	FrameSeed     uint32
	Samples       int
}

func Render(scene Scene, camera Camera, shadow *ShadowMap, cfg RenderConfig) *image.RGBA {
	if cfg.Width < 1 || cfg.Height < 1 {
		panic("render: invalid dimensions")
	}
	aa := cfg.Samples
	if aa < 1 {
		aa = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	workers := 8
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for y := worker; y < cfg.Height; y += workers {
				for x := 0; x < cfg.Width; x++ {
					color := V3{}
					for sy := 0; sy < aa; sy++ {
						for sx := 0; sx < aa; sx++ {
							u := (float64(x) + (float64(sx)+0.5)/float64(aa)) / float64(cfg.Width)
							v := (float64(y) + (float64(sy)+0.5)/float64(aa)) / float64(cfg.Height)
							color = color.Add(tracePixel(scene, camera.Ray(u, v), shadow, cfg, x, y))
						}
					}
					color = color.Mul(1 / float64(aa*aa))
					r, g, b, a := color.RGBA8()
					i := (y*cfg.Width + x) * 4
					img.Pix[i+0], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, a
				}
			}
		}(worker)
	}
	wg.Wait()
	return img
}

func tracePixel(scene Scene, ray Ray, shadow *ShadowMap, cfg RenderConfig, x, y int) Color {
	hit, ok := scene.Intersect(ray)
	if !ok {
		return skyColor(ray.Dir)
	}
	seed := uint32(x*73856093) ^ uint32(y*19349663) ^ cfg.Shadow.FrameSeed
	return shade(scene, hit, shadow, cfg.Shadow, seed).Add(fog(hit.Point, ray))
}

func skyColor(dir V3) Color {
	t := clamp(dir.Y*1.8+0.15, 0, 1)
	horizon := Color{0.34, 0.39, 0.43}
	zenith := Color{0.055, 0.085, 0.13}
	return mix(horizon, zenith, t)
}

func fog(p V3, ray Ray) Color {
	d := p.Sub(ray.Origin).Length()
	t := clamp((d-24)/80, 0, 0.22)
	return skyColor(ray.Dir).Mul(t)
}

func shade(scene Scene, hit Hit, shadow *ShadowMap, cfg ShadowSettings, seed uint32) Color {
	base := hitBaseColor(scene, hit)
	normal := hit.Normal
	lightDir := scene.LightDir.Normalize()
	toLight := lightDir.Mul(-1)
	ndotl := math.Max(0, normal.Dot(toLight))
	visibility := shadow.Visibility(scene, hit.Point, normal, cfg, seed)

	hemi := 0.34 + 0.30*normal.Y
	ambient := base.Mul(hemi * 0.46)
	ambient = ambient.Add(Color{0.018, 0.025, 0.04}.Mul(1 - normal.Y*0.5))
	direct := base.Mul(ndotl * visibility * 1.18)
	direct = Color{
		direct.X * 1.00,
		direct.Y * 0.91,
		direct.Z * 0.76,
	}

	halfDir := toLight.Sub(V3{0, 1, 0}).Mul(0.5).Normalize()
	spec := math.Pow(math.Max(0, normal.Dot(halfDir)), 36) * visibility * 0.16
	result := ambient.Add(direct).Add(Color{spec, spec * 0.92, spec * 0.72})
	return result
}

func hitBaseColor(scene Scene, hit Hit) Color {
	if hit.Ground {
		return groundAlbedo(hit.Point)
	}
	return scene.Boxes[hit.Box].Material.Color
}

func groundAlbedo(p V3) Color {
	base := Color{0.58, 0.57, 0.52}
	tile := 3.8
	check := (int(math.Floor(p.X/tile)) + int(math.Floor(p.Z/tile))) & 1
	dist := math.Hypot(p.X, p.Z)
	fade := clamp(1-(dist-7)/30, 0.15, 1)
	if check == 1 {
		base = mix(base, Color{0.54, 0.535, 0.49}, fade)
	}
	return base
}
