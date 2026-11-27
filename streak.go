package main

import "math"

const (
	streakLen  = 110.0 // 条纹特征长度（像素），指数衰减
	streakGain = 1.2   // 整体强度
	emitThresh = 1.0   // 发射阈值：只有 HDR 高亮像素才产生条纹
)

// 变形宽银幕条纹的经典蓝色调
var streakTint = [3]float64{0.20, 0.45, 1.00}

// applyStreak 在 HDR 场景上叠加方向性（纯水平）蓝色条纹。
//
// 要点：
//  1. 方向性：只沿水平方向扩散，竖直方向不扩散，形成 anamorphic 拉丝。
//  2. 深度遮挡：用每行遮挡掩码的前缀和 O(1) 判定源点与目标点之间
//     是否有柱体；被挡住则贡献为零，条纹不会穿透柱子，也不会落在柱面上。
//  3. 能量衰减：权重 exp(-d/streakLen)，并以 1/(2*streakLen) 归一化，
//     总能量近似守恒，离灯越远越暗。
//  4. 阈值发射：只有亮度超过 emitThresh 的像素发光，普通暗部不发射、
//     条纹只做加法叠加，因此暗部不会被整片染色。
//  5. 连续淡出：发射能量来自画面内实际可见的灯盘像素，灯移出画面或
//     移入柱后时可见面积连续减小，条纹随之连续淡出。
func applyStreak(src *fimg, occ []bool) *fimg {
	out := newFimg()
	copy(out.px, src.px)

	norm := streakGain / (2 * streakLen)

	for y := 0; y < H; y++ {
		// 收集本行的发射点（HDR 高亮像素）
		var emitters []int
		for x := 0; x < W; x++ {
			i := (y*W + x) * 3
			lum := 0.2126*src.px[i] + 0.7152*src.px[i+1] + 0.0722*src.px[i+2]
			if lum > emitThresh {
				emitters = append(emitters, x)
			}
		}
		if len(emitters) == 0 {
			continue
		}

		// 本行遮挡前缀和：区间 (a,b) 内遮挡数 = pre[b] - pre[a+1]
		pre := make([]int, W+1)
		for x := 0; x < W; x++ {
			pre[x+1] = pre[x]
			if occ[y*W+x] {
				pre[x+1]++
			}
		}

		for x := 0; x < W; x++ {
			if occ[y*W+x] {
				continue // 柱面在前，条纹不落在柱体上
			}
			var acc [3]float64
			for _, sx := range emitters {
				a, b := sx, x
				if a > b {
					a, b = b, a
				}
				if pre[b]-pre[a+1] > 0 {
					continue // 源与目标之间有柱体：光线被截断
				}
				d := math.Abs(float64(x - sx))
				w := math.Exp(-d/streakLen) * norm
				i := (y*W + sx) * 3
				acc[0] += src.px[i] * w
				acc[1] += src.px[i+1] * w
				acc[2] += src.px[i+2] * w
			}
			o := (y*W + x) * 3
			out.px[o+0] += acc[0] * streakTint[0]
			out.px[o+1] += acc[1] * streakTint[1]
			out.px[o+2] += acc[2] * streakTint[2]
		}
	}
	return out
}
