# 屏幕空间反射（SSR）回退范围可视化

纯 Go 实现（仅标准库，无图形 SDK、无第三方依赖）的软件 SSR 研究项目。
场景通过光线投射生成 G-Buffer，再在屏幕空间对反射光线做步进，
明确量化并可视化“物体出屏后回退到环境光”的范围。

## 需求对应

- 光线步进：视图空间固定步长行进，逐点投影回 G-Buffer，相邻步深度差
  （gap）符号变化判定表面穿越，再做 6 次二分细化（`internal/ssr/raymarch.go`）。
- 厚度判断：仅当穿越 gap 小于厚度阈值（默认 0.28 视图单位）才接受命中；
  gap 过大视为错误前景，拒绝并回退，掩码红色 + 黄色守卫点标记。
- 彩色置信度：边缘衰减 × 距离衰减 × 掠射角 × 厚度贴合 四分量相乘，
  蓝→红热力图展示（`ConfidenceView`）。
- 三类核心输出：反射图 `ssr_reflection.png`、回退掩码 `ssr_mask.png`、
  置信度图 `ssr_confidence.png`，另有带回退范围斜纹叠加的合成图。
- 相机动线序列：8 帧横移相机序列（`artifacts/seq/`）、GIF 动画与顶视动线图
  `camera_path.png`，每帧统计写入 `artifacts/summary.json`。
- 防错误前景吸附：薄前景板（SlabObjectID=7）与反射射线屏幕投影重叠，
  厚度守卫拒绝计数随相机靠近而上升，`TestThicknessGuardFires` 自动验证。
- 关闭屏反：`RenderOptions{EnableSSR:false}` 时反射项完全来自程序化环境
  `SampleEnvironment`，不读取任何屏幕空间数据；`ssr_compare.png` 上下对比。

## 目录结构

- `internal/ssr/vec.go` 向量数学
- `internal/ssr/camera.go` 针孔相机、视图/投影变换
- `internal/ssr/scene.go` 平面 / 球 / 轴对齐盒的光线求交
- `internal/ssr/gbuffer.go` G-Buffer（深度、视坐标、法线、反照率、材质 ID）
- `internal/ssr/environment.go` 程序化环境光与直接光照
- `internal/ssr/raymarch.go` 步进、厚度判断、回退原因、置信度
- `internal/ssr/render.go` 帧渲染、3x3 平滑、SSR 开/关合成
- `internal/ssr/visualize.go`、`annotate.go`、`diagram.go` 可视化与图注
- `cmd/ssr` 产物生成器与静态查看界面（输出到 `artifacts/`）

## 运行

```bash
go run ./cmd/ssr      # 生成全部 PNG / GIF / JSON / index.html
go test ./...         # 厚度守卫、出屏回退、SSR 关闭独立性、确定性测试
go vet ./...
```

浏览器打开 `artifacts/index.html`（或在 `artifacts/` 下
`python3 -m http.server 8000`）查看分页界面：主视图、四大视图、
SSR 开/关对比、相机序列、逐帧统计表与方法说明。

## 回退分类

| 原因 | 含义 | 掩码颜色 |
| --- | --- | --- |
| `FallbackNone` | SSR 命中被接受 | 青色 |
| `FallbackOffScreen` | 反射射线离开屏幕，回退环境光 | 橙色 |
| `FallbackThickness` | 厚度守卫拒绝（错误前景风险） | 红色 |
| `FallbackMaxSteps` | 步数预算耗尽 | 紫色 |
| `FallbackBehindCam` | 投影到相机背面 | 灰色 |
| `FallbackNonReflect` | 非反射像素 / 天空 | 深色 |
