# 深度与高光驱动的镜头光晕（纯 Go，无图形 SDK）

一个不依赖任何图形 API / 第三方库的软件渲染器。镜头光晕不是固定贴图，而是
每帧由当前画面的 HDR 亮度缓冲和深度缓冲实时计算，并随柱体遮挡连续渐隐。

## 运行

```bash
go run ./cmd/lensflare            # 默认 25 帧、480x270
go run ./cmd/lensflare -frames 40 -width 640 -height 360 -out run2
go test ./...
```

产物（位于 `out/`）：

- `frames/frame_xxx.png`：柱体从灯前横穿的连续帧
- `contact_sheet.png`：全部帧的拼图，便于观察渐隐过程
- `metrics.csv`：每帧灯的屏幕坐标、阈值强度 `intensity` 与遮挡可见度 `visibility`

## 实现要点

### 1. 高光阈值检测（不是贴图层）
`internal/render/flare.go` 的 `detectLight` 扫描整个 HDR 颜色缓冲，只统计亮度
超过 `FlareConfig.Threshold`（线性亮度 1.5）的像素，并取灯球的几何屏幕投影作为
采样锚点；完全遮挡、没有像素过阈值时强度归零。阈值、采样半径、鬼影能量均可配置。

### 2. 鬼影沿光轴排列
`composite.go` 以画面中心为对称点求出灯的镜像点，所有鬼影按参数 `T` 插值分布在
“灯 → 中心 → 镜像点”这条轴线上，各自带半径、能量与色偏。灯移动时整条光轴随之
移动，不存在写死的屏幕位置。

### 3. 深度遮挡衰减
渲染阶段对每个像素写入光线参数 `t` 作为线性深度（`Frame.Depth`）。`measureVisibility`
在灯投影盘内做圆形采样，当某采样点的场景深度比灯球前表面更近时判定为被遮挡，
并用 `Smoothstep` 把轮廓处的部分覆盖映射成柔和过渡；随后做非对称时间平滑——
遮挡时快速收敛、重现时缓慢淡入，因此柱体经过时光晕是渐隐而不是突然截断。

### 4. 强光不洗白墙面
场景在线性 HDR 下计算（灯的发光值约 12），光照带二次距离衰减；输出前统一经过
Narkowicz ACES filmic 色调映射再转 sRGB（`tone.go`）。普通墙面的中等反照率被压在
中间调，只有灯和叠加了光晕能量的局部区域接近高亮。

## 代码结构

- `internal/vec`：三维向量、亮度、smoothstep 等数学
- `internal/scene`：球 / 有限圆柱 / AABB 光线求交、场景与 Lambert 着色、阴影
- `internal/render`：针孔相机、HDR+深度帧缓冲、光晕检测与合成、色调映射
- `cmd/lensflare`：动画主循环、PNG / CSV / 拼图输出（仅标准库 `image/png`）
