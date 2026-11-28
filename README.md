# 亚像素边缘与 Q16.16 光栅化演示

这个 Go 程序复现并验证一个常见的渲染问题：亚像素坐标被不当地舍入到整数后，
物体边缘可能留下一条位置固定、始终偏亮的扫描线。

程序只使用 Go 标准库，不依赖图形库或第三方组件。

## 实现

- 浮点到定点：使用 Q16.16，`internal/fixed` 中的 `FromFloat` 按最近值舍入，
  并对非有限值和溢出做饱和处理。
- top-left 覆盖规则：左/上边界归当前像素，右/下边界不归当前像素。
  `internal/raster` 同时提供矩形和三角形规则；矩形拆成两个三角形时，
  共享对角线只会被覆盖一次。
- 浮点参考图：直接使用浮点面板顶点，计算每个像素的精确相交面积。
- 定点结果图：先把平移后的顶点转换成 Q16.16，再用整数区间计算像素覆盖。
  两张图使用相同配色和覆盖模型，因此差异只来自坐标量化。
- 边界探针：检查左/上边界包含、右/下边界排除，以及边界内一个 Q16.16
  最小单位的位置。
- 平移扫描：相机在 0.70 像素范围内移动 97 帧，采样面板右边缘外侧像素。
  正常结果应从暗连续变亮，不应始终停在某个亮度。

## 运行

```bash
go test ./...
go run ./cmd/subpixel -out out
```

可调参数：

```bash
go run ./cmd/subpixel \
  -out out \
  -width 384 -height 240 \
  -camera-x 0.371337 -camera-y 0 \
  -probe-x 270 -probe-y 120 \
  -frames 97 -span 0.70 \
  -diff-gain 1048576
```

## 输出

- `out/float_reference.png`：浮点几何的精确面积覆盖参考图。
- `out/fixed_result.png`：Q16.16 几何的定点结果图。
- `out/difference.png`：最大通道误差热力图。默认放大 `2^20` 倍；
  黑色表示零误差，橙色细线表示仅在边缘出现的 Q16.16 量化误差。
- `out/boundary_probe.csv`：97 帧逐帧覆盖率和亮度。
- `out/report.json`：边界规则、探针结果、连续性和量化误差报告。

默认场景的典型结果：

```text
max raw channel difference: 8.45512327e-07
max sweep coverage error:   7.24739584e-06
max frame luminance step:   0.0049604572
permanent scanline:         false
boundary probes pass:       true
```

`permanent_scanline_detected` 只有在固定结果明显偏离参考轨迹、覆盖跨度被
压平，或亮度出现异常跳变时才为真。测试还会确认每一帧的定点覆盖率都发生变化，
因此不会出现固定扫描线。

## 代码结构

- `internal/fixed`：Q16.16 数值类型、转换和饱和运算。
- `internal/raster`：top-left 规则、精确矩形覆盖、共享边三角形测试。
- `internal/demo`：参考图、定点图、差异图、边界探针、平移扫描和报告。
- `cmd/subpixel`：命令行入口和 PNG/CSV/JSON 输出。
