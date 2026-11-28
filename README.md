# 20261128

Repository initialized for 20261128.

# CSM 软件级联阴影（纯 Go 标准库）

用 Go 标准库从零实现的三级级联阴影贴图（Cascaded Shadow Maps, CSM）软件渲染器，
不依赖任何图形 SDK / GPU API。场景针对“低角度太阳 + 长墙”这一最容易出现边缘抖动
（shimmer / swimming）的工况构造。

## 运行

```bash
go run .
go test ./...
```

产物全部写入 `artifacts/`：

- `shadow_cascade1..3.png`：近 / 中 / 远三张阴影图（深度灰度，遮挡体为暗、空白为亮）。
- `cascade_comparison.png`：2×2 跨级对比图，见下。
- `stability_motion.gif`：相机横向平移时，稳定化（左）与朴素光锥（右）的并排动画。
- `metrics.txt`：切分距离、texel 密度、PCF 半径、接缝不连续度、稳定化偏差等量化指标。

## 四宫格对比图

1. 左上：最终融合着色帧。
2. 右上：级联覆盖染色（蓝=近、绿=中、橙=远），直观显示视锥切分。
3. 左下：关闭跨级融合的硬切参照，边界处软度会突然变化（可见圆形硬斑）。
4. 右下：同一相机位姿下，texel 对齐稳定化与朴素光锥的阴影差异，粉红像素即抖动边缘。

## 核心技术点与对应代码

- 视锥切分 `practicalSplit`（`cascade.go`）：均匀切分与对数切分按 `lambda` 混合，
  近级联获得更高有效分辨率；每级用子视锥 8 角点构建。
- 光空间稳定化（`cascade.go`）：
  - 用子视锥包围球确定**固定尺寸**的正方形正交范围，相机旋转时尺寸不变，杜绝旋转游动。
  - 光空间中心按 texel 网格 `round(center/texel)*texel` 吸附，平移时阴影只按整
    texel 跳变，消除亚 texel 抖动；`stabilized=false` 保留朴素路径用于对比。
- 级联融合（`render.go` 的 `blendedShadow`）：在每级末尾 18% 的重叠带内，对相邻两级
  阴影做 smoothstep 混合，并且 **PCF 世界半径也随权重插值**，因此边界不会从硬边突然
  变软。
- texel 密度随距离变化：每级正交范围独立拟合，`TexelWorld` 逐级增大（本场景近/远
  约 5.6× 密度差），指标见 `metrics.txt`。
- 软件光栅化（`raster.go`）：NDC 六面裁剪、重心插值、slope-scaled 深度偏置；
  空深度用越界哨兵 `farDepth=2` 表示，永不误遮挡。
- 接收体法线偏移 + 旋转 Poisson 圆盘 PCF（`render.go`）：抑制低太阳角的 shadow acne，
  kernel 按像素哈希旋转，避免规则采样形成沿光照方向的条纹。
- 地面只作接收体、不写入阴影深度（`casterTriangles`），从根上消除大面积共面自阴影。

## 代码结构

- `mat3d.go`：向量 / 列主序矩阵、`lookAt`、透视与正交投影、视锥角点。
- `scene.go`：场景三角网格（地面、长墙、若干箱体）、相机与太阳方向。
- `cascade.go`：切分方案、光基坐标、光空间拟合与 texel 吸附稳定化。
- `raster.go`：阴影图光栅化、裁剪、深度偏置与哨兵空深度。
- `render.go`：主相机射线光栅化、级联选择、Poisson PCF 与跨级融合。
- `framebuffer.go` / `visualize.go` / `compose.go`：帧缓冲、PNG 编码与拼图。
- `main.go`：完整流水线、指标统计与稳定化对比 GIF。
- `csm_test.go`：切分单调性、光基正交性、投影往返、texel 网格吸附等单元测试。

全部仅使用标准库（`image`、`image/png`、`image/gif`、`math` 等）。
