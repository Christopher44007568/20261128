package main

import "math"

// RGB is a linear-space color with float components in [0,1].
type RGB struct {
	R, G, B float64
}

// Rect is a scissor rectangle in pixel coordinates, inclusive on both edges.
type Rect struct {
	X0, Y0, X1, Y1 int
}

func (r Rect) contains(x, y int) bool {
	return x >= r.X0 && x <= r.X1 && y >= r.Y0 && y <= r.Y1
}

// BlendMode enumerates the fixed-function blending contracts.
type BlendMode int

const (
	BlendNone BlendMode = iota
	BlendAlpha
	BlendAdd
)

func (b BlendMode) String() string {
	switch b {
	case BlendAlpha:
		return "alpha"
	case BlendAdd:
		return "add"
	default:
		return "none"
	}
}

// StencilState is the full stencil pipeline configuration.
type StencilState struct {
	Enabled bool
	Ref     uint8
	Func    StencilFunc
	Op      StencilOp
}

type StencilFunc int

const (
	StencilAlways StencilFunc = iota
	StencilEqual
)

func (f StencilFunc) String() string {
	if f == StencilEqual {
		return "equal"
	}
	return "always"
}

type StencilOp int

const (
	StencilKeep StencilOp = iota
	StencilReplace
)

func (o StencilOp) String() string {
	if o == StencilReplace {
		return "replace"
	}
	return "keep"
}

// RenderState is the mutable fixed-function state that can leak between passes.
type RenderState struct {
	ScissorEnabled bool
	Scissor        Rect
	Blend          BlendMode
	Stencil        StencilState
}

// DrawKind identifies the geometry/state operation carried by a command.
type DrawKind int

const (
	DrawRect DrawKind = iota
	DrawDisk
	StencilMark
	StateSet
	DisableStencil
)

// DrawCommand is one recorded command replayed identically by every variant.
type DrawCommand struct {
	Kind   DrawKind
	Color  RGB
	Alpha  float64
	Rect   Rect
	Cx, Cy int
	Radius int
	State  RenderState
}

// StateSnapshot is the per-pass audit record required by the task.
type StateSnapshot struct {
	PassID           int
	Label            string
	ExpectedOnEntry  RenderState
	ActualOnEntry    RenderState
	AtEnd            RenderState
	HasEndState      bool
	EntryMismatches  []StateMismatch
	ColorFingerprint [3]uint64
	DepthFingerprint uint64
}

// Framebuffer owns color and stencil storage for one render target.
type Framebuffer struct {
	Width, Height int
	Color         []RGB
	Stencil       []uint8
}

func NewFramebuffer(width, height int) *Framebuffer {
	return &Framebuffer{
		Width:   width,
		Height:  height,
		Color:   make([]RGB, width*height),
		Stencil: make([]uint8, width*height),
	}
}

func (f *Framebuffer) index(x, y int) int { return y*f.Width + x }

func (f *Framebuffer) clone() *Framebuffer {
	other := NewFramebuffer(f.Width, f.Height)
	copy(other.Color, f.Color)
	copy(other.Stencil, f.Stencil)
	return other
}

func quantize(c RGB) RGB {
	return RGB{math.Round(c.R*255) / 255, math.Round(c.G*255) / 255, math.Round(c.B*255) / 255}
}
