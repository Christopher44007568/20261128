package main

import (
	"math"
)

const tMax = 30.0

var bgColor = V(0.03, 0.03, 0.045)

// Camera 是位于 (0,0,-dist) 看向 +Z 的针孔相机。
type Camera struct {
	W, H   int
	Dist   float64
	FovTan float64 // tan(fov/2)
}

func NewCamera(w, h int) Camera {
	return Camera{W: w, H: h, Dist: 6.0, FovTan: math.Tan(24 * math.Pi / 180)}
}

// Ray 返回穿过像素 (px,py) 中心的射线原点与方向。
func (c Camera) Ray(px, py int) (ro, rd Vec3) {
	aspect := float64(c.W) / float64(c.H)
	u := (2*(float64(px)+0.5)/float64(c.W) - 1) * aspect * c.FovTan
	v := (1 - 2*(float64(py)+0.5)/float64(c.H)) * c.FovTan
	ro = V(0, 0, -c.Dist)
	rd = V(u, v, 1).Norm()
	return ro, rd
}

// TraceResult 保存一条射线的共享积分结果。
type TraceResult struct {
	Color        Vec3      // 含背景的最终颜色
	Alpha        float64   // 体积总不透明度
	LayerWeights []float64 // 每层对像素的能量贡献权重
}

// traceShared 共享积分：沿排序后的段一次性积分所有活跃体积。
// 每段内 sigma 为各体积密度之和，发射为颜色按密度加权之和，
// 透过率 T 单调消耗，因此重叠区透明颜色不会重复计能量。
func traceShared(ro, rd Vec3, vols []Volume) TraceResult {
	segs := buildSegments(ro, rd, vols, tMax)
	res := TraceResult{LayerWeights: make([]float64, len(vols))}
	T := 1.0
	var acc Vec3
	for _, s := range segs {
		dt := s.T1 - s.T0
		if dt <= 0 {
			continue
		}
		var sigma float64
		var emit Vec3
		for _, l := range s.Active {
			v := vols[l]
			sigma += v.Density
			emit = emit.Add(v.Color.Mul(v.Density))
		}
		if sigma <= 0 {
			continue
		}
		a := 1 - math.Exp(-sigma*dt)
		segCol := emit.Mul(a / sigma)
		acc = acc.Add(segCol.Mul(T))
		for _, l := range s.Active {
			res.LayerWeights[l] += T * a * vols[l].Density / sigma
		}
		T *= 1 - a
		if T < 1e-4 {
			break
		}
	}
	res.Alpha = 1 - T
	res.Color = acc.Add(bgColor.Mul(T))
	return res
}

// Frame 是一幅浮点渲染结果。
type Frame struct {
	W, H  int
	Pix   []Vec3
	Alpha []float64
}

func NewFrame(w, h int) *Frame {
	return &Frame{W: w, H: h, Pix: make([]Vec3, w*h), Alpha: make([]float64, w*h)}
}

// renderShared 用共享积分渲染整个场景（正确的前后关系）。
func renderShared(cam Camera, vols []Volume) (*Frame, []TraceResult) {
	f := NewFrame(cam.W, cam.H)
	traces := make([]TraceResult, cam.W*cam.H)
	for y := 0; y < cam.H; y++ {
		for x := 0; x < cam.W; x++ {
			ro, rd := cam.Ray(x, y)
			tr := traceShared(ro, rd, vols)
			i := y*cam.W + x
			f.Pix[i] = tr.Color
			f.Alpha[i] = tr.Alpha
			traces[i] = tr
		}
	}
	return f, traces
}

// renderSingle 单独渲染某一个体积（背景透明）。
func renderSingle(cam Camera, vols []Volume, layer int) *Frame {
	f := NewFrame(cam.W, cam.H)
	one := []Volume{vols[layer]}
	for y := 0; y < cam.H; y++ {
		for x := 0; x < cam.W; x++ {
			ro, rd := cam.Ray(x, y)
			tr := traceShared(ro, rd, one)
			i := y*cam.W + x
			f.Pix[i] = tr.Color.Sub(bgColor.Mul(1 - tr.Alpha)) // 去掉背景
			f.Alpha[i] = tr.Alpha
		}
	}
	return f
}
