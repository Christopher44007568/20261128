# goldendiff：多分辨率 Golden Image 对比工具

同一场景在两条渲染路径下截图不同，只看一个“平均误差 + 总通过标记”无法
定位问题来源。本工具仅用 Go 标准库实现，提供：

- 多分辨率 golden image（区域平均降采样的 mipmap 金字塔，逐级 PNG 存储）
- 分通道差分（R/G/B 各自的 MAE、RMSE、Max、坏点率、带符号均值偏移）
- 区域分类（8 连通组件，含包围盒、质心、混合类别与误差强度）
- 按误差来源归因：几何、抗锯齿、纹理、颜色，各自独立给出通过/失败判定
- 渲染参考图、当前图与错误热图，以及 `ref | current | heatmap` 三联图

不依赖任何第三方组件，`go build ./...` 即可。

## 目录结构

```
cmd/goldendiff/          CLI 入口（golden / compare / demo 三个子命令）
internal/imagediff/
  golden.go              金字塔构建与 golden 目录读写（golden.json + levelN.png）
  imageutil.go           PNG 读写、2x2 区域降采样、亮度、Sobel 梯度
  features.go            边缘膨胀、积分图局部方差
  classify.go            像素级四来源归因
  regions.go             连通组件与区域统计
  heatmap.go             错误热图、区域框、图例
  triptych.go            三联图渲染
  font.go               内置 5x7 点阵字体（标准库无字体包）
  demo.go               两条合成渲染路径，分别触发四类误差
  types.go / report.go   阈值、指标与报告结构
```

## 快速开始

```bash
# 1. 端到端演示：生成两条渲染路径、golden、报告与热图
go run ./cmd/goldendiff demo -out demo-out

# 2. 从参考截图建立多分辨率 golden
go run ./cmd/goldendiff golden -ref ref.png -out goldens/scene -name scene

# 3. 对比当前截图（失败时退出码为 1，但报告与图像仍会落盘）
go run ./cmd/goldendiff compare -golden goldens/scene -cur cur.png -out report-out
```

`compare` 支持阈值覆盖：`-pixel-threshold`、`-edge-width`、`-aa-max-diff`、
`-texture-var`、`-bad-pct-fail`、`-max-regions`、`-no-triptych`。

## 误差来源如何区分

先在每个金字塔层级计算结构特征（Sobel 边缘、膨胀边缘带、积分图局部亮度
方差），再对超过 `pixelThreshold` 的 RGB 欧氏距离像素按顺序归因：

1. 几何 `geometry`：边缘只在其中一张图出现（轮廓位移），或平坦区域边缘
   带上的强差异（距离超过 `aaMaxDiff`）。
2. 抗锯齿 `antialiasing`：两图边缘结构一致、仅边缘覆盖值轻微不同
   （距离不超过 `aaMaxDiff`），对应滤波/SSAA 差异而非位移。
3. 纹理 `texture`：任一侧局部方差达到 `textureVar` 的高频区域差异
   （图案频率、噪声、细节变化）；该判断先于强边缘兜底，因此密集图案的
   边缘不会被误判成几何问题。
4. 颜色 `color`：结构稳定的内部区域差异（色调、白平衡变化）。

判定不是单个总标记：报告里每一类都有独立的像素数、占比、区域数、阈值和
`pass` 字段，外加整体坏点率与尺寸一致性检查。

## 多分辨率与输出

- 金字塔层级 0 为原始分辨率，之后每级 2x2 区域平均减半，直到短边低于
  `min-dim`（默认 16px）；两条渲染路径在每个共享层级分别测量，粗层级暴露
  大范围几何/色彩漂移，细层级保留纹理与抗锯齿细节。
- 热图把参考图压暗作为底图，差异像素按类别配色叠加（红=几何、橙=抗锯齿、
  青=纹理、绿=颜色），透明度随误差强度变化，并绘制区域框与图例。
- `report.json` 包含全部层级的分通道指标、区域列表（含 `categoryMix`）、
  四类独立判定、阈值快照和产物路径。

## 测试

```bash
go test ./...
go vet ./...
```

测试覆盖降采样均值、金字塔深度、golden 存储往返、四类归因、分通道带符号
偏移、连通组件与尺寸不一致失败路径。
