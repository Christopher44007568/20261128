package scene

import (
	"math"
	"testing"

	"motionblur/internal/mathx"
)

func TestShutterScaleDefinesSampleInterval(t *testing.T) {
	timeline := DefaultTimeline(160, 90)
	timeline.ShutterScale = 0.6
	timeline.SubframeCount = 9

	open, close := timeline.ShutterInterval(10)
	if math.Abs(open-9.7) > 1e-12 || math.Abs(close-10.3) > 1e-12 {
		t.Fatalf("unexpected shutter interval: [%g, %g]", open, close)
	}
	times := timeline.SampleTimes(10)
	if len(times) != 9 {
		t.Fatalf("sample count = %d, want 9", len(times))
	}
	if math.Abs(times[0]-open) > 1e-12 || math.Abs(times[len(times)-1]-close) > 1e-12 {
		t.Fatalf("sample endpoints do not match shutter interval: %v", times)
	}
	if times[len(times)/2] != 10 {
		t.Fatalf("center subframe time = %g, want 10", times[len(times)/2])
	}
	for i := 1; i < len(times); i++ {
		if times[i] <= times[i-1] {
			t.Fatalf("sample times are not increasing: %v", times)
		}
	}

	timeline.ShutterScale = 0.15
	open, close = timeline.ShutterInterval(3)
	if math.Abs((close-open)-0.15) > 1e-12 {
		t.Fatalf("scaled shutter duration = %g, want 0.15", close-open)
	}
}

func TestVelocitySeparatesObjectAndCameraSources(t *testing.T) {
	timeline := DefaultTimeline(320, 180)
	state := timeline.At(4)
	var background, fan Hit
	var foundBackground, foundFan bool
	for y := 10; y < 170 && (!foundBackground || !foundFan); y += 3 {
		for x := 10; x < 310 && (!foundBackground || !foundFan); x += 3 {
			uv := mathx.V2(float64(x)/320, float64(y)/180)
			hit := state.Scene.Trace(state.Camera, state.BladeAngle, uv)
			if hit.Source == SourceFan {
				fan, foundFan = hit, true
			} else {
				background, foundBackground = hit, true
			}
		}
	}
	if !foundBackground || !foundFan {
		t.Fatal("scene did not contain both background and fan samples")
	}

	backgroundVelocity := timeline.Velocity(SourceBackground, background.Point, 4, 3)
	fanVelocity := timeline.Velocity(SourceFan, fan.Point, 4, 3)
	if !backgroundVelocity.Valid || !fanVelocity.Valid {
		t.Fatal("expected valid per-source velocities")
	}
	if backgroundVelocity.Object.Length() > 1e-9 {
		t.Fatalf("static background has object velocity %v", backgroundVelocity.Object)
	}
	if backgroundVelocity.Camera.Length() < 0.2 {
		t.Fatalf("camera velocity is too small: %v", backgroundVelocity.Camera)
	}
	if fanVelocity.Object.Length() < 0.2 {
		t.Fatalf("fan object velocity is too small: %v", fanVelocity.Object)
	}
	if fanVelocity.Combined.Sub(fanVelocity.Camera).Length() < 0.2 {
		t.Fatalf("fan combined velocity should differ from camera-only velocity: %+v", fanVelocity)
	}
}
