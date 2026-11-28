# roadgen — 山路中心线建模与渲染

沿样条中心线生成带超高（superelevation）的实体道路，并渲染横断面与纹理距离图。
纯 Go 标准库实现，不安装任何第三方组件。

## 运行

```bash
go run ./cmd/roadgen artifacts
go test ./...
```

程序会在输出目录生成两条路线的产物：

- `*_road.obj`：道路实体（顶面、两侧墙、底板，开放路线含端面盖），带顶点/UV/法线
- `*_distance.png`：俯视有符号距离图（路面内为正、路外为负，含等高线、路缘与中心线）
- `*_uv_distance.png`：沿 UV 展开的横向距离条带纹理
- `*_section.svg`：指定桩号的横断面（可见路拱、路肩横坡、超高倾斜与板厚）
- `*_plan.svg`：平面路线图（中心线 + 两侧路缘）

`switchback` 为含两个发卡弯的开放山路，`loop` 为闭合环线。

## 实现要点

- **样条采样**（`internal/road/spline.go`）：向心 Catmull-Rom（α=0.5）避免急弯尖点与
  自交；端点用零切向 phantom 点，曲线严格通过首尾控制点；再按弧长均匀重采样。
- **平行标架**（`internal/road/frame.go`）：旋转最小化的平行输运（shortest-rotation +
  Gram-Schmidt），逐站保持正交右手系；闭合环检测整圈残余扭转并线性均摊，末站强制
  与首站一致，保证接缝无缝。
- **超高插值**（`internal/road/superelevation.go`）：由曲率映射目标横坡，方向指向弯道
  内侧；回转率（slew）限制实现 runout 过渡，支持关键帧 smoothstep 插值；开放路线两端
  归平，闭合路线双向扫描并钉住接缝得到周期结果。
- **路肩三角化**（`internal/road/crosssection.go`）：横断面整体绕切线旋转，车道与路肩
  作为刚体一起倾斜，不会分离或翻面；相邻桩号成四边形再拆两个三角形，含侧墙、底板与
  端面，输出水密实体。
- **距离图**（`internal/road/distance.go`、`png.go`）：足迹多边形栅格化后用
  Felzenszwalb 抛物线包络做精确二维欧氏距离变换，分别求路内/路外距离得到有符号场。

## 正确性保障

`internal/road/*_test.go` 覆盖：标架正交与右手系、急弯顶面无翻面三角形、闭合环桩号/
标架/超高周期无缝、圆周上外缘高于内缘（超高方向）、开放端归平、样条通过端点、
回转率约束、网格索引与水密边、距离场符号与零边界、OBJ 结构完整性。
