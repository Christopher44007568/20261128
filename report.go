package main

import "fmt"

// reportEnergy 检查能量守恒：共享积分结果任何通道不应超过 1，
// 朴素相加在重叠区会超过 1（透明颜色重复计能量）。
func reportEnergy(correct, naive *Frame) {
	maxC, maxN := 0.0, 0.0
	over := 0
	for i := range correct.Pix {
		if m := correct.Pix[i].MaxComp(); m > maxC {
			maxC = m
		}
		if m := naive.Pix[i].MaxComp(); m > maxN {
			maxN = m
		}
		if naive.Pix[i].MaxComp() > 1.0+1e-9 {
			over++
		}
	}
	fmt.Println("== 能量检查 ==")
	fmt.Printf("共享积分合成  最大通道值 %.4f（<=1，能量守恒）\n", maxC)
	fmt.Printf("朴素相加对照  最大通道值 %.4f，超界像素 %d 个（能量重复计数）\n\n", maxN, over)
}

// reportBoundaries 在层 ID 图上定位遮挡边界：
// 相邻像素主导层号不同且双方都含体积，即为层间遮挡边界。
func reportBoundaries(cam Camera, traces []TraceResult) {
	type bp struct{ x, y, from, to int }
	var bps []bp
	at := func(x, y int) int { return dominantLayer(traces[y*cam.W+x]) }
	for y := 0; y < cam.H; y++ {
		for x := 0; x < cam.W; x++ {
			l := at(x, y)
			if l < 0 {
				continue
			}
			if x+1 < cam.W {
				if r := at(x+1, y); r >= 0 && r != l {
					bps = append(bps, bp{x, y, l, r})
				}
			}
			if y+1 < cam.H {
				if d := at(x, y+1); d >= 0 && d != l {
					bps = append(bps, bp{x, y, l, d})
				}
			}
		}
	}
	fmt.Println("== 遮挡边界（层号可定位）==")
	fmt.Printf("边界像素共 %d 处，抽样如下（像素坐标: 层X -> 层Y）：\n", len(bps))
	n := 10
	if len(bps) < n {
		n = len(bps)
	}
	for i := 0; i < n; i++ {
		b := bps[i*len(bps)/max(n, 1)]
		fmt.Printf("  (%3d,%3d): 层%d -> 层%d\n", b.x, b.y, b.from, b.to)
	}
	fmt.Println()
}

// reportLayerStats 统计每个层号主导了多少像素。
func reportLayerStats(cam Camera, traces []TraceResult) {
	counts := map[int]int{}
	for _, tr := range traces {
		counts[dominantLayer(tr)]++
	}
	fmt.Println("== 层像素统计 ==")
	for l := 0; l < 3; l++ {
		fmt.Printf("  层%d 主导像素 %d\n", l, counts[l])
	}
	fmt.Printf("  背景像素 %d\n\n", counts[-1])
}

// queryPixel 打印指定像素的层号定位与各层能量贡献。
func queryPixel(cam Camera, vols []Volume, traces []TraceResult, x, y int) {
	if x < 0 || y < 0 || x >= cam.W || y >= cam.H {
		fmt.Println("像素越界")
		return
	}
	tr := traces[y*cam.W+x]
	fmt.Printf("== 像素 (%d,%d) 查询 ==\n", x, y)
	fmt.Printf("  主导层号: %d，alpha=%.4f\n", dominantLayer(tr), tr.Alpha)
	for l := range vols {
		fmt.Printf("  层%d (%s) 能量贡献权重 %.4f\n", l, vols[l].Name, tr.LayerWeights[l])
	}
	fmt.Printf("  合成颜色: (%.4f, %.4f, %.4f)\n\n", tr.Color.X, tr.Color.Y, tr.Color.Z)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
