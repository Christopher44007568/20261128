package temporal

import (
	"math"

	"motionblur/internal/mathx"
	"motionblur/internal/render"
	"motionblur/internal/scene"
)

type RejectReason uint16

const (
	RejectNone      RejectReason = 0
	RejectNoHistory RejectReason = 1 << (iota - 1)
	RejectOutOfBounds
	RejectSourceMismatch
	RejectTemporalEdge
	RejectDepth
	RejectVelocity
	RejectHighMotion
)

type Params struct {
	DepthAbsTolerance    float64
	DepthRelTolerance    float64
	VelocityAbsTolerance float64
	VelocityRelTolerance float64
	StaticHistoryWeight  float64
	MovingHistoryWeight  float64
	MaxHistoryPixels     float64
}

func DefaultParams() Params {
	return Params{
		DepthAbsTolerance:    0.035,
		DepthRelTolerance:    0.012,
		VelocityAbsTolerance: 12.0,
		VelocityRelTolerance: 0.60,
		StaticHistoryWeight:  0.82,
		MovingHistoryWeight:  0.38,
		MaxHistoryPixels:     56,
	}
}

type Stats struct {
	HistoryAccepted int
	Disocclusion    int
	TemporalEdges   int
	SourceRejects   int
	DepthRejects    int
	VelocityRejects int
	OutOfBounds     int
	HighMotion      int
}

type Result struct {
	Color        []mathx.Vec3
	HistoryUsed  []bool
	Disocclusion []bool
	TemporalEdge []bool
	Rejection    []RejectReason
	FirstFrame   bool
	Stats        Stats
}

type historyState struct {
	width    int
	height   int
	color    []mathx.Vec3
	depth    []float64
	source   []scene.Source
	velocity []mathx.Vec2
}

type Resolver struct {
	Params      Params
	Width       int
	Height      int
	Stats       Stats
	history     historyState
	initialized bool
}

func NewResolver(width, height int, params Params) *Resolver {
	return &Resolver{
		Params: params,
		Width:  width,
		Height: height,
	}
}

func (r *Resolver) Reset() {
	r.history = historyState{}
	r.initialized = false
}

func (r *Resolver) Validate() error {
	if r.Width <= 0 || r.Height <= 0 {
		return errInvalidSize
	}
	return nil
}

func (r *Resolver) Resolve(frame render.Frame) Result {
	if err := frame.Validate(); err != nil {
		r.Reset()
		return Result{FirstFrame: true}
	}
	if frame.Width != r.Width || frame.Height != r.Height {
		r.Reset()
		r.Width = frame.Width
		r.Height = frame.Height
	}
	pixels := r.Width * r.Height
	r.Stats = Stats{}
	result := Result{
		Color:        make([]mathx.Vec3, pixels),
		HistoryUsed:  make([]bool, pixels),
		Disocclusion: make([]bool, pixels),
		TemporalEdge: make([]bool, pixels),
		Rejection:    make([]RejectReason, pixels),
	}

	if !r.initialized || r.history.width != r.Width || r.history.height != r.Height {
		r.history = newHistory(r.Width, r.Height)
		result.FirstFrame = true
		copy(result.Color, frame.Color)
		for i := range result.Rejection {
			result.Rejection[i] = RejectNoHistory
		}
		r.storeHistory(frame, result.Color)
		result.Stats = r.Stats
		return result
	}

	center := frame.Center()
	for y := 0; y < r.Height; y++ {
		for x := 0; x < r.Width; x++ {
			idx := y*r.Width + x
			edge := exposureEdge(frame, x, y)
			result.TemporalEdge[idx] = edge
			current := center.Pixels[idx]
			previousSource := r.nearestSource(
				float64(x)+0.5+current.Velocity.Combined.X,
				float64(y)+0.5+current.Velocity.Combined.Y,
			)
			if current.Source.IsBackground() && (previousSource == scene.SourceFan || edge) {
				result.Disocclusion[idx] = true
				r.Stats.Disocclusion++
			}
			reason := RejectNone
			if edge {
				reason |= RejectTemporalEdge
			}
			if !current.Velocity.Valid || current.Velocity.Length() > r.Params.MaxHistoryPixels {
				reason |= RejectHighMotion
			}
			color, _, velocity, sourceOK, boundsOK, depthOK := r.sampleHistory(
				x, y, current.Source, current.Depth, current.Velocity.Combined,
			)
			if !boundsOK {
				reason |= RejectOutOfBounds
			}
			if !sourceOK {
				reason |= RejectSourceMismatch
			}
			if boundsOK && sourceOK && !depthOK {
				reason |= RejectDepth
			}
			if boundsOK && sourceOK && depthOK && !velocityOK(
				velocity, current.Velocity.Combined, r.Params,
			) {
				reason |= RejectVelocity
			}
			result.Rejection[idx] = reason
			if reason != RejectNone {
				result.Color[idx] = frame.Color[idx]
				r.accumulateStats(reason)
				continue
			}

			weight := r.Params.StaticHistoryWeight
			if !current.Source.IsBackground() {
				weight = r.Params.MovingHistoryWeight
			}
			result.Color[idx] = frame.Color[idx].Lerp(color, weight)
			result.HistoryUsed[idx] = true
			r.Stats.HistoryAccepted++
		}
	}
	r.storeHistory(frame, result.Color)
	result.Stats = r.Stats
	return result
}

