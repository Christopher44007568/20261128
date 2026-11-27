package main

import "math"

// fimg 是 HDR 浮点帧缓冲，RGB 交错存储，值可远大于 1。
type fimg struct {
	px []float64
}

func newFimg() *fimg { return &fimg{px: make([]float64, W*H*3)} }

func (f *fimg) add(x, y int, r, g, b float64) {
	if x < 0 || x >= W || y < 0 || y >= H {
		return
	}
	i := (y*W + x) * 3
	f.px[i+0] += r
	f.px[i+1] += g
	f.px[i+2] += b
}

// set 覆盖写入（用于不透明遮挡物盖住其后方的内容）
func (f *fimg) set(x, y int, r, g, b float64) {
	if x < 0 || x >= W || y < 0 || y >= H {
		return
	}
	i := (y*W + x) * 3
	f.px[i+0] = r
	f.px[i+1] = g
	f.px[i+2] = b
}

const (
	pillarX0 = 300.0 // 柱子左缘（含）
	pillarX1 = 340.0 // 柱子右缘（不含）
	lightY   = 180.0
	lightR   = 7.0 // 灯盘半径（像素）
	lightI   = 12.0 // 灯心 HDR 强度
)

// renderScene 生成 HDR 场景与遮挡掩码。
// occ[y*W+x] == true 表示该像素属于柱体（位于灯与镜头之间的不透明遮挡物）。
// 灯盘被柱体覆盖的部分直接不写入画面——光源能量随可见面积连续变化，
// 因此灯移出画面或移入柱后时，streak 会自然连续淡出而不是突变。
func renderScene(lightX float64) (*fimg, []bool) {
	img := newFimg()
	occ := make([]bool, W*H)

	// 暗部背景：极暗的蓝灰渐变 + 稀疏暗星点，用于验证暗部不会被整片染色。
	for y := 0; y < H; y++ {
		base := 0.006 + 0.010*float64(y)/float64(H)
		for x := 0; x < W; x++ {
			img.add(x, y, base*0.75, base*0.9, base*1.25)
		}
	}
	for i := 0; i < 60; i++ {
		sx := (i*197 + 31) % W
		sy := (i*109 + 17) % H
		b := 0.04 + 0.05*float64((i*7)%3)
		img.add(sx, sy, b, b, b*1.1)
	}

	// 灯盘：暖白色 HDR 小光盘，边缘平滑衰减。
	for dy := -lightR; dy <= lightR; dy++ {
		for dx := -lightR; dx <= lightR; dx++ {
			d := math.Hypot(dx, dy)
			if d > lightR {
				continue
			}
			t := 1 - d/lightR
			v := lightI * t * t
			img.add(int(lightX+dx), int(lightY+dy), v*1.0, v*0.88, v*0.70)
		}
	}

	// 柱子：深度更近，覆盖写入，把后方灯盘被挡住的部分真正抹掉。
	for x := int(pillarX0); x < int(pillarX1); x++ {
		for y := 0; y < H; y++ {
			occ[y*W+x] = true
			img.set(x, y, 0.010, 0.011, 0.013)
		}
	}
	// 朝灯一侧的微弱轮廓光，随距离和高度快速衰减
	rim := pillarX0
	if lightX > (pillarX0+pillarX1)/2 {
		rim = pillarX1 - 1
	}
	dist := math.Abs(lightX - rim)
	rimV := 0.30 / (0.05*dist*dist + 1)
	for y := 0; y < H; y++ {
		dy := math.Abs(float64(y) - lightY) / 18.0
		fall := 1.0 / (1.0 + dy*dy)
		img.add(int(rim), y, rimV*fall*0.9, rimV*fall*0.85, rimV*fall*0.8)
	}

	return img, occ
}
