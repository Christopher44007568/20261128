package scene

import (
	"math"

	"motionblur/internal/mathx"
)

type Velocity struct {
	Object   mathx.Vec2
	Camera   mathx.Vec2
	Combined mathx.Vec2
	Valid    bool
}

func (v Velocity) Length() float64 {
	return v.Combined.Length()
}

type State struct {
	Time       float64
	Camera     Camera
	BladeAngle float64
	Scene      Scene
}

type Timeline struct {
	Width            int
	Height           int
	ShutterScale     float64
	SubframeCount    int
	BladeRadPerFrame float64
	Scene            Scene
}

func DefaultTimeline(width, height int) Timeline {
	return Timeline{
		Width:            width,
		Height:           height,
		ShutterScale:     0.60,
		SubframeCount:    9,
		BladeRadPerFrame: 0.56,
		Scene:            DefaultScene(),
	}
}

func (t Timeline) At(time float64) State {
	cameraX := -0.32 + 0.072*time
	cameraY := 0.045 * math.Sin(0.85*time)
	position := mathx.V3(cameraX, cameraY, -3.05)
	target := mathx.V3(
		0.035*time+0.12*math.Sin(0.55*time),
		0.055*math.Cos(0.42*time),
		0,
	)
	aspect := float64(t.Width) / float64(t.Height)
	return State{
		Time:       time,
		Camera:     NewCamera(position, target, 38, aspect),
		BladeAngle: t.BladeRadPerFrame*time + 0.16*math.Sin(0.33*time),
		Scene:      t.Scene,
	}
}

func (t Timeline) ShutterInterval(centerTime float64) (open, close float64) {
	half := 0.5 * t.ShutterScale
	return centerTime - half, centerTime + half
}

func NormalizeSubframeCount(n int) int {
	if n < 3 {
		n = 3
	}
	if n%2 == 0 {
		n++
	}
	return n
}

func (t Timeline) SampleTimes(centerTime float64) []float64 {
	count := NormalizeSubframeCount(t.SubframeCount)
	open, close := t.ShutterInterval(centerTime)
	times := make([]float64, count)
	step := (close - open) / float64(count-1)
	for i := range times {
		times[i] = open + float64(i)*step
	}
	times[count/2] = centerTime
	return times
}

func (t Timeline) PreviousWorld(source Source, point mathx.Vec3, fromTime, toTime float64) mathx.Vec3 {
	if source != SourceFan {
		return point
	}
	delta := t.At(toTime).BladeAngle - t.At(fromTime).BladeAngle
	return mathx.RotateZ(point, delta)
}

func (t Timeline) Velocity(source Source, point mathx.Vec3, fromTime, toTime float64) Velocity {
	current := t.At(fromTime)
	previous := t.At(toTime)
	currentUV, ok := current.Camera.Project(point)
	if !ok {
		return Velocity{}
	}
	previousWorld := t.PreviousWorld(source, point, fromTime, toTime)

	cameraOnly, cameraOK := previous.Camera.Project(point)
	objectOnly, objectOK := current.Camera.Project(previousWorld)
	combined, combinedOK := previous.Camera.Project(previousWorld)
	if !cameraOK || !objectOK || !combinedOK {
		return Velocity{}
	}
	toPixels := func(uv mathx.Vec2) mathx.Vec2 {
		return mathx.V2(
			(uv.X-currentUV.X)*float64(t.Width),
			(uv.Y-currentUV.Y)*float64(t.Height),
		)
	}
	return Velocity{
		Object:   toPixels(objectOnly),
		Camera:   toPixels(cameraOnly),
		Combined: toPixels(combined),
		Valid:    true,
	}
}
