package main

import (
	"fmt"
)

const fingerprintPrime = uint64(1099511628211)

func (r *Renderer) Snapshot(passID int, label string, expected RenderState, mismatches []StateMismatch, hasEnd bool) StateSnapshot {
	snap := StateSnapshot{
		PassID:          passID,
		Label:           label,
		ExpectedOnEntry: expected,
		ActualOnEntry:   r.state,
		AtEnd:           r.state,
		HasEndState:     hasEnd,
		EntryMismatches: mismatches,
	}
	hashes := [3]fnvHash{newFnv(), newFnv(), newFnv()}
	var depth fnvHash = newFnv()
	for i, c := range r.frame.Color {
		q := quantize(c)
		hashes[0].writeByte(channelByte(q.R))
		hashes[1].writeByte(channelByte(q.G))
		hashes[2].writeByte(channelByte(q.B))
		depth.writeByte(r.frame.Stencil[i])
	}
	snap.ColorFingerprint = [3]uint64{hashes[0].sum(), hashes[1].sum(), hashes[2].sum()}
	snap.DepthFingerprint = depth.sum()
	return snap
}

func channelByte(v float64) byte {
	return byte(clamp01(v)*255 + 0.5)
}

type fnvHash struct {
	value uint64
}

func newFnv() fnvHash { return fnvHash{value: 14695981039346656037} }

func (h *fnvHash) writeByte(b byte) {
	h.value ^= uint64(b)
	h.value *= fingerprintPrime
}

func (h fnvHash) sum() uint64 { return h.value }

// StateMismatch names one concrete state item whose actual value diverges
// from the pass contract. The Path is the stable back-reference used by the
// first-bad-pixel diagnosis.
type StateMismatch struct {
	Path     string
	Expected string
	Actual   string
}

func DiffState(expected, actual RenderState) []StateMismatch {
	var mismatches []StateMismatch
	if expected.ScissorEnabled != actual.ScissorEnabled {
		mismatches = append(mismatches, StateMismatch{
			Path:     "render_state.scissor.enabled",
			Expected: fmt.Sprintf("%v", expected.ScissorEnabled),
			Actual:   fmt.Sprintf("%v", actual.ScissorEnabled),
		})
	}
	if expected.Scissor != actual.Scissor {
		mismatches = append(mismatches, StateMismatch{
			Path:     "render_state.scissor.rect",
			Expected: formatRect(expected.Scissor),
			Actual:   formatRect(actual.Scissor),
		})
	}
	if expected.Blend != actual.Blend {
		mismatches = append(mismatches, StateMismatch{
			Path:     "render_state.blend.mode",
			Expected: expected.Blend.String(),
			Actual:   actual.Blend.String(),
		})
	}
	mismatches = append(mismatches, DiffStencil("render_state.stencil", expected.Stencil, actual.Stencil)...)
	return mismatches
}

func DiffStencil(prefix string, expected, actual StencilState) []StateMismatch {
	var mismatches []StateMismatch
	if expected.Enabled != actual.Enabled {
		mismatches = append(mismatches, StateMismatch{
			Path: prefix + ".enabled", Expected: fmt.Sprintf("%v", expected.Enabled),
			Actual: fmt.Sprintf("%v", actual.Enabled),
		})
	}
	if expected.Ref != actual.Ref {
		mismatches = append(mismatches, StateMismatch{
			Path: prefix + ".ref", Expected: fmt.Sprintf("%d", expected.Ref),
			Actual: fmt.Sprintf("%d", actual.Ref),
		})
	}
	if expected.Func != actual.Func {
		mismatches = append(mismatches, StateMismatch{
			Path: prefix + ".func", Expected: expected.Func.String(),
			Actual: actual.Func.String(),
		})
	}
	if expected.Op != actual.Op {
		mismatches = append(mismatches, StateMismatch{
			Path: prefix + ".op", Expected: expected.Op.String(),
			Actual: actual.Op.String(),
		})
	}
	return mismatches
}

func formatRect(r Rect) string {
	return fmt.Sprintf("(x0=%d,y0=%d,x1=%d,y1=%d)", r.X0, r.Y0, r.X1, r.Y1)
}
