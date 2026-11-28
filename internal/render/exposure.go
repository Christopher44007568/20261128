package render

import (
	"fmt"

	"motionblur/internal/mathx"
	"motionblur/internal/scene"
)

type Sample struct {
	Color    mathx.Vec3
	Depth    float64
	Source   scene.Source
	World    mathx.Vec3
	Velocity scene.Velocity
}

type Subframe struct {
	Time   float64
	Pixels []Sample
}

func (s Subframe) Pixel(width, x, y int) Sample {
	return s.Pixels[y*width+x]
}

type Frame struct {
	Width        int
	Height       int
	CenterTime   float64
	ShutterOpen  float64
	ShutterClose float64
	ShutterScale float64
	Samples      []Subframe
	Color        []mathx.Vec3

	FrontIndex  int
	CenterIndex int
	BackIndex   int
}

func (f Frame) PixelCount() int {
	return f.Width * f.Height
}

func (f Frame) Front() Subframe {
	return f.Samples[f.FrontIndex]
}

func (f Frame) Center() Subframe {
	return f.Samples[f.CenterIndex]
}

func (f Frame) Back() Subframe {
	return f.Samples[f.BackIndex]
}

func Render(tl scene.Timeline, centerTime float64) Frame {
	times := tl.SampleTimes(centerTime)
	open, close := tl.ShutterInterval(centerTime)
	frame := Frame{
		Width:        tl.Width,
		Height:       tl.Height,
		CenterTime:   centerTime,
		ShutterOpen:  open,
		ShutterClose: close,
		ShutterScale: tl.ShutterScale,
		Samples:      make([]Subframe, len(times)),
		Color:        make([]mathx.Vec3, tl.Width*tl.Height),
		FrontIndex:   0,
		CenterIndex:  len(times) / 2,
		BackIndex:    len(times) - 1,
	}

	for i, sampleTime := range times {
		frame.Samples[i] = renderSubframe(tl, sampleTime)
	}
	integrate(frame)
	return frame
}

func renderSubframe(tl scene.Timeline, time float64) Subframe {
	state := tl.At(time)
	subframe := Subframe{
		Time:   time,
		Pixels: make([]Sample, tl.Width*tl.Height),
	}
	invWidth := 1 / float64(tl.Width)
	invHeight := 1 / float64(tl.Height)
	for y := 0; y < tl.Height; y++ {
		for x := 0; x < tl.Width; x++ {
			uv := mathx.Vec2{
				X: (float64(x) + 0.5) * invWidth,
				Y: (float64(y) + 0.5) * invHeight,
			}
			hit := state.Scene.Trace(state.Camera, state.BladeAngle, uv)
			velocity := tl.Velocity(hit.Source, hit.Point, time, time-1)
			subframe.Pixels[y*tl.Width+x] = Sample{
				Color:    hit.Color,
				Depth:    hit.Depth,
				Source:   hit.Source,
				World:    hit.Point,
				Velocity: velocity,
			}
		}
	}
	return subframe
}

func integrate(frame Frame) {
	if len(frame.Samples) == 0 || len(frame.Color) == 0 {
		return
	}
	count := len(frame.Samples)
	endpointWeight := 0.5
	totalWeight := float64(count-2) + 2*endpointWeight
	for i := range frame.Color {
		var sum mathx.Vec3
		for s := range frame.Samples {
			weight := 1.0
			if s == 0 || s == count-1 {
				weight = endpointWeight
			}
			sum = sum.Add(frame.Samples[s].Pixels[i].Color.Mul(weight))
		}
		frame.Color[i] = sum.Mul(1 / totalWeight)
	}
}

func (f Frame) Validate() error {
	if f.Width <= 0 || f.Height <= 0 {
		return fmt.Errorf("invalid frame size %dx%d", f.Width, f.Height)
	}
	if len(f.Samples) < 3 {
		return fmt.Errorf("need at least three subframes, got %d", len(f.Samples))
	}
	if len(f.Color) != f.PixelCount() {
		return fmt.Errorf("color size %d does not match %d pixels", len(f.Color), f.PixelCount())
	}
	for i := range f.Samples {
		if len(f.Samples[i].Pixels) != f.PixelCount() {
			return fmt.Errorf("subframe %d size mismatch", i)
		}
	}
	return nil
}
