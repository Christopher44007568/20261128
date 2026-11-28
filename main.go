package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("out", filepath.Join("artifacts", "output"), "report output directory")
	flag.Parse()

	results, err := RunPipeline(*out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pipeline failed: %v\n", err)
		os.Exit(1)
	}

	meshes, _, _ := BuildDemo()
	meshByName := make(map[string]Mesh, len(meshes))
	for _, mesh := range meshes {
		meshByName[mesh.Name] = mesh
	}
	report := newReport(results.Scene, results.BeforeStats, results.AfterStats,
		&results.UnsafeStats, results.Quality, &results.UnsafeQuality, results.Policy,
		results.Accepted, results.Reasons, results.Batches, meshByName, results.Culling)

	reportBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal report: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(*out, "report.json"), reportBytes, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write report: %v\n", err)
		os.Exit(1)
	}
	if err := writeHTML(filepath.Join(*out, "index.html"), report); err != nil {
		fmt.Fprintf(os.Stderr, "write html: %v\n", err)
		os.Exit(1)
	}

	printSummary(report)
	if !report.Optimization.Accepted {
		os.Exit(2)
	}
}

func printSummary(r Report) {
	fmt.Println("渲染优化质量报告")
	fmt.Printf("实例: %d (裁剪保留 %d, 剔除 %d)\n", r.Scene.Instances,
		r.Culling.KeptCount, r.Culling.CulledCount)
	fmt.Printf("Draw Call: %d -> %d (%.1f%% 下降)\n",
		r.Optimization.DrawCallsBefore, r.Optimization.DrawCallsAfter,
		r.Optimization.DrawCallReductionPct)
	fmt.Printf("三角形: 提交 %d, 光栅化 %d (前后一致)\n",
		r.Before.TrianglesSubmitted, r.Before.TrianglesRasterized)
	fmt.Printf("像素覆盖: %d (%.2f%%), overdraw %.3f, 峰值 %d\n",
		r.Before.CoveredPixels, r.Before.CoverageRatio*100,
		r.Before.Overdraw, r.Before.MaxOverdraw)
	fmt.Printf("质量门禁: 差异像素 %d, MAE %.4f\n",
		r.Optimization.Quality.ChangedPixels, r.Optimization.Quality.MeanAbsError)
	if r.Optimization.UnsafeQuality != nil {
		fmt.Printf("危险全局合批对照: 差异像素 %d, MAE %.4f (预期失败)\n",
			r.Optimization.UnsafeQuality.ChangedPixels,
			r.Optimization.UnsafeQuality.MeanAbsError)
	}
	if r.Optimization.Accepted {
		fmt.Println("结论: 优化成功，画面与遮挡关系保持不变")
	} else {
		fmt.Println("结论: 优化被拒绝")
		for _, reason := range r.Optimization.Reasons {
			fmt.Println(" -", reason)
		}
	}
}
