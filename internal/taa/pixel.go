package taa

import (
	"math"

	"taa/internal/mathutil"
	"taa/internal/renderer"
)

func (r *Resolver) resolvePixel(current renderer.Buffer, x, y int, result *Result) {
	idx := y*r.Width + x
	result.RawHistory[idx] = r.history.Color[idx]

	motion := current.Motion[idx]
	sampleX := (float64(x) + 0.5) + motion.X
	sampleY := (float64(y) + 0.5) + motion.Y
	texelX := sampleX - 0.5
	texelY := sampleY - 0.5

	if !finite(motion.X) || !finite(motion.Y) ||
		motion.Length() > r.Params.MaxMotionPixels ||
		texelX < 0 || texelY < 0 ||
		texelX > float64(r.Width-1) || texelY > float64(r.Height-1) {
		result.Rejection[idx] = RejectOutOfBound
		result.Final[idx] = current.Color[idx]
		result.CurrentWeight[idx] = 1
		return
	}

	historyColor, nearestX, nearestY := r.sampleHistoryColor(texelX, texelY)
	historyIdx := nearestY*r.Width + nearestX
	reason := r.validate(current, idx, historyIdx, motion)
	result.Rejection[idx] = reason
	if reason.Rejected() {
		result.Final[idx] = current.Color[idx]
		result.CurrentWeight[idx] = 1
		return
	}

	clamped := r.clampToNeighborhood(current, x, y, historyColor)
	speed := motion.Length()
	motionWeight := mathutil.Smoothstep(
		r.Params.MotionRampStart,
		r.Params.MotionRampEnd,
		speed,
	)
	currentWeight := mathutil.Lerp(
		r.Params.StaticCurrentWeight,
		r.Params.MotionCurrentWeight,
		motionWeight,
	)
	result.Final[idx] = clamped.Lerp(current.Color[idx], currentWeight)
	result.CurrentWeight[idx] = float32(currentWeight)
}

func (r *Resolver) sampleHistoryColor(texelX, texelY float64) (mathutil.Vec3, int, int) {
	x0 := int(math.Floor(texelX))
	y0 := int(math.Floor(texelY))
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= r.Width {
		x1 = r.Width - 1
	}
	if y1 >= r.Height {
		y1 = r.Height - 1
	}
	fx := texelX - float64(x0)
	fy := texelY - float64(y0)
	c00 := r.history.Color[y0*r.Width+x0]
	c10 := r.history.Color[y0*r.Width+x1]
	c01 := r.history.Color[y1*r.Width+x0]
	c11 := r.history.Color[y1*r.Width+x1]
	top := c00.Lerp(c10, fx)
	bottom := c01.Lerp(c11, fx)

	nearestX := int(math.Floor(texelX + 0.5))
	nearestY := int(math.Floor(texelY + 0.5))
	nearestX = min(max(nearestX, 0), r.Width-1)
	nearestY = min(max(nearestY, 0), r.Height-1)
	return top.Lerp(bottom, fy), nearestX, nearestY
}

func (r *Resolver) validate(
	current renderer.Buffer,
	currentIdx, historyIdx int,
	motion mathutil.Vec2,
) RejectReason {
	var reason RejectReason

	expectedDepth := float64(current.PrevDepth[currentIdx])
	historyDepth := float64(r.history.Depth[historyIdx])
	depthTolerance := r.Params.DepthAbsTolerance +
		r.Params.DepthRelTolerance*math.Max(math.Abs(expectedDepth), math.Abs(historyDepth))
	if math.Abs(expectedDepth-historyDepth) > depthTolerance {
		reason |= RejectDepth
	}

	currentNormal := current.Normal[currentIdx]
	historyNormal := r.history.Normal[historyIdx]
	if currentNormal.LengthSquared() > 0.25 && historyNormal.LengthSquared() > 0.25 {
		if currentNormal.Normalize().Dot(historyNormal.Normalize()) < r.Params.NormalMinDot {
			reason |= RejectNormal
		}
	}

	historyMotion := r.history.Motion[historyIdx]
	motionDelta := motion.Sub(historyMotion).Length()
	velocityTolerance := r.Params.VelocityAbsTolerance +
		r.Params.VelocityRelTolerance*math.Max(motion.Length(), historyMotion.Length())
	if !finite(historyMotion.X) || !finite(historyMotion.Y) || motionDelta > velocityTolerance {
		reason |= RejectVelocity
	}
	return reason
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
