package ssr

import "math"

type RenderOptions struct {
	EnableSSR bool
	Frame     int
	Cfg       MarchConfig
}

// Frame bundles every per-pixel view produced for one camera frame.
type Frame struct {
	W, H        int
	GBuffer     *GBuffer
	Results     []MarchResult
	Composite   []Vec3 // final shaded image with SSR enabled
	EnvOnly     []Vec3 // final shaded image with SSR disabled
	Reflection  []Vec3 // resolved screen-space reflection buffer
	Confidence  []float64
	MaskReason  []int
	GuardPixels []bool // thickness-guard rejections
}

func RenderFrame(scene *Scene, cam *Camera, w, h int, opt RenderOptions) *Frame {
	g := BuildGBuffer(scene, cam, w, h)
	f := &Frame{
		W: w, H: h, GBuffer: g,
		Results:     make([]MarchResult, w*h),
		Composite:   make([]Vec3, w*h),
		EnvOnly:     make([]Vec3, w*h),
		Reflection:  make([]Vec3, w*h),
		Confidence:  make([]float64, w*h),
		MaskReason:  make([]int, w*h),
		GuardPixels: make([]bool, w*h),
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if !g.Hit[i] {
				sky := SampleEnvironment(cam.RayDir(x, y, w, h))
				f.Composite[i] = sky
				f.EnvOnly[i] = sky
				f.MaskReason[i] = FallbackNonReflect
				continue
			}

			mat := g.Mat[i]
			n := g.Normal[i]
			worldNormal := cam.ToWorldDir(n)
			worldPoint := cam.ToWorldPoint(viewPoint(g, i))
			viewRay := viewPoint(g, i).Norm()
			refWorld := cam.ToWorldDir(Reflect(viewRay, n))
			envCol := SampleEnvironment(refWorld)
			direct := DirectShade(scene, worldPoint, worldNormal, mat)
			// Env-only path: reflections come purely from the procedural
			// environment, independent of any screen-space information.
			f.EnvOnly[i] = shade(mat, direct, envCol, mat.Reflectivity, n, viewRay)

			if mat.Reflectivity < 0.2 {
				f.MaskReason[i] = FallbackNonReflect
				f.Composite[i] = f.EnvOnly[i]
				f.Reflection[i] = envCol
				continue
			}

			if !opt.EnableSSR {
				f.MaskReason[i] = FallbackNonReflect
				f.Composite[i] = f.EnvOnly[i]
				f.Reflection[i] = envCol
				continue
			}

			res := March(g, cam, x, y, opt.Frame, mat.Roughness, opt.Cfg)
			f.Results[i] = res
			f.Confidence[i] = res.Confidence
			f.GuardPixels[i] = res.GuardReject
			f.MaskReason[i] = res.Reason

			if res.Hit {
				ssrCol := resolveReflection(g, res, envCol)
				f.Reflection[i] = ssrCol
				// Confidence blends SSR content with the environment fallback.
				reflection := envCol.Lerp(ssrCol, res.Confidence)
				f.Composite[i] = shade(mat, direct, reflection, mat.Reflectivity, n, viewRay)
			} else {
				f.Reflection[i] = envCol
				f.Composite[i] = f.EnvOnly[i]
			}
		}
	}
	smoothFrame(f)
	recomposite(f, scene, cam)
	return f
}

// recomposite rebuilds final shading for SSR-hit pixels using the smoothed
// reflection buffer and confidence field.
func recomposite(f *Frame, scene *Scene, cam *Camera) {
	g := f.GBuffer
	for i := range f.Composite {
		if !g.Hit[i] || f.MaskReason[i] != FallbackNone {
			continue
		}
		mat := g.Mat[i]
		n := g.Normal[i]
		worldNormal := cam.ToWorldDir(n)
		worldPoint := cam.ToWorldPoint(viewPoint(g, i))
		viewRay := viewPoint(g, i).Norm()
		refWorld := cam.ToWorldDir(Reflect(viewRay, n))
		envCol := SampleEnvironment(refWorld)
		direct := DirectShade(scene, worldPoint, worldNormal, mat)
		reflection := envCol.Lerp(f.Reflection[i], f.Confidence[i])
		f.Composite[i] = shade(mat, direct, reflection, mat.Reflectivity, n, viewRay)
	}
}

// smoothFrame applies a small 3x3 box filter to hit pixels of the reflection
// buffer and confidence field. Fallback pixels keep their environment color so
// the on-screen fallback boundary stays crisp in the mask and composite.
func smoothFrame(f *Frame) {
	w, h, g := f.W, f.H, f.GBuffer
	ref := append([]Vec3(nil), f.Reflection...)
	conf := append([]float64(nil), f.Confidence...)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if !g.Hit[i] || f.MaskReason[i] != FallbackNone {
				continue
			}
			var col Vec3
			csum, n := 0.0, 0.0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					xx, yy := x+dx, y+dy
					if xx < 0 || yy < 0 || xx >= w || yy >= h {
						continue
					}
					j := yy*w + xx
					if !g.Hit[j] || f.MaskReason[j] != FallbackNone {
						continue
					}
					col = col.Add(f.Reflection[j])
					csum += f.Confidence[j]
					n++
				}
			}
			if n > 0 {
				ref[i] = col.Scale(1 / n)
				conf[i] = csum / n
			}
		}
	}
	f.Reflection, f.Confidence = ref, conf
}

func viewPoint(g *GBuffer, i int) Vec3 {
	return Vec3{g.ViewX[i], g.ViewY[i], g.ViewZ[i]}
}

// resolveReflection gathers a 3x3 neighborhood weighted by confidence so a
// single low-confidence hit cannot inject a hard wrong-foreground speck.
func resolveReflection(g *GBuffer, center MarchResult, fallback Vec3) Vec3 {
	cx, cy := int(math.Round(center.HitU)), int(math.Round(center.HitQ))
	var sum Vec3
	wSum := 0.0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			x, y := cx+dx, cy+dy
			if x < 0 || y < 0 || x >= g.W || y >= g.H {
				continue
			}
			j := y*g.W + x
			if !g.Hit[j] {
				continue
			}
			weight := center.Confidence
			if dx != 0 || dy != 0 {
				weight *= 0.5
			}
			sum = sum.Add(g.Albedo[j].Scale(weight))
			wSum += weight
		}
	}
	if wSum < 1e-6 {
		return fallback
	}
	return sum.Scale(1 / wSum)
}

// shade combines the direct term with a Fresnel-weighted reflection term.
// reflectivity == 0 returns the pure direct/ambient base shading.
func shade(mat *Material, direct, reflection Vec3, reflectivity float64, n, viewRay Vec3) Vec3 {
	if reflectivity <= 0 {
		return direct
	}
	nv := math.Max(0, n.Neg().Dot(viewRay))
	fresnel := 0.04 + (1-0.04)*math.Pow(1-nv, 5)
	weight := Clamp01(reflectivity*(0.35+0.65*fresnel) + mat.Metalness*0.25)
	specTint := mat.Albedo.Lerp(Vec3{1, 1, 1}, 1-mat.Metalness)
	return direct.Lerp(direct.Add(reflection.Mul(specTint)), weight)
}
