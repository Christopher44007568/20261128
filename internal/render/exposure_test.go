package render

import (
	"math"
	"testing"

	"motionblur/internal/mathx"
	"motionblur/internal/scene"
)

func TestRenderExposureBuildsFrontCenterAndBackSubframes(t *testing.T) {
	timeline := scene.DefaultTimeline(160, 90)
	frame := Render(timeline, 5)
	if err := frame.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(frame.Samples) != 9 {
		t.Fatalf("subframe count = %d, want 9", len(frame.Samples))
	}
	if frame.Front().Time != frame.ShutterOpen {
		t.Fatalf("front time = %g, want %g", frame.Front().Time, frame.ShutterOpen)
	}
	if frame.Back().Time != frame.ShutterClose {
		t.Fatalf("back time = %g, want %g", frame.Back().Time, frame.ShutterClose)
	}
	if frame.Center().Time != frame.CenterTime {
		t.Fatalf("center time = %g, want %g", frame.Center().Time, frame.CenterTime)
	}
	if frame.CenterIndex != len(frame.Samples)/2 {
		t.Fatalf("center index = %d", frame.CenterIndex)
	}
}

func TestExposureIntegratesMovingBladeEdges(t *testing.T) {
	timeline := scene.DefaultTimeline(160, 90)
	frame := Render(timeline, 6)
	var mixedPixel = -1
	for i := range frame.Color {
		if frame.Front().Pixels[i].Source != frame.Back().Pixels[i].Source {
			mixedPixel = i
			break
		}
	}
	if mixedPixel < 0 {
		t.Fatal("fast fan exposure did not produce mixed source pixels")
	}
	integrated := frame.Color[mixedPixel]
	front := frame.Front().Pixels[mixedPixel].Color
	back := frame.Back().Pixels[mixedPixel].Color
	if vectorDistance(integrated, front) < 1e-4 || vectorDistance(integrated, back) < 1e-4 {
		t.Fatalf("motion-blurred color should be a temporal mixture: integrated=%v front=%v back=%v",
			integrated, front, back)
	}
	for i, color := range frame.Color {
		if !mathx.Finite(color.X) || !mathx.Finite(color.Y) || !mathx.Finite(color.Z) {
			t.Fatalf("non-finite color at pixel %d: %v", i, color)
		}
	}
}

func TestShorterShutterCoversFewerTemporalEdges(t *testing.T) {
	timeline := scene.DefaultTimeline(120, 68)
	timeline.ShutterScale = 0.1
	short := countMixedPixels(Render(timeline, 5))

	timeline.ShutterScale = 0.9
	long := countMixedPixels(Render(timeline, 5))

	if short == 0 || long == 0 {
		t.Fatalf("expected temporal edges at both shutter scales: short=%d long=%d", short, long)
	}
	if short >= long {
		t.Fatalf("short shutter should cover fewer source-mixed pixels: short=%d long=%d", short, long)
	}
}

func countMixedPixels(frame Frame) int {
	count := 0
	for i := range frame.Color {
		first := frame.Samples[0].Pixels[i].Source
		for s := 1; s < len(frame.Samples); s++ {
			if frame.Samples[s].Pixels[i].Source != first {
				count++
				break
			}
		}
	}
	return count
}

func vectorDistance(a, b mathx.Vec3) float64 {
	return math.Max(math.Abs(a.X-b.X), math.Max(math.Abs(a.Y-b.Y), math.Abs(a.Z-b.Z)))
}
