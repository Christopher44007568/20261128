package ssr

import "math"

// KeyLightDir is the shared primary light direction (normalized).
var KeyLightDir = Vec3{-0.45, 0.82, 0.35}.Norm()

// SampleEnvironment is a fully procedural, deterministic environment map.
// There is no image input: reflections that leave the screen fall back here,
// and when SSR is disabled the whole reflection term uses this function.
func SampleEnvironment(dir Vec3) Vec3 {
	d := dir.Norm()
	t := Clamp01(d.Y*0.5 + 0.5)

	// Vertical horizon -> zenith gradient.
	horizon := Vec3{0.55, 0.42, 0.45}
	zenith := Vec3{0.16, 0.19, 0.30}
	col := horizon.Lerp(zenith, Smoothstep(0.05, 0.95, t))

	// Warm key-light lobe.
	warm := math.Pow(math.Max(0, d.Dot(KeyLightDir)), 48)
	col = col.Add(Vec3{1.0, 0.78, 0.52}.Scale(warm * 2.4))
	warmWide := math.Pow(math.Max(0, d.Dot(KeyLightDir)), 5)
	col = col.Add(Vec3{0.55, 0.36, 0.28}.Scale(warmWide * 0.35))

	// Cool fill lobe from the opposite side.
	coolDir := Vec3{0.6, 0.35, -0.7}.Norm()
	cool := math.Pow(math.Max(0, d.Dot(coolDir)), 6)
	col = col.Add(Vec3{0.25, 0.35, 0.55}.Scale(cool * 0.5))

	// Lower hemisphere: dim warm bounce so floor-facing rays are not black.
	if d.Y < 0 {
		ground := Vec3{0.18, 0.12, 0.14}.Scale(1 - Clamp01(-d.Y))
		col = col.Lerp(ground.Add(Vec3{0.05, 0.04, 0.05}), 0.6)
	}
	return col
}

// DirectShade evaluates a simple analytic direct-lighting term for one hit.
func DirectShade(scene *Scene, point, normal Vec3, mat *Material) Vec3 {
	shadowOrigin := point.Add(normal.Scale(1e-3))
	shadowRay := KeyLightDir
	_, blocked := scene.Trace(shadowOrigin, shadowRay)
	ndl := math.Max(0, normal.Dot(shadowRay))
	light := Vec3{1.0, 0.92, 0.80}.Scale(0.85)
	ambient := Vec3{0.10, 0.11, 0.14}
	diffuse := mat.Albedo.Scale(0.35)
	if !blocked {
		diffuse = diffuse.Add(mat.Albedo.Mul(light.Scale(ndl)))
	}
	return diffuse.Add(ambient.Mul(mat.Albedo))
}

func (a Vec3) Mul(b Vec3) Vec3 { return Vec3{a.X * b.X, a.Y * b.Y, a.Z * b.Z} }
