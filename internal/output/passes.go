package output

import (
	"math"

	"motionblur/internal/mathx"
	"motionblur/internal/render"
	"motionblur/internal/scene"
	"motionblur/internal/temporal"
)

func SubframeColor(frame render.Frame, index int) []mathx.Vec3 {
	subframe := frame.Samples[index]
	colors := make([]mathx.Vec3, len(subframe.Pixels))
	for i := range colors {
		colors[i] = subframe.Pixels[i].Color
	}
	return colors
}

func BackgroundPass(frame render.Frame, resolved temporal.Result) []mathx.Vec3 {
	colors := make([]mathx.Vec3, frame.PixelCount())
	for i := range colors {
		if allSamplesSource(frame, i, scene.SourceBackground) {
			colors[i] = resolved.Color[i]
		}
	}
	return colors
}

func BladePass(frame render.Frame, resolved temporal.Result) []mathx.Vec3 {
	colors := make([]mathx.Vec3, frame.PixelCount())
	for i := range colors {
		if !allSamplesSource(frame, i, scene.SourceBackground) {
			colors[i] = resolved.Color[i]
		}
	}
	return colors
}

func DisocclusionPass(frame render.Frame, resolved temporal.Result) []mathx.Vec3 {
	colors := make([]mathx.Vec3, frame.PixelCount())
	for i := range colors {
		base := resolved.Color[i].Mul(0.24)
		switch {
		case resolved.Disocclusion[i]:
			base = mathx.V3(1.0, 0.12, 0.72)
		case resolved.TemporalEdge[i]:
			base = base.Add(mathx.V3(0.08, 0.38, 0.56))
		}
		colors[i] = base
	}
	return colors
}

func RejectionPass(resolved temporal.Result) []mathx.Vec3 {
	colors := make([]mathx.Vec3, len(resolved.Rejection))
	for i, reason := range resolved.Rejection {
		switch {
		case reason&temporal.RejectSourceMismatch != 0:
			colors[i] = mathx.V3(0.95, 0.12, 0.12)
		case reason&temporal.RejectTemporalEdge != 0:
			colors[i] = mathx.V3(0.95, 0.68, 0.08)
		case reason&temporal.RejectDepth != 0:
			colors[i] = mathx.V3(0.18, 0.86, 0.92)
		case reason&temporal.RejectVelocity != 0:
			colors[i] = mathx.V3(0.36, 0.90, 0.26)
		case reason&temporal.RejectHighMotion != 0:
			colors[i] = mathx.V3(0.52, 0.28, 0.92)
		case reason&temporal.RejectOutOfBounds != 0:
			colors[i] = mathx.V3(0.92, 0.92, 0.92)
		default:
			colors[i] = resolved.Color[i].Mul(0.24)
		}
	}
	return colors
}

func VelocityPass(frame render.Frame) []mathx.Vec3 {
	center := frame.Center()
	colors := make([]mathx.Vec3, len(center.Pixels))
	const maxPixels = 28.0
	for i, sample := range center.Pixels {
		cameraSpeed := math.Min(sample.Velocity.Camera.Length()/maxPixels, 1)
		objectSpeed := math.Min(sample.Velocity.Object.Length()/maxPixels, 1)
		combinedSpeed := math.Min(sample.Velocity.Combined.Length()/maxPixels, 1)
		base := 0.025
		if sample.Source == scene.SourceFan {
			base = 0.055
		}
		colors[i] = mathx.V3(
			base+0.95*cameraSpeed,
			base+0.95*objectSpeed,
			base+0.95*combinedSpeed,
		)
	}
	return colors
}

func SourcePass(frame render.Frame) []mathx.Vec3 {
	center := frame.Center()
	colors := make([]mathx.Vec3, len(center.Pixels))
	for i, sample := range center.Pixels {
		if sample.Source == scene.SourceFan {
			colors[i] = mathx.V3(1.0, 0.44, 0.10)
		} else {
			colors[i] = mathx.V3(0.08, 0.42, 0.48)
		}
	}
	return colors
}

func allSamplesSource(frame render.Frame, pixel int, source scene.Source) bool {
	for i := range frame.Samples {
		if frame.Samples[i].Pixels[pixel].Source != source {
			return false
		}
	}
	return true
}

func CountAllSamplesSource(frame render.Frame, source scene.Source) int {
	count := 0
	for i := 0; i < frame.PixelCount(); i++ {
		if allSamplesSource(frame, i, source) {
			count++
		}
	}
	return count
}
