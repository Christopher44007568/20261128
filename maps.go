package main

import (
	"image"
	"math"
)

type ShadowMapStats struct {
	Pixels      int
	Unsampled   int
	Average     float64
	Min         float64
	BudgetLimit int
}

type ShadowMapSet struct {
	Transmittance *image.RGBA
	Colorized     *image.RGBA
	UnsampledMask *image.RGBA
	Stats         ShadowMapStats
}

// RenderShadowMaps projects the volume onto the ground along the light
// direction. All three images are generated from the same transmittance query.
func RenderShadowMaps(
	medium Medium,
	bounds Bounds,
	lightDirection Vec3,
	config MarchConfig,
	width, height int,
	extent float64,
) ShadowMapSet {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	if extent <= 0 {
		extent = 6
	}

	output := ShadowMapSet{
		Transmittance: image.NewRGBA(image.Rect(0, 0, width, height)),
		Colorized:     image.NewRGBA(image.Rect(0, 0, width, height)),
		UnsampledMask: image.NewRGBA(image.Rect(0, 0, width, height)),
		Stats: ShadowMapStats{
			Pixels:      width * height,
			Min:         1,
			BudgetLimit: config.StepBudget,
		},
	}
	marcher := RayMarcher{Medium: medium, Config: config}
	direction := lightDirection.Normalize()
	depthScale := extent * float64(height) / float64(width)
	totalTransmittance := 0.0

	for y := 0; y < height; y++ {
		worldZ := (float64(y)+0.5)/float64(height)*depthScale - depthScale*0.5
		for x := 0; x < width; x++ {
			worldX := (float64(x)+0.5)/float64(width)*extent - extent*0.5
			groundPoint := Vec3{X: worldX, Y: 0.035, Z: worldZ}
			ray := NewRay(groundPoint, direction)
			transmittance := Vec3{1, 1, 1}
			limited := false

			near, far, hit := bounds.Intersect(ray)
			if hit && far > 0 {
				start := math.Max(near, 0)
				distance := far - start
				if distance > 0 {
					result := marcher.Transmittance(NewRay(ray.At(start), direction), distance)
					transmittance = result.Transmittance
					limited = result.BudgetExceeded
				}
			}

			luminance := clamp(transmittance.Luminance(), 0, 1)
			totalTransmittance += luminance
			output.Stats.Min = math.Min(output.Stats.Min, luminance)
			if limited {
				output.Stats.Unsampled++
			}

			drawTransmittancePixel(output.Transmittance, x, y, luminance)
			drawColorizedShadowPixel(output.Colorized, x, y, worldX, worldZ, transmittance, limited)
			drawUnsampledPixel(output.UnsampledMask, x, y, limited)
			if limited {
				drawMaskOverlay(output.Transmittance, x, y)
				drawMaskOverlay(output.Colorized, x, y)
			}
		}
	}

	output.Stats.Average = totalTransmittance / float64(output.Stats.Pixels)
	return output
}

func drawTransmittancePixel(target *image.RGBA, x, y int, luminance float64) {
	display := math.Pow(clamp(luminance, 0, 1), 0.58)
	value := uint8(clamp(0.055+0.945*display, 0, 1)*255 + 0.5)
	putRGBA(target, x, y, value, value, value)
}

func drawColorizedShadowPixel(
	target *image.RGBA,
	x, y int,
	worldX, worldZ float64,
	transmittance Vec3,
	limited bool,
) {
	base := mapGroundAlbedo(worldX, worldZ)
	sun := Vec3{1.0, 0.72, 0.42}
	direct := sun.Mul(transmittance).Scale(2.0)
	ambient := Vec3{0.12, 0.18, 0.28}
	color := base.Mul(direct.Add(ambient))

	vignette := 1 - 0.18*math.Pow(math.Hypot(worldX, worldZ)/3.9, 2)
	color = color.Scale(clamp(vignette, 0.55, 1))
	if limited {
		color = color.Scale(0.72)
	}
	putColor(target, x, y, color, 1.12)
}

func mapGroundAlbedo(worldX, worldZ float64) Vec3 {
	tile := 0.84
	if (int(math.Floor(worldX/0.82))+int(math.Floor(worldZ/0.82)))&1 == 0 {
		tile = 1.0
	}
	radius := math.Hypot(worldX, worldZ)
	base := Vec3{0.118, 0.112, 0.098}.Scale(tile)
	if radius < 2.65 {
		base = Vec3{0.115, 0.105, 0.090}.Scale(0.92 + 0.08*tile)
	}
	return base
}

func drawUnsampledPixel(target *image.RGBA, x, y int, limited bool) {
	if limited {
		putRGBA(target, x, y, 255, 30, 172)
		return
	}
	putRGBA(target, x, y, 13, 16, 23)
}

func drawMaskOverlay(target *image.RGBA, x, y int) {
	putRGBA(target, x, y, 255, 24, 162)
}
