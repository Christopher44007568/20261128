package taa

import (
	"math"
	"testing"

	"taa/internal/mathutil"
	"taa/internal/renderer"
)

func TestStaticSceneConverges(t *testing.T) {
	const width, height = 8, 8
	initial := uniformBuffer(width, height, mathutil.V3(0.10, 0.08, 0.06))
	target := checkerNoiseBuffer(width, height, mathutil.V3(0.82, 0.31, 0.14), 0.012)
	resolver := NewResolver(width, height, DefaultParams())
	resolver.Resolve(initial)

	var firstError, lastError float64
	for frame := 0; frame < 100; frame++ {
		result := resolver.Resolve(target)
		err := maxColorError(result.Final, target.Color)
		if frame == 0 {
			firstError = err
		}
		lastError = err
		for _, reason := range result.Rejection {
			if reason != RejectNone {
				t.Fatalf("static frame %d rejected: %v", frame, reason)
			}
		}
	}
	if lastError >= 0.002 {
		t.Fatalf("static history did not converge: max error %g", lastError)
	}
	if lastError >= firstError*0.01 {
		t.Fatalf("convergence stalled: first=%g last=%g", firstError, lastError)
	}
}

func TestMotionReprojectionKeepsEdgeSharp(t *testing.T) {
	const width, height = 64, 32
	history := stepBuffer(width, height, 8, -20)
	current := stepBuffer(width, height, 28, -20)
	resolver := NewResolver(width, height, DefaultParams())
	resolver.Resolve(history)
	result := resolver.Resolve(current)

	y := height / 2
	left := result.Final[y*width+27]
	right := result.Final[y*width+28]
	if left.MaxComponent() > 0.11 {
		t.Fatalf("left side of moving edge was blurred: %+v", left)
	}
	if right.MaxComponent() < 0.70 {
		t.Fatalf("right side of moving edge was blurred: %+v", right)
	}
	if result.Rejection[y*width+28] != RejectNone {
		t.Fatalf("valid reprojection was rejected: %v", result.Rejection[y*width+28])
	}
	if result.CurrentWeight[y*width+28] < 0.25 {
		t.Fatalf("fast motion accumulated too much history: weight=%g", result.CurrentWeight[y*width+28])
	}
}

func TestDepthNormalAndVelocityRejection(t *testing.T) {
	const width, height = 32, 32
	tests := []struct {
		name   string
		mutate func(*renderer.Buffer, *renderer.Buffer)
		want   RejectReason
	}{
		{
			name: "depth",
			mutate: func(history, current *renderer.Buffer) {
				for i := range history.Depth {
					history.Depth[i] = 2
					current.PrevDepth[i] = 9
				}
			},
			want: RejectDepth,
		},
		{
			name: "normal",
			mutate: func(history, current *renderer.Buffer) {
				for i := range history.Normal {
					history.Normal[i] = mathutil.V3(0, 0, 1)
					current.Normal[i] = mathutil.V3(1, 0, 0)
				}
			},
			want: RejectNormal,
		},
		{
			name: "velocity",
			mutate: func(history, current *renderer.Buffer) {
				for i := range history.Motion {
					history.Motion[i] = mathutil.Vec2{}
					current.Motion[i] = mathutil.Vec2{X: 12, Y: 0}
				}
			},
			want: RejectVelocity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := uniformBuffer(width, height, mathutil.V3(0.3, 0.3, 0.3))
			current := uniformBuffer(width, height, mathutil.V3(0.3, 0.3, 0.3))
			tt.mutate(&history, &current)
			resolver := NewResolver(width, height, DefaultParams())
			resolver.Resolve(history)
			result := resolver.Resolve(current)

			idx := (height/2)*width + width/2
			if result.Rejection[idx]&tt.want == 0 {
				t.Fatalf("wanted %v, got %v", tt.want, result.Rejection[idx])
			}
			diff := result.Final[idx].Sub(current.Color[idx])
			if math.Abs(diff.X) > 1e-8 || math.Abs(diff.Y) > 1e-8 || math.Abs(diff.Z) > 1e-8 {
				t.Fatalf("rejected pixel did not use current frame: %+v", result.Final[idx])
			}
		})
	}
}

func TestNeighborhoodClampRejectsOutOfRangeHistory(t *testing.T) {
	const width, height = 8, 8
	history := uniformBuffer(width, height, mathutil.V3(5, 5, 5))
	current := uniformBuffer(width, height, mathutil.V3(0.10, 0.05, 0.02))
	resolver := NewResolver(width, height, DefaultParams())
	resolver.Resolve(history)
	result := resolver.Resolve(current)

	idx := 3*width + 3
	if result.Rejection[idx] != RejectNone {
		t.Fatalf("unexpected rejection: %v", result.Rejection[idx])
	}
	if result.Final[idx].MaxComponent() > 0.11 {
		t.Fatalf("history was not neighborhood-clamped: %+v", result.Final[idx])
	}
}

func uniformBuffer(width, height int, color mathutil.Vec3) renderer.Buffer {
	buf := renderer.NewBuffer(width, height)
	for i := range buf.Color {
		buf.Color[i] = color
		buf.Normal[i] = mathutil.V3(0, 0, 1)
		buf.Depth[i] = 5
		buf.PrevDepth[i] = 5
	}
	return buf
}

func stepBuffer(width, height, boundary int, motionX float64) renderer.Buffer {
	buf := uniformBuffer(width, height, mathutil.V3(0.02, 0.02, 0.02))
	for y := 0; y < height; y++ {
		for x := boundary; x < width; x++ {
			buf.Color[y*width+x] = mathutil.V3(0.8, 0.8, 0.8)
		}
	}
	for i := range buf.Motion {
		buf.Motion[i] = mathutil.Vec2{X: motionX}
	}
	return buf
}

func checkerNoiseBuffer(width, height int, base mathutil.Vec3, amount float64) renderer.Buffer {
	buf := uniformBuffer(width, height, base)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			delta := amount
			if (x+y)&1 != 0 {
				delta = -amount
			}
			buf.Color[y*width+x] = base.Add(mathutil.V3(delta, delta, delta))
		}
	}
	return buf
}

func maxColorError(a, b []mathutil.Vec3) float64 {
	maxError := 0.0
	for i := range a {
		d := a[i].Sub(b[i])
		maxError = math.Max(maxError, math.Abs(d.X))
		maxError = math.Max(maxError, math.Abs(d.Y))
		maxError = math.Max(maxError, math.Abs(d.Z))
	}
	return maxError
}
