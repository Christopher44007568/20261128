package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	seed := flag.Int64("seed", 20261128, "随机种子，同种子结果可复现")
	floors := flag.Int("floors", 4, "楼层数")
	outDir := flag.String("out", "artifacts", "SVG 与报告输出目录")
	flag.Parse()

	b := assembleBuilding(*floors, *seed)
	issues := validate(b)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}
	outputs := []struct {
		name, content string
	}{
		{"front_elevation.svg", renderElevation(b.Front, b)},
		{"side_elevation.svg", renderElevation(b.Side, b)},
		{"node_details.svg", renderDetails(b)},
		{"assembly_report.txt", buildReport(b, issues)},
	}
	for _, o := range outputs {
		path := filepath.Join(*outDir, o.name)
		if err := os.WriteFile(path, []byte(o.content), 0o644); err != nil {
			fatal(err)
		}
		fmt.Printf("已生成 %s\n", path)
	}

	fmt.Printf("\n正面墙 %d 模块 / 侧面墙 %d 模块；过渡件 前 %d 侧 %d；校验问题 %d 条\n",
		len(b.Front.Modules), len(b.Side.Modules),
		len(b.Front.Transitions), len(b.Side.Transitions), len(issues))
	if len(issues) > 0 {
		os.Exit(1)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "错误:", err)
	os.Exit(2)
}
