package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	size := flag.Int("size", 256, "图像边长（像素）")
	out := flag.String("out", "out", "输出目录")
	px := flag.String("px", "", "查询像素，格式 x,y：打印层号与各层贡献")
	flag.Parse()

	cam := NewCamera(*size, *size)
	vols := makeScene()

	// 1. 正确合成：多体积采样排序 + 共享积分
	correct, traces := renderShared(cam, vols)
	must(savePNG(*out, "composite_correct.png", correct))

	// 2. 单独体积
	names := []string{"volume_A.png", "volume_B.png", "volume_C.png"}
	for i := range vols {
		must(savePNG(*out, names[i], renderSingle(cam, vols, i)))
	}

	// 3. 错误顺序对照 + 差异图
	wrong := renderWrongOrder(cam, vols)
	must(savePNG(*out, "composite_wrong_order.png", wrong))
	must(savePNG(*out, "order_diff_x4.png", diffFrame(correct, wrong, 4)))

	// 4. 朴素相加（能量重复计数对照）
	naive := renderNaiveAdd(cam, vols)
	must(savePNG(*out, "naive_add.png", naive))

	// 5. 层 ID 着色图
	must(savePNG(*out, "layers.png", renderLayerMap(cam, traces)))

	reportEnergy(correct, naive)
	reportBoundaries(cam, traces)
	reportLayerStats(cam, traces)

	if *px != "" {
		var x, y int
		if _, err := fmt.Sscanf(*px, "%d,%d", &x, &y); err != nil {
			fmt.Fprintln(os.Stderr, "px 格式应为 x,y:", err)
			os.Exit(2)
		}
		queryPixel(cam, vols, traces, x, y)
	}
	fmt.Println("输出目录:", *out)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "写图失败:", err)
		os.Exit(1)
	}
}
