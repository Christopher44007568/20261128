package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

const htmlTemplate = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Draw Call 优化质量报告</title>
<style>
:root { color-scheme: dark; --bg:#0b1020; --panel:#141b2d; --line:#26324a; --text:#e6edf7; --muted:#8fa1bd; --ok:#38d996; --bad:#ff6b6b; --accent:#61c8ff; }
* { box-sizing:border-box; }
body { margin:0; padding:28px; background:var(--bg); color:var(--text); font:14px/1.55 ui-sans-serif,system-ui,"Segoe UI",sans-serif; }
main { max-width:1280px; margin:0 auto; }
h1 { margin:0 0 4px; font-size:25px; }
h2 { margin:0 0 14px; font-size:17px; }
p { margin:0; color:var(--muted); }
.banner { display:flex; gap:16px; align-items:center; padding:17px 20px; margin:20px 0; border:1px solid var(--line); border-radius:14px; background:var(--panel); }
.banner.ok { border-color:#1c7355; background:#0e2a23; }
.banner.bad { border-color:#7d3030; background:#2b1417; }
.status { font-size:21px; font-weight:750; white-space:nowrap; }
.banner.ok .status { color:var(--ok); }
.banner.bad .status { color:var(--bad); }
.reasons { margin:8px 0 0; padding-left:18px; color:#ffb3b3; }
.kpis { display:grid; grid-template-columns:repeat(auto-fit,minmax(155px,1fr)); gap:12px; margin:14px 0 24px; }
.kpi { padding:14px 16px; border:1px solid var(--line); border-radius:12px; background:var(--panel); }
.kpi .label { color:var(--muted); font-size:12px; letter-spacing:.04em; text-transform:uppercase; }
.kpi .value { margin-top:3px; font-size:25px; font-weight:720; }
.kpi .sub { color:var(--muted); font-size:12px; }
.panel { margin:18px 0; padding:18px; border:1px solid var(--line); border-radius:14px; background:var(--panel); }
.images { display:grid; grid-template-columns:repeat(auto-fit,minmax(300px,1fr)); gap:14px; }
figure { margin:0; padding:10px; border:1px solid var(--line); border-radius:10px; background:#0a0f1c; }
figure img { display:block; width:100%; height:auto; border-radius:6px; }
figcaption { padding-top:8px; color:var(--muted); font-size:12px; }
table { width:100%; border-collapse:collapse; font-variant-numeric:tabular-nums; }
th,td { padding:8px 9px; border-bottom:1px solid var(--line); text-align:right; }
th { color:var(--muted); font-weight:600; font-size:11px; letter-spacing:.04em; text-transform:uppercase; }
td:first-child, th:first-child, td.material, th.material { text-align:left; }
.swatch { display:inline-block; width:11px; height:11px; margin-right:7px; border-radius:3px; vertical-align:-1px; }
code { color:var(--accent); }
.note { margin-top:15px; padding:12px 14px; border-left:3px solid var(--accent); background:#101d31; color:#bbcee8; border-radius:4px; }
</style>
</head>
<body><main>
<h1>Draw Call 优化质量报告</h1>
<p>生成时间：{{.GeneratedAt}} ｜ 场景 {{.Scene.Width}}×{{.Scene.Height}} ｜ 实例 {{.Scene.Instances}} ｜ 材质 {{.Scene.Materials}} ｜ 三角形 {{.Scene.Triangles}}</p>

<div class="banner {{if .Optimization.Accepted}}ok{{else}}bad{{end}}">
  <div class="status">{{if .Optimization.Accepted}}✓ 优化成功{{else}}✗ 优化被拒绝{{end}}</div>
  <div>
    <p>Draw Call {{.Optimization.DrawCallsBefore}} → {{.Optimization.DrawCallsAfter}}（下降 {{printf "%.1f" .Optimization.DrawCallReductionPct}}%），差异像素 {{.Optimization.Quality.ChangedPixels}}，MAE {{printf "%.4f" .Optimization.Quality.MeanAbsError}}</p>
    {{if .Optimization.Reasons}}<ul class="reasons">{{range .Optimization.Reasons}}<li>{{.}}</li>{{end}}</ul>{{end}}
  </div>
</div>

<div class="kpis">
  <div class="kpi"><div class="label">Draw Calls</div><div class="value">{{.After.DrawCalls}}</div><div class="sub">优化前 {{.Before.DrawCalls}}</div></div>
  <div class="kpi"><div class="label">提交三角形</div><div class="value">{{.After.TrianglesSubmitted}}</div><div class="sub">光栅化 {{.After.TrianglesRasterized}}</div></div>
  <div class="kpi"><div class="label">覆盖像素</div><div class="value">{{.After.CoveredPixels}}</div><div class="sub">{{printf "%.2f" (percent .After.CoverageRatio)}}%</div></div>
  <div class="kpi"><div class="label">平均 Overdraw</div><div class="value">{{printf "%.3f" .After.Overdraw}}</div><div class="sub">峰值 {{.After.MaxOverdraw}}</div></div>
  <div class="kpi"><div class="label">擦边对象保留</div><div class="value">{{len .Culling.EdgeObjectsKept}}</div><div class="sub">严格裁剪会误删 {{.Culling.StrictCullDropped}}</div></div>
  <div class="kpi"><div class="label">危险合批 MAE</div><div class="value">{{if .Optimization.UnsafeQuality}}{{printf "%.3f" .Optimization.UnsafeQuality.MeanAbsError}}{{else}}-{{end}}</div><div class="sub">全局重排对照组</div></div>
</div>

<section class="panel">
  <h2>渲染前后、差异图与批次色块</h2>
  <div class="images">
    <figure><img src="{{.Images.Before}}" alt="优化前"><figcaption>优化前：每实例一个 Draw Call</figcaption></figure>
    <figure><img src="{{.Images.After}}" alt="优化后"><figcaption>优化后：相邻同材质合批，Z 缓冲不变</figcaption></figure>
    <figure><img src="{{.Images.Diff}}" alt="差异图"><figcaption>差异图（4× 放大；全黑表示逐像素一致）</figcaption></figure>
    <figure><img src="{{.Images.Blocks}}" alt="批次色块"><figcaption>批次色块：颜色 = 批次材质</figcaption></figure>
  </div>
</section>

<section class="panel">
  <h2>危险合批对照（仅用于证明门禁有效）</h2>
  <div class="images">
    <figure><img src="{{.Images.Unsafe}}" alt="危险合批"><figcaption>按材质全局重排并关闭深度测试后的画面</figcaption></figure>
    <figure><img src="{{.Images.UnsafeDiff}}" alt="危险合批差异"><figcaption>差异图（4× 放大）：破坏遮挡/材质顺序即被捕获</figcaption></figure>
  </div>
  <p class="note">安全合批只合并提交序列中相邻且同材质的实例，保留相对顺序与深度测试；危险路径把同材质实例全局搬到一起并绕过深度测试，Draw Call 更少但会改变画面。</p>
</section>

<section class="panel">
  <h2>批次明细</h2>
  <table>
    <thead><tr><th>#</th><th class="material">材质</th><th>实例数</th><th>三角形</th><th>实例 ID</th></tr></thead>
    <tbody>
    {{range .Batches}}
      <tr>
        <td>{{.Index}}</td>
        <td class="material"><span class="swatch" style="background:{{swatch .Material}}"></span>材质 {{.Material}}</td>
        <td>{{len .Instances}}</td><td>{{.Triangles}}</td>
        <td>{{joinIDs .Instances}}</td>
      </tr>
    {{end}}
    </tbody>
  </table>
</section>

<section class="panel">
  <h2>视锥压缩与擦边对象</h2>
  <p>输入 {{.Culling.InputCount}} 个实例；保守（闭区间）裁剪保留 {{.Culling.KeptCount}}、剔除 {{.Culling.CulledCount}}（ID：{{joinIDs .Culling.CulledIDs}}）。</p>
  <p>擦边对象 ID：{{joinIDs .Culling.EdgeObjectsKept}}；若采用严格开区间裁剪，会错误丢弃 {{.Culling.StrictCullDropped}} 个对象。</p>
</section>
</main></body></html>`

type htmlData struct {
	Report
	Images map[string]string
}

func writeHTML(path string, report Report) error {
	tmpl, err := template.New("report").Funcs(template.FuncMap{
		"percent": func(v float64) float64 { return v * 100 },
		"swatch": func(material int) string {
			c := BatchColor(material)
			return fmt.Sprintf("rgb(%d,%d,%d)", c[0], c[1], c[2])
		},
		"joinIDs": func(ids []int) string {
			if len(ids) == 0 {
				return "无"
			}
			out := ""
			for i, id := range ids {
				if i > 0 {
					out += ", "
				}
				out += fmt.Sprintf("%d", id)
			}
			return out
		},
	}).Parse(htmlTemplate)
	if err != nil {
		return err
	}

	names := map[string]string{
		"Before": "before.png", "After": "after.png", "Diff": "diff.png",
		"Blocks": "batch_blocks.png", "Unsafe": "unsafe_after.png",
		"UnsafeDiff": "unsafe_diff.png",
	}
	images := map[string]string{}
	for key, name := range names {
		raw, err := os.ReadFile(filepath.Join(filepath.Dir(path), name))
		if err != nil {
			return err
		}
		images[key] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return tmpl.Execute(file, htmlData{Report: report, Images: images})
}
