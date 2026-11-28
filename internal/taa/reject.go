package taa

import "taa/internal/mathutil"

type RejectReason uint8

const (
	RejectNone       RejectReason = 0
	RejectNoHistory  RejectReason = 1 << 0
	RejectOutOfBound RejectReason = 1 << 1
	RejectDepth      RejectReason = 1 << 2
	RejectNormal     RejectReason = 1 << 3
	RejectVelocity   RejectReason = 1 << 4
)

func (r RejectReason) Rejected() bool {
	return r != RejectNone
}

func (r RejectReason) DebugColor() mathutil.Vec3 {
	if r == RejectNone {
		return mathutil.Vec3{}
	}
	color := mathutil.Vec3{}
	if r&RejectNoHistory != 0 {
		color = color.Add(mathutil.V3(0.7, 0.0, 0.7))
	}
	if r&RejectOutOfBound != 0 {
		color = color.Add(mathutil.V3(1.0, 0.05, 0.02))
	}
	if r&RejectDepth != 0 {
		color = color.Add(mathutil.V3(0.05, 1.0, 0.05))
	}
	if r&RejectNormal != 0 {
		color = color.Add(mathutil.V3(0.05, 0.2, 1.0))
	}
	if r&RejectVelocity != 0 {
		color = color.Add(mathutil.V3(1.0, 0.85, 0.02))
	}
	return mathutil.V3(
		mathutil.Clamp(color.X, 0, 1),
		mathutil.Clamp(color.Y, 0, 1),
		mathutil.Clamp(color.Z, 0, 1),
	)
}
