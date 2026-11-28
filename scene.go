package main

import (
	"image"
	"math"
)

type Scene struct {
	Medium          *GridMedium
	ShadowGrid      *ShadowGrid
	Bounds          Bounds
	LightDirection  Vec3
	SunRadiance     Vec3
	ScatterAlbedo   Vec3
	PhaseAnisotropy float64
	Camera          Camera
	CameraSteps     int
	Exposure        float64
	SamplesPerAxis  int
}

type SceneStats struct {
	ShadowBudgetSamples int
}

func (scene *Scene) Render(width, height int) (*image.RGBA, SceneStats) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	camera := scene.Camera
	camera.Aspect = float64(width) / float64(height)
	target := image.NewRGBA(image.Rect(0, 0, width, height))
	stats := SceneStats{}
	samples := scene.SamplesPerAxis
	if samples < 1 {
		samples = 1
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			color := Vec3{}
			limitedPixel := false
			for sampleY := 0; sampleY < samples; sampleY++ {
				screenY := 1 - 2*(float64(y)+(float64(sampleY)+0.5)/float64(samples))/float64(height)
				for sampleX := 0; sampleX < samples; sampleX++ {
					screenX := 2*(float64(x)+(float64(sampleX)+0.5)/float64(samples))/float64(width) - 1
					ray := camera.Ray(screenX, screenY)
					sampledColor, limited := scene.renderRay(ray)
					color = color.Add(sampledColor)
					limitedPixel = limitedPixel || limited
				}
			}
			if limitedPixel {
				stats.ShadowBudgetSamples++
			}
			putColor(target, x, y, color.Scale(1/float64(samples*samples)), scene.Exposure)
		}
	}
	return target, stats
}

func (scene *Scene) renderRay(ray Ray) (Vec3, bool) {
	groundDistance := math.Inf(1)
	if ray.Direction.Y < -1e-7 {
		distance := -ray.Origin.Y / ray.Direction.Y
		if distance > 0 {
			groundDistance = distance
		}
	}

	surfaceColor := scene.skyColor(ray)
	surfaceLimited := false
	if !math.IsInf(groundDistance, 1) {
		hitPoint := ray.At(groundDistance)
		surfaceColor, surfaceLimited = scene.shadeGround(hitPoint, groundDistance)
	}

	near, far, hitVolume := scene.Bounds.Intersect(ray)
	if !hitVolume || far <= 0 {
		return surfaceColor, surfaceLimited
	}
	near = math.Max(near, 0.01)
	far = math.Min(far, groundDistance)
	if far <= near {
		return surfaceColor, surfaceLimited
	}

	steps := scene.CameraSteps
	if steps < 1 {
		steps = 64
	}
	stepSize := (far - near) / float64(steps)
	cameraTransmittance := Vec3{1, 1, 1}
	radiance := Vec3{}
	limited := surfaceLimited

	for step := 0; step < steps; step++ {
		distance := near + (float64(step)+0.5)*stepSize
		point := ray.At(distance)
		sample := scene.Medium.Sample(point)
		density := math.Max(sample.Density, 0)

		if density > 1e-5 {
			shadowPoint := point.Add(scene.LightDirection.Scale(0.045))
			shadow, shadowLimited := scene.ShadowGrid.SampleWithStatus(shadowPoint)
			limited = limited || shadowLimited
			phase := PhaseFor(scene.LightDirection, ray.Direction.Scale(-1), scene.PhaseAnisotropy)
			direct := scene.SunRadiance.
				Mul(shadow).
				Scale(phase * density).
				Mul(scene.ScatterAlbedo)
			ambient := scene.ScatterAlbedo.
				Scale(density * 0.075).
				Mul(Vec3{0.31, 0.45, 0.66})
			emitted := sample.Emission.Add(direct).Add(ambient)
			radiance = radiance.Add(cameraTransmittance.Mul(emitted).Scale(stepSize))
		}

		opticalStep := scene.Medium.Extinction().Scale(density * stepSize)
		cameraTransmittance = cameraTransmittance.Mul(opticalStep.Scale(-1).Exp())
		if cameraTransmittance.MaxComponent() < 1e-4 {
			break
		}
	}

	return radiance.Add(surfaceColor.Mul(cameraTransmittance)), limited
}

func (scene *Scene) shadeGround(point Vec3, distance float64) (Vec3, bool) {
	base := groundAlbedo(point, distance)
	shadow, limited := scene.ShadowGrid.SampleWithStatus(point.Add(Vec3{Y: 0.045}))
	sunFacing := math.Max(scene.LightDirection.Y, 0)
	direct := scene.SunRadiance.Mul(shadow).Scale(sunFacing * 0.66)
	ambient := Vec3{0.085, 0.115, 0.165}
	skyBounce := Vec3{0.040, 0.032, 0.024}
	color := base.Mul(direct.Add(ambient).Add(skyBounce))

	fog := 1 - math.Exp(-distance*0.010)
	horizon := Vec3{0.082, 0.052, 0.041}
	color = LerpVec3(color, horizon, clamp(fog*0.68, 0, 0.72))
	return color, limited
}

func groundAlbedo(point Vec3, distance float64) Vec3 {
	radius := math.Sqrt(point.X*point.X + point.Z*point.Z)
	tile := 0.86
	if (int(math.Floor(point.X/0.82))+int(math.Floor(point.Z/0.82)))&1 == 0 {
		tile = 1.0
	}
	tile = mix(tile, 0.93, smoothstep(7, 24, distance))

	base := Vec3{0.105, 0.102, 0.094}.Scale(tile)
	if radius < 2.65 {
		base = Vec3{0.105, 0.098, 0.086}.Scale(0.92 + 0.08*tile)
		ring := math.Abs(math.Sin(radius * 8.2))
		base = base.Add(Vec3{0.030, 0.023, 0.014}.Scale(smoothstep(0.88, 1.0, ring)))
	}
	if radius > 2.55 && radius < 2.72 {
		base = Vec3{0.055, 0.058, 0.060}
	}
	return base
}

func (scene *Scene) skyColor(ray Ray) Vec3 {
	up := clamp(ray.Direction.Y, 0, 1)
	horizon := Vec3{0.062, 0.043, 0.042}
	zenith := Vec3{0.006, 0.016, 0.040}
	color := LerpVec3(horizon, zenith, math.Pow(up, 0.55))

	sunCosine := math.Max(ray.Direction.Dot(scene.LightDirection), 0)
	glow := math.Pow(sunCosine, 18) * 0.18
	glow += math.Pow(sunCosine, 180) * 0.85
	glow += math.Pow(sunCosine, 1800) * 4.5
	color = color.Add(Vec3{1.0, 0.47, 0.18}.Scale(glow))

	if ray.Direction.Y < 0 {
		color = LerpVec3(color, Vec3{0.039, 0.030, 0.025}, clamp(-ray.Direction.Y*4, 0, 0.75))
	}
	return color
}
