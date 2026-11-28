package main

import (
	"math"
	"runtime"
	"sync"
)

type RenderMode int

const (
	ModeNoFog RenderMode = iota
	ModeLayeredFog
	ModeLightPillars
)

type RenderOptions struct {
	Width      int
	Height     int
	Samples    int
	Mode       RenderMode
	Atmosphere Atmosphere
}

type Image struct {
	Width  int
	Height int
	Pixels []Color
}

func (im *Image) At(x, y int) Color {
	return im.Pixels[y*im.Width+x]
}

func shadeSurface(scene *Scene, hit Hit, ray Ray) Color {
	base := hit.Mat.SurfaceColor(hit.Point)
	n := hit.Normal
	if n.Dot(ray.Dir) > 0 {
		n = n.Scale(-1)
	}

	up := 0.5 + 0.5*n.Y
	ambient := Color{0.052, 0.062, 0.078}.
		Scale(0.55 + 0.45*up).
		Add(Color{0.040, 0.030, 0.020}.Scale(1 - up))
	lightSum := ambient

	offsetOrigin := hit.Point.Add(n.Scale(0.002))
	for _, light := range scene.Lights {
		delta := light.Position.Sub(offsetOrigin)
		distSquared := delta.LengthSquared()
		dist := math.Sqrt(distSquared)
		if dist < eps {
			continue
		}
		dir := delta.Scale(1 / dist)
		nDotL := math.Max(0, n.Dot(dir))
		if nDotL <= 0 || scene.Blocked(offsetOrigin, light.Position) {
			continue
		}
		falloff := pointLightFalloff(light, distSquared)
		lightSum = lightSum.Add(light.Color.Scale(falloff * nDotL))
		if hit.Mat.Specular > 0 {
			halfVector := dir.Sub(ray.Dir).Normalized()
			spec := math.Pow(math.Max(0, n.Dot(halfVector)), hit.Mat.Shininess)
			lightSum = lightSum.Add(light.Color.Scale(falloff * spec * hit.Mat.Specular))
		}
	}

	color := base.Mul(lightSum)
	if hit.Mat.Emissive.R > 0 || hit.Mat.Emissive.G > 0 || hit.Mat.Emissive.B > 0 {
		facing := 0.84 + 0.16*math.Abs(n.Dot(ray.Dir))
		color = color.Add(hit.Mat.Emissive.Scale(facing))
	}
	return color
}

func renderPixel(scene *Scene, options RenderOptions, x, y int) Color {
	accum := Color{}
	sampleCount := options.Samples
	if sampleCount < 1 {
		sampleCount = 1
	}
	width := float64(options.Width)
	height := float64(options.Height)
	aspect := width / height

	for s := 1; s <= sampleCount; s++ {
		u := (float64(x) + radicalInverse(s, 2)) / width
		v := (float64(y) + radicalInverse(s, 3)) / height
		ray := scene.Camera.Ray(u, v, aspect)
		hit, hitSurface := scene.Trace(ray, math.Inf(1))
		tMax := options.Atmosphere.MaxDistance
		surface := Color{}
		if hitSurface {
			tMax = hit.T
			surface = shadeSurface(scene, hit, ray)
		}

		switch options.Mode {
		case ModeNoFog:
			accum = accum.Add(surface)
		case ModeLayeredFog:
			fog, trans := options.Atmosphere.AmbientFog(ray, tMax)
			accum = accum.Add(surface.Scale(trans).Add(fog))
		case ModeLightPillars:
			fog, trans := options.Atmosphere.AmbientFog(ray, tMax)
			scatter := options.Atmosphere.PointLightScatter(scene, ray, tMax)
			accum = accum.Add(surface.Scale(trans).Add(fog).Add(scatter))
		}
	}
	return accum.Scale(1 / float64(sampleCount))
}

func radicalInverse(index, base int) float64 {
	result := 0.0
	factor := 1.0 / float64(base)
	fraction := 1.0
	for index > 0 {
		fraction *= factor
		result += float64(index%base) * fraction
		index /= base
	}
	return result
}

func Render(scene *Scene, options RenderOptions) *Image {
	if options.Width < 1 {
		options.Width = 1
	}
	if options.Height < 1 {
		options.Height = 1
	}
	image := &Image{
		Width:  options.Width,
		Height: options.Height,
		Pixels: make([]Color, options.Width*options.Height),
	}

	workers := runtime.GOMAXPROCS(0)
	if workers > options.Height {
		workers = options.Height
	}
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for y := range jobs {
				for x := 0; x < options.Width; x++ {
					image.Pixels[y*options.Width+x] = renderPixel(scene, options, x, y)
				}
			}
		}()
	}
	for y := 0; y < options.Height; y++ {
		jobs <- y
	}
	close(jobs)
	wg.Wait()
	return image
}

func acesTone(x float64) float64 {
	if x <= 0 {
		return 0
	}
	return clamp((x*(2.51*x+0.03))/(x*(2.43*x+0.59)+0.14), 0, 1)
}

func srgbEncode(x float64) float64 {
	if x <= 0.0031308 {
		return 12.92 * x
	}
	return 1.055*math.Pow(x, 1/2.4) - 0.055
}

func (im *Image) Encoded(x, y int, exposure float64) Color {
	c := im.Pixels[y*im.Width+x]
	nx := (float64(x)+0.5)/float64(im.Width)*2 - 1
	ny := (float64(y)+0.5)/float64(im.Height)*2 - 1
	vignette := 1 - 0.19*(nx*nx+ny*ny)*0.62
	return Color{
		R: srgbEncode(acesTone(c.R * exposure * vignette)),
		G: srgbEncode(acesTone(c.G * exposure * vignette)),
		B: srgbEncode(acesTone(c.B * exposure * vignette)),
	}
}
