package temporal

import (
	"testing"

	"motionblur/internal/mathx"
	"motionblur/internal/render"
	"motionblur/internal/scene"
)

func TestFirstFrameIsFullyCleared(t *testing.T) {
	frame := syntheticFrame(12, 4, func(x, _ int) scene.Source {
		if x >= 4 && x <= 7 {
			return scene.SourceFan
		}
		return scene.SourceBackground
	}, func(scene.Source) mathx.Vec2 {
		return mathx.Vec2{}
	})
	resolver := NewResolver(frame.Width, frame.Height, DefaultParams())
	result := resolver.Resolve(frame)
	if !result.FirstFrame {
		t.Fatal("first resolve was not marked as a first frame")
	}
	for i := range result.Color {
		if result.Color[i] != frame.Color[i] {
			t.Fatalf("first frame pixel %d used stale history: %v != %v",
				i, result.Color[i], frame.Color[i])
		}
		if result.HistoryUsed[i] || result.Rejection[i] != RejectNoHistory {
			t.Fatalf("first frame pixel %d did not clear history state", i)
		}
	}

	resolver.Reset()
	result = resolver.Resolve(frame)
	if !result.FirstFrame {
		t.Fatal("resolve after Reset did not start a new first frame")
	}
	for i := range result.Color {
		if result.Color[i] != frame.Color[i] {
			t.Fatalf("pixel %d retained history after Reset", i)
		}
	}
}

func TestInvalidFrameResetsWithoutReadingHistory(t *testing.T) {
	resolver := NewResolver(4, 4, DefaultParams())
	result := resolver.Resolve(render.Frame{})
	if !result.FirstFrame || len(result.Color) != 0 {
		t.Fatalf("invalid frame produced unexpected result: %+v", result)
	}
}

func TestMovingEdgeRejectsBackgroundHistory(t *testing.T) {
	const width, height = 12, 4
	previous := syntheticFrame(width, height, func(x, _ int) scene.Source {
		if x >= 2 && x <= 3 {
			return scene.SourceFan
		}
		return scene.SourceBackground
	}, func(source scene.Source) mathx.Vec2 {
		if source == scene.SourceFan {
			return mathx.V2(-2, 0)
		}
		return mathx.Vec2{}
	})
	current := syntheticFrame(width, height, func(x, _ int) scene.Source {
		if x >= 4 && x <= 6 {
			return scene.SourceFan
		}
		return scene.SourceBackground
	}, func(source scene.Source) mathx.Vec2 {
		if source == scene.SourceFan {
			return mathx.V2(-2, 0)
		}
		return mathx.Vec2{}
	})

	resolver := NewResolver(width, height, DefaultParams())
	_ = resolver.Resolve(previous)
	result := resolver.Resolve(current)

	revealed := 2
	if !result.Disocclusion[revealed] {
		t.Fatalf("revealed background pixel %d was not marked as disocclusion", revealed)
	}
	if result.HistoryUsed[revealed] || result.Rejection[revealed]&RejectSourceMismatch == 0 {
		t.Fatalf("revealed background pixel %d reused foreground history: reason=%d",
			revealed, result.Rejection[revealed])
	}

	newCoverage := 6
	if result.HistoryUsed[newCoverage] || result.Rejection[newCoverage]&RejectSourceMismatch == 0 {
		t.Fatalf("new fan coverage pixel %d reused background history: reason=%d",
			newCoverage, result.Rejection[newCoverage])
	}

	oldObjectPoint := 4
	if !result.HistoryUsed[oldObjectPoint] {
		t.Fatalf("interior moving fan pixel %d should allow matching source history: reason=%d",
			oldObjectPoint, result.Rejection[oldObjectPoint])
	}
}

func TestVelocityMismatchRejectsHistory(t *testing.T) {
	const width, height = 9, 3
	previous := syntheticFrame(width, height, backgroundOnly,
		func(scene.Source) mathx.Vec2 { return mathx.V2(60, 0) })
	current := syntheticFrame(width, height, backgroundOnly,
		func(scene.Source) mathx.Vec2 { return mathx.Vec2{} })

	resolver := NewResolver(width, height, DefaultParams())
	_ = resolver.Resolve(previous)
	result := resolver.Resolve(current)

	pixel := width + 3
	if result.HistoryUsed[pixel] || result.Rejection[pixel]&RejectVelocity == 0 {
		t.Fatalf("velocity-mismatched history was accepted: reason=%d stats=%+v",
			result.Rejection[pixel], result.Stats)
	}
}

func TestDemoExercisesBackgroundBladesAndDisocclusion(t *testing.T) {
	const width, height = 112, 63
	timeline := scene.DefaultTimeline(width, height)
	resolver := NewResolver(width, height, DefaultParams())

	var first, last Result
	for frameIndex := 0; frameIndex < 8; frameIndex++ {
		frame := render.Render(timeline, float64(frameIndex))
		resolved := resolver.Resolve(frame)
		if frameIndex == 0 {
			first = resolved
		}
		if frameIndex == 7 {
			last = resolved
		}
	}

	if !first.FirstFrame {
		t.Fatal("first demo frame did not clear history")
	}
	if last.Stats.Disocclusion == 0 {
		t.Fatalf("demo did not exercise disocclusion: %+v", last.Stats)
	}
	if last.Stats.SourceRejects == 0 {
		t.Fatalf("demo did not reject wrong-source history: %+v", last.Stats)
	}
	if last.Stats.TemporalEdges == 0 {
		t.Fatalf("demo did not exercise exposure edges: %+v", last.Stats)
	}
	if last.Stats.HistoryAccepted == 0 {
		t.Fatalf("demo did not accept static background history: %+v", last.Stats)
	}

	foundEdge := false
	for i, edge := range last.TemporalEdge {
		if edge {
			foundEdge = true
			if last.HistoryUsed[i] {
				t.Fatalf("exposure-edge pixel %d accepted history", i)
			}
		}
	}
	if !foundEdge {
		t.Fatal("no exposure-edge mask entries were produced")
	}
}

func syntheticFrame(
	width, height int,
	sourceAt func(x, y int) scene.Source,
	velocityFor func(scene.Source) mathx.Vec2,
) render.Frame {
	pixels := width * height
	frame := render.Frame{
		Width:        width,
		Height:       height,
		CenterTime:   1,
		ShutterOpen:  0.75,
		ShutterClose: 1.25,
		ShutterScale: 0.5,
		Color:        make([]mathx.Vec3, pixels),
		Samples:      make([]render.Subframe, 3),
		FrontIndex:   0,
		CenterIndex:  1,
		BackIndex:    2,
	}
	for s := range frame.Samples {
		frame.Samples[s].Pixels = make([]render.Sample, pixels)
		frame.Samples[s].Time = frame.ShutterOpen + float64(s)*0.25
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			idx := y*width + x
			source := sourceAt(x, y)
			sample := render.Sample{
				Source: source,
				Depth:  4,
				World:  mathx.V3(float64(x), float64(y), 0),
				Velocity: scene.Velocity{
					Camera:   velocityFor(source),
					Combined: velocityFor(source),
					Valid:    true,
				},
			}
			if source == scene.SourceFan {
				sample.Color = mathx.V3(1, 0.35, 0.08)
			} else {
				sample.Color = mathx.V3(0.08, 0.3, 0.36)
			}
			frame.Color[idx] = sample.Color
			for s := range frame.Samples {
				frame.Samples[s].Pixels[idx] = sample
			}
		}
	}
	return frame
}

func backgroundOnly(int, int) scene.Source {
	return scene.SourceBackground
}
