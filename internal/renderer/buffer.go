package renderer

import "taa/internal/mathutil"

type Buffer struct {
	Width     int
	Height    int
	Color     []mathutil.Vec3
	Normal    []mathutil.Vec3
	Depth     []float32
	PrevDepth []float32
	Motion    []mathutil.Vec2
	ObjectID  []int32
}

func NewBuffer(width, height int) Buffer {
	n := width * height
	return Buffer{
		Width:     width,
		Height:    height,
		Color:     make([]mathutil.Vec3, n),
		Normal:    make([]mathutil.Vec3, n),
		Depth:     make([]float32, n),
		PrevDepth: make([]float32, n),
		Motion:    make([]mathutil.Vec2, n),
		ObjectID:  make([]int32, n),
	}
}

func (b Buffer) Index(x, y int) int {
	return y*b.Width + x
}

func (b Buffer) Clone() Buffer {
	out := NewBuffer(b.Width, b.Height)
	copy(out.Color, b.Color)
	copy(out.Normal, b.Normal)
	copy(out.Depth, b.Depth)
	copy(out.PrevDepth, b.PrevDepth)
	copy(out.Motion, b.Motion)
	copy(out.ObjectID, b.ObjectID)
	return out
}