func (r *Resolver) accumulateStats(reason RejectReason) {
	if reason&RejectSourceMismatch != 0 {
		r.Stats.SourceRejects++
	}
	if reason&RejectDepth != 0 {
		r.Stats.DepthRejects++
	}
	if reason&RejectVelocity != 0 {
		r.Stats.VelocityRejects++
	}
	if reason&RejectOutOfBounds != 0 {
		r.Stats.OutOfBounds++
	}
	if reason&RejectHighMotion != 0 {
		r.Stats.HighMotion++
	}
	if reason&RejectTemporalEdge != 0 {
		r.Stats.TemporalEdges++
	}
}

func exposureEdge(frame render.Frame, x, y int) bool {
	idx := y*frame.Width + x
	first := frame.Samples[0].Pixels[idx].Source
	for i := 1; i < len(frame.Samples); i++ {
		if frame.Samples[i].Pixels[idx].Source != first {
			return true
		}
	}
	return false
}

func newHistory(width, height int) historyState {
	pixels := width * height
	return historyState{
		width:    width,
		height:   height,
		color:    make([]mathx.Vec3, pixels),
		depth:    make([]float64, pixels),
		source:   make([]scene.Source, pixels),
		velocity: make([]mathx.Vec2, pixels),
	}
}

func (r *Resolver) storeHistory(frame render.Frame, color []mathx.Vec3) {
	center := frame.Center()
	copy(r.history.color, color)
	for i := range color {
		r.history.depth[i] = center.Pixels[i].Depth
		r.history.source[i] = center.Pixels[i].Source
		r.history.velocity[i] = center.Pixels[i].Velocity.Combined
	}
	r.initialized = true
}

func (r *Resolver) nearestSource(px, py float64) scene.Source {
	x := int(math.Floor(px))
	y := int(math.Floor(py))
	if x < 0 || x >= r.history.width || y < 0 || y >= r.history.height {
		return scene.SourceBackground
	}
	return r.history.source[y*r.history.width+x]
}

func (r *Resolver) sampleHistory(
	x, y int,
	source scene.Source,
	depth float64,
	velocity mathx.Vec2,
) (color mathx.Vec3, sampledDepth float64, sampledVelocity mathx.Vec2, sourceOK, boundsOK, depthOK bool) {
	px := float64(x) + 0.5 + velocity.X - 0.5
	py := float64(y) + 0.5 + velocity.Y - 0.5
	x0, y0 := int(math.Floor(px)), int(math.Floor(py))
	fx, fy := px-float64(x0), py-float64(y0)
	if x0 < 0 || y0 < 0 || x0+1 >= r.history.width || y0+1 >= r.history.height {
		return mathx.Vec3{}, 0, mathx.Vec2{}, false, false, false
	}
	weights := [4]float64{
		(1 - fx) * (1 - fy),
		fx * (1 - fy),
		(1 - fx) * fy,
		fx * fy,
	}
	indices := [4]int{
		y0*r.history.width + x0,
		y0*r.history.width + x0 + 1,
		(y0+1)*r.history.width + x0,
		(y0+1)*r.history.width + x0 + 1,
	}
	for i, idx := range indices {
		if weights[i] > 1e-9 && r.history.source[idx] != source {
			return mathx.Vec3{}, 0, mathx.Vec2{}, false, true, false
		}
	}
	var colorSum mathx.Vec3
	var depthSum float64
	var velocitySum mathx.Vec2
	var totalWeight float64
	for i, idx := range indices {
		weight := weights[i]
		if weight <= 1e-9 {
			continue
		}
		colorSum = colorSum.Add(r.history.color[idx].Mul(weight))
		depthSum += r.history.depth[idx] * weight
		velocitySum = velocitySum.Add(r.history.velocity[idx].Mul(weight))
		totalWeight += weight
	}
	if totalWeight <= 1e-9 {
		return mathx.Vec3{}, 0, mathx.Vec2{}, false, true, false
	}
	color = colorSum.Mul(1 / totalWeight)
	sampledDepth = depthSum / totalWeight
	sampledVelocity = velocitySum.Mul(1 / totalWeight)
	depthTolerance := r.Params.DepthAbsTolerance + r.Params.DepthRelTolerance*math.Max(depth, sampledDepth)
	depthOK = math.Abs(depth-sampledDepth) <= depthTolerance
	return color, sampledDepth, sampledVelocity, true, true, depthOK
}

func velocityOK(previous, current mathx.Vec2, params Params) bool {
	speed := math.Max(previous.Length(), current.Length())
	tolerance := params.VelocityAbsTolerance + params.VelocityRelTolerance*speed
	return previous.Sub(current).Length() <= tolerance
}

var errInvalidSize = &sizeError{}

type sizeError struct{}

func (*sizeError) Error() string {
	return "temporal resolver requires a positive frame size"
}
