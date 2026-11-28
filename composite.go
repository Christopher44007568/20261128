package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// renderWrongOrder 错误顺序对照：每个体积单独渲染后，
// 按固定层号顺序做 "over" 合成，无视真实深度，重叠区前后关系错乱。
func renderWrongOrder(cam Camera, vols []Volume) *Frame {
	singles := make([]*Frame, len(vols))
	for i := range vols {
		singles[i] = renderSingle(cam, vols, i)
	}
	out := NewFrame(cam.W, cam.H)
	for i := range out.Pix {
		c := bgColor
		// 层号从远到近假设为 2,1,0，直接 over，不看深度
		for l := len(vols) - 1; l >= 0; l-- {
			sc := singles[l].Pix[i]
			sa := singles[l].Alpha[i]
			c = sc.Add(c.Mul(1 - sa))
		}
		out.Pix[i] = c
		out.Alpha[i] = 1
	}
	return out
}

// renderNaiveAdd 朴素相加：重叠区颜色直接叠加，透明颜色重复计能量。
func renderNaiveAdd(cam Camera, vols []Volume) *Frame {
	out := NewFrame(cam.W, cam.H)
	for i := range out.Pix {
		out.Pix[i] = bgColor
	}
	for l := range vols {
		s := renderSingle(cam, vols, l)
		for i := range out.Pix {
			out.Pix[i] = out.Pix[i].Add(s.Pix[i])
		}
	}
	return out
}

// layerColors 给每个层号一个可区分的着色。
var layerColors = []Vec3{
	V(1.0, 0.55, 0.05),  // 层 0：橙
	V(0.05, 0.85, 0.90), // 层 1：青
	V(0.90, 0.20, 0.85), // 层 2：品红
}

// dominantLayer 返回像素的主导层号；无显著体积时返回 -1。
func dominantLayer(tr TraceResult) int {
	if tr.Alpha < 0.02 {
		return -1
	}
	best, bw := -1, 0.0
	for l, w := range tr.LayerWeights {
		if w > bw {
			bw, best = w, l
		}
	}
	return best
}

// renderLayerMap 生成层 ID 着色图：颜色 = 主导层号。
func renderLayerMap(cam Camera, traces []TraceResult) *Frame {
	f := NewFrame(cam.W, cam.H)
	for i, tr := range traces {
		l := dominantLayer(tr)
		if l < 0 {
			f.Pix[i] = V(0, 0, 0)
		} else {
			f.Pix[i] = layerColors[l%len(layerColors)]
		}
	}
	return f
}

// diffFrame 输出两帧差异（放大 gain 倍便于观察）。
func diffFrame(a, b *Frame, gain float64) *Frame {
	out := NewFrame(a.W, a.H)
	for i := range out.Pix {
		d := a.Pix[i].Sub(b.Pix[i])
		out.Pix[i] = V(math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z)).Mul(gain)
	}
	return out
}

// savePNG 把浮点帧写成 8 位 PNG（仅做 clamp，不做 gamma）。
func savePNG(dir, name string, f *Frame) error {
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			p := f.Pix[y*f.W+x]
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(clamp01(p.X)*255 + 0.5),
				G: uint8(clamp01(p.Y)*255 + 0.5),
				B: uint8(clamp01(p.Z)*255 + 0.5),
				A: 255,
			})
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	fp, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return err
	}
	defer fp.Close()
	return png.Encode(fp, img)
}
