package taa

import (
	"math"
	"testing"

	"taa/internal/mathutil"
	"taa/internal/renderer"
	"taa/internal/scene"
)

func TestDemoRejectsFastMotionBoundaries(t *testing.T) {
	const width, height = 320, 180
	resolver := NewResolver(width, height, DefaultParams())
	previous := scene.DemoTimeline(0)
	var depthRejects, normalRejects, velocityRejects, accepted int

	for frame := 0; frame <= 22; frame++ {
		current := scene.DemoTimeline(frame)
		jitterX, jitterY := mathutil.Jitter(frame)
		buffer := renderer.Render(current, previous, width, height, jitterX, jitterY)
		result := resolver.Resolve(buffer)
		if frame > 0 {
			for _, reason := range result.Rejection {
				if reason&RejectDepth != 0 {
					depthRejects++
				}
				if reason&RejectNormal != 0 {
					normalRejects++
				}
				if reason&RejectVelocity != 0 {
					velocityRejects++
				}
				if reason == RejectNone {
					accepted++
				}
			}
		}
		previous = current
	}

	t.Logf("depth=%d normal=%d velocity=%d accepted=%d", depthRejects, normalRejects, velocityRejects, accepted)
	if depthRejects == 0 || normalRejects == 0 || velocityRejects == 0 {
		t.Fatal("fast pan/dynamic scene did not exercise all three rejection paths")
	}
	total := 22 * width * height
	if accepted < total*8/10 {
		t.Fatalf("too many history samples rejected: %d/%d", total-accepted, total)
	}
}

func TestDemoSettlesAfterMotion(t *testing.T) {
	const width, height = 160, 90
	resolver := NewResolver(width, height, DefaultParams())
	previous := scene.DemoTimeline(0)
	var finalColors, currentColors []mathutil.Vec3

	for frame := 0; frame < 84; frame++ {
		current := scene.DemoTimeline(frame)
		jitterX, jitterY := mathutil.Jitter(frame)
		if frame >= scene.MovingFrames {
			jitterX, jitterY = 0.17, -0.23
		}
		buffer := renderer.Render(current, previous, width, height, jitterX, jitterY)
		result := resolver.Resolve(buffer)
		if frame == 83 {
			finalColors = result.Final
			currentColors = buffer.Color
		}
		previous = current
	}

	var sum, maxError float64
	for i := range finalColors {
		diff := finalColors[i].Sub(currentColors[i])
		error := math.Max(math.Abs(diff.X), math.Max(math.Abs(diff.Y), math.Abs(diff.Z)))
		sum += error
		maxError = math.Max(maxError, error)
	}
	meanError := sum / float64(len(finalColors))
	t.Logf("settled error: mean=%g max=%g", meanError, maxError)
	if meanError >= 0.002 || maxError >= 0.03 {
		t.Fatalf("static frame did not converge: mean=%g max=%g", meanError, maxError)
	}
}
