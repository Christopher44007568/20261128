package render

import (
	"math"

	"occlusiondemo/internal/geom"
)

type Camera struct {
	Eye, Target, Up geom.Vec3
	FovY            float64
	Width, Height   int

	forward, right, camUp geom.Vec3
	focal, aspect         float64
}

func NewCamera(eye, target, up geom.Vec3, fovYDeg float64, width, height int) Camera {
	forward := target.Sub(eye).Normalize()
	right := up.Cross(forward).Normalize()
	camUp := forward.Cross(right).Normalize()
	return Camera{
		Eye: eye, Target: target, Up: up,
		FovY: fovYDeg, Width: width, Height: height,
		forward: forward, right: right, camUp: camUp,
		focal:  1 / math.Tan(fovYDeg*math.Pi/360),
		aspect: float64(width) / float64(height),
	}
}

type Projected struct {
	X, Y, Z float64
}

func (c Camera) Project(p geom.Vec3) (Projected, bool) {
	rel := p.Sub(c.Eye)
	z := rel.Dot(c.forward)
	if z <= 0.05 {
		return Projected{}, false
	}
	x := rel.Dot(c.right)
	y := rel.Dot(c.camUp)
	ndcX := (x / z) * c.focal / c.aspect
	ndcY := (y / z) * c.focal
	return Projected{
		X: (ndcX*0.5 + 0.5) * float64(c.Width),
		Y: (0.5 - ndcY*0.5) * float64(c.Height),
		Z: z,
	}, true
}

type ScreenBox struct {
	MinX, MinY int
	MaxX, MaxY int
	NearZ      float64
	FarZ       float64
}

func (b ScreenBox) Empty() bool {
	return b.MaxX < b.MinX || b.MaxY < b.MinY
}

func (b ScreenBox) Width() int {
	return b.MaxX - b.MinX + 1
}

func (b ScreenBox) Height() int {
	return b.MaxY - b.MinY + 1
}

func (c Camera) ProjectBox(box geom.Box) (ScreenBox, bool) {
	corners := box.Corners()
	var out ScreenBox
	out.MinX, out.MinY = c.Width, c.Height
	out.MaxX, out.MaxY = -1, -1
	out.NearZ = math.Inf(1)
	out.FarZ = 0
	valid := 0
	for _, corner := range corners {
		p, ok := c.Project(corner)
		if !ok {
			continue
		}
		valid++
		out.NearZ = math.Min(out.NearZ, p.Z)
		out.FarZ = math.Max(out.FarZ, p.Z)
		out.MinX = min(out.MinX, int(math.Floor(p.X)))
		out.MinY = min(out.MinY, int(math.Floor(p.Y)))
		out.MaxX = max(out.MaxX, int(math.Ceil(p.X)))
		out.MaxY = max(out.MaxY, int(math.Ceil(p.Y)))
	}
	if valid != len(corners) {
		return ScreenBox{}, false
	}
	out.MinX = max(out.MinX, 0)
	out.MinY = max(out.MinY, 0)
	out.MaxX = min(out.MaxX, c.Width-1)
	out.MaxY = min(out.MaxY, c.Height-1)
	if out.Empty() {
		return ScreenBox{}, false
	}
	return out, true
}
