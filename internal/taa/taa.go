package taa

import (
	"taa/internal/mathutil"
	"taa/internal/renderer"
)

type Params struct {
	DepthAbsTolerance    float64
	DepthRelTolerance    float64
	NormalMinDot         float64
	VelocityAbsTolerance float64
	VelocityRelTolerance float64
	ClampGamma           float64
	StaticCurrentWeight  float64
	MotionCurrentWeight  float64
	MotionRampStart      float64
	MotionRampEnd        float64
	MaxMotionPixels      float64
}

func DefaultParams() Params {
	return Params{
		DepthAbsTolerance:    0.035,
		DepthRelTolerance:    0.025,
		NormalMinDot:         0.86,
		VelocityAbsTolerance: 1.5,
		VelocityRelTolerance: 0.12,
		ClampGamma:           1.25,
		StaticCurrentWeight:  0.085,
		MotionCurrentWeight:  0.30,
		MotionRampStart:      1.0,
		MotionRampEnd:        18.0,
		MaxMotionPixels:      4096,
	}
}

type Result struct {
	Final         []mathutil.Vec3
	RawHistory    []mathutil.Vec3
	Rejection     []RejectReason
	CurrentWeight []float32
}

type Resolver struct {
	Params  Params
	Width   int
	Height  int
	history renderer.Buffer
	valid   bool
}

func NewResolver(width, height int, params Params) *Resolver {
	return &Resolver{
		Params: params,
		Width:  width,
		Height: height,
	}
}

func (r *Resolver) Reset() {
	r.valid = false
	r.history = renderer.Buffer{}
}

func (r *Resolver) Resolve(current renderer.Buffer) Result {
	result := Result{
		Final:         make([]mathutil.Vec3, r.Width*r.Height),
		RawHistory:    make([]mathutil.Vec3, r.Width*r.Height),
		Rejection:     make([]RejectReason, r.Width*r.Height),
		CurrentWeight: make([]float32, r.Width*r.Height),
	}
	if !r.valid {
		copy(result.Final, current.Color)
		for i := range result.Rejection {
			result.Rejection[i] = RejectNoHistory
			result.CurrentWeight[i] = 1
		}
	} else {
		copy(result.RawHistory, r.history.Color)
		for y := 0; y < r.Height; y++ {
			for x := 0; x < r.Width; x++ {
				r.resolvePixel(current, x, y, &result)
			}
		}
	}

	r.history = current.Clone()
	copy(r.history.Color, result.Final)
	r.valid = true
	return result
}
