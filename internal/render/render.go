package render

import (
	"image"
	"image/color"
	"math"

	"shadowbias/internal/m3"
	"shadowbias/internal/scene"
	"shadowbias/internal/shadow"
)

type PixelInfo struct {
	Hit            bool
	Object         int
	P              m3.Vec
	Shadowed       bool
	CastShadow     bool
	SelfShadow     bool
	NDotL          float64
	BlockerObject  int
	DepthBias      float64
	ReceiverNormal m3.Vec
}

type Stats struct {
	Visible         int
	Shadowed        int
	SelfShadow      int
	TargetVisible   int
	TargetShadowed  int
	TargetSelfShade int
}

type Options struct {
	Bias         shadow.BiasConfig
	ShadowSize   int
	StripeTarget int
	StripeView   bool
}

type Frame struct {
	Image  *image.RGBA
	Pixels []PixelInfo
	Stats  Stats
	Width  int
	Height int
}

type Renderer struct {
	Scene  *scene.Mesh
	Camera Camera
	Light  shadow.Light
	Map    *shadow.DepthMap
}

func New(mesh *scene.Mesh, cam Camera, light shadow.Light, opts Options) *Renderer {
	size := opts.ShadowSize
	if size <= 0 {
		size = 640
	}
	return &Renderer{
		Scene: mesh, Camera: cam, Light: light,
		Map: shadow.BuildDepthMap(mesh, light, size),
	}
}

func (r *Renderer) Render(opts Options) Frame {
	w, h := r.Camera.Width, r.Camera.Height
	frame := Frame{
		Image:  image.NewRGBA(image.Rect(0, 0, w, h)),
		Pixels: make([]PixelInfo, w*h),
		Width:  w, Height: h,
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ray := r.Camera.Ray(x, y)
			hit, ok := r.Scene.Intersect(ray)
			if !ok {
				c := skyColor(x, y, w, h, opts.StripeView)
				frame.Image.SetRGBA(x, y, c)
				continue
			}
			idx := y*w + x
			tri := &r.Scene.Triangles[hit.Index]
			sample := r.Map.Query(r.Light, hit.P, hit.N, tri.Object, opts.Bias)
			ndotl := math.Max(0, hit.N.Dot(r.Light.TowardLight))
			castShadow := sample.Shadowed && ndotl > 0
			info := PixelInfo{
				Hit: true, Object: tri.Object, P: hit.P, Shadowed: sample.Shadowed,
				CastShadow: castShadow,
				SelfShadow: castShadow && sample.BlockerObject == tri.Object,
				NDotL:      ndotl, BlockerObject: sample.BlockerObject,
				DepthBias: sample.DepthBias, ReceiverNormal: hit.N,
			}
			frame.Pixels[idx] = info
			frame.Stats.Visible++
			if castShadow {
				frame.Stats.Shadowed++
			}
			if info.SelfShadow {
				frame.Stats.SelfShadow++
			}
			if tri.Object == opts.StripeTarget {
				frame.Stats.TargetVisible++
				if castShadow {
					frame.Stats.TargetShadowed++
				}
				if info.SelfShadow {
					frame.Stats.TargetSelfShade++
				}
			}
			var c color.RGBA
			if opts.StripeView {
				c = stripeColor(info, tri.Object, opts.StripeTarget)
			} else {
				c = shade(hit.P, hit.N, tri.Material, info)
			}
			frame.Image.SetRGBA(x, y, c)
		}
	}
	return frame
}

func shade(p, n m3.Vec, mat scene.Material, info PixelInfo) color.RGBA {
	albedo := mat.Albedo
	if mat.Checker && mat.CheckerScale > 0 {
		ix := int(math.Floor(p.X / mat.CheckerScale))
		iz := int(math.Floor(p.Z / mat.CheckerScale))
		if (ix+iz)&1 == 0 {
			albedo = mat.CheckerAlbedo
		}
	}
	ambient := 0.19 + 0.08*math.Max(0, n.Y)
	r := albedo.X * ambient
	g := albedo.Y * ambient
	b := albedo.Z * ambient * 1.08
	if !info.Shadowed {
		lambert := info.NDotL * 1.12
		r += albedo.X * lambert
		g += albedo.Y * lambert
		b += albedo.Z * lambert * 1.03
	}
	r += 0.012
	g += 0.014
	b += 0.022
	return color.RGBA{toByte(r), toByte(g), toByte(b), 255}
}

func stripeColor(info PixelInfo, object, target int) color.RGBA {
	if object != target {
		v := uint8(52)
		if info.Object == -7 {
			v = 32
		}
		return color.RGBA{v, v, uint8(min(255, int(v)+8)), 255}
	}
	if info.SelfShadow {
		return color.RGBA{255, 46, 92, 255}
	}
	if info.CastShadow {
		return color.RGBA{54, 150, 255, 255}
	}
	if info.NDotL <= 0 {
		return color.RGBA{27, 31, 39, 255}
	}
	return color.RGBA{13, 18, 26, 255}
}

func skyColor(x, y, w, h int, stripe bool) color.RGBA {
	t := float64(y) / float64(max(1, h-1))
	if stripe {
		return color.RGBA{5, 7, 11, 255}
	}
	r := 0.075 + 0.10*(1-t)
	g := 0.090 + 0.13*(1-t)
	b := 0.135 + 0.18*(1-t)
	glowX := (float64(x)/float64(max(1, w-1)) - 0.82) * 1.7
	glowY := t - 0.08
	glow := math.Exp(-(glowX*glowX + glowY*glowY) * 9)
	r += glow * 0.15
	g += glow * 0.11
	b += glow * 0.05
	return color.RGBA{toByte(r), toByte(g), toByte(b), 255}
}

func toByte(v float64) uint8 {
	v = math.Max(0, math.Min(1, v))
	return uint8(math.Round(math.Pow(v, 1/2.2) * 255))
}
