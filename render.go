package main

import "math"

// AlphaMode selects how a sampled extinction coefficient sigma and the
// integration step length dt are converted to a per-sample opacity.
type AlphaMode int

const (
	// AlphaCorrected is the probability-based conversion
	// alpha = 1 - exp(-sigma*dt). It makes a uniform field render identically
	// at every step size and matches the analytical transmittance exactly.
	AlphaCorrected AlphaMode = iota
	// AlphaNaive is the common shortcut alpha = Clamp(sigma*dt), which is only
	// a first-order approximation and gets brighter/darker as dt changes.
	AlphaNaive
)

// RenderOptions controls one front-to-back ray-marching pass.
type RenderOptions struct {
	Width, Height int
	Step          float64 // object-space integration step length
	Mode          AlphaMode
	Background    bool
	Jitter        bool // offset the first sample per ray to break ring aliasing
}

// rayPhase returns a deterministic sub-step offset in [0,1) per pixel.
// A hashed phase decorrelates neighboring rays so fixed-step sampling noise
// becomes fine grain instead of concentric ring artifacts.
func rayPhase(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(1<<24)
}

func sampleAlpha(sigma, dt float64, mode AlphaMode) float64 {
	if mode == AlphaNaive {
		return Clamp(sigma*dt, 0, 1)
	}
	return 1 - math.Exp(-sigma*dt)
}

func backgroundAt(u, v float64) Vec3 {
	// Subtle vertical gradient so empty regions are visibly distinct.
	t := (v + 1) * 0.5
	top := Vec3{0.045, 0.055, 0.075}
	bottom := Vec3{0.012, 0.014, 0.02}
	return top.Scale(t).Add(bottom.Scale(1 - t))
}

// Render casts one orthographic ray per pixel and performs front-to-back
// emission-absorption compositing:
//
//	C += T * (1 - exp(-sigma*dt)) * C_emission
//	T *= exp(-sigma*dt)
//
// Early-ray termination stops once the remaining transmittance is negligible.
func Render(vol *Volume, tf TwoLayerTF, opt RenderOptions) *imageRGBA {
	img := newImageRGBA(opt.Width, opt.Height)
	cam := NewCamera()
	scale := cam.ViewWidth / float64(opt.Width)

	for py := 0; py < opt.Height; py++ {
		v := 1 - 2*(float64(py)+0.5)/float64(opt.Height)
		for px := 0; px < opt.Width; px++ {
			u := 2*(float64(px)+0.5)/float64(opt.Width) - 1
			ray := cam.RayAt(u, v)
			offset := 0.0
			if opt.Jitter {
				offset = rayPhase(px, py) * opt.Step
			}
			color := marchFrom(vol, tf, ray, opt.Step, opt.Mode, offset)
			if opt.Background {
				bg := backgroundAt(u, v)
				color = Color{Vec3: color.Vec3.Add(bg.Scale(1 - color.A)), A: color.A}
			}
			img.set(px, py, color)
		}
	}
	_ = scale
	return img
}

// Color holds a premultiplied-ish linear RGBA accumulator; A is opacity in [0,1].
type Color struct {
	Vec3
	A float64
}

func march(vol *Volume, tf TwoLayerTF, ray Ray, dt float64, mode AlphaMode) Color {
	return marchFrom(vol, tf, ray, dt, mode, 0)
}

func marchFrom(vol *Volume, tf TwoLayerTF, ray Ray, dt float64, mode AlphaMode, startOffset float64) Color {
	tNear, tFar, hit := ray.IntersectUnitCube()
	if !hit {
		return Color{}
	}

	acc := Color{}
	transmittance := 1.0
	t := tNear + startOffset
	if t >= tFar {
		return Color{}
	}
	for t < tFar {
		step := dt
		if t+step > tFar {
			step = tFar - t
		}
		p := ray.Orig.Add(ray.Dir.Scale(t + step/2))
		density := vol.Sample(p)
		tfSample := tf.Eval(density)
		if tfSample.Sigma > 0 {
			alpha := sampleAlpha(tfSample.Sigma, step, mode)
			weight := transmittance * alpha
			acc.Vec3 = acc.Vec3.Add(tfSample.Color.Scale(weight))
			acc.A += weight
			transmittance *= 1 - alpha
			if transmittance < 1e-4 {
				transmittance = 0
				break
			}
		}
		t += step
	}
	return acc
}

// RenderMIP renders raw scalar density via maximum-intensity projection with
// mild depth darkening. No transfer function is applied, so this is the
// "original density" reference image.
func RenderMIP(vol *Volume, width, height int, step float64) *imageRGBA {
	img := newImageRGBA(width, height)
	cam := NewCamera()
	for py := 0; py < height; py++ {
		v := 1 - 2*(float64(py)+0.5)/float64(height)
		for px := 0; px < width; px++ {
			u := 2*(float64(px)+0.5)/float64(width) - 1
			ray := cam.RayAt(u, v)
			tNear, tFar, hit := ray.IntersectUnitCube()
			maxD, depth, span := 0.0, 0.0, tFar-tNear
			if hit {
				for t := tNear + rayPhase(px, py)*step; t < tFar; t += step {
					p := ray.Orig.Add(ray.Dir.Scale(t))
					if d := vol.Sample(p); d > maxD {
						maxD, depth = d, (t-tNear)/span
					}
				}
			}
			shade := 1 - 0.35*depth
			g := Clamp(maxD*shade, 0, 1)
			img.set(px, py, Color{Vec3: Vec3{g, g, g}, A: maxD})
		}
	}
	return img
}
