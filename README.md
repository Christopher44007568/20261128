# 20261128

Repository initialized for 20261128.

# 虚拟阴影分页模拟器（Go 标准库）

纯 Go 标准库实现的 clipmap 风格虚拟阴影分页仿真，不依赖任何图形 SDK。
它复现并对比两种页驻留策略在漫游过程中的表现，并渲染连续帧与页驻留图。

## 问题背景

阴影页离开视野后若立即释放，相机回头时必须重新上传，期间只能用低模
回退，表现为页码与树影闪动。本项目用两套策略做对照：

- `naive`：页一出视野立即销毁（`ImmediateReleases`），复访全量重传。
- `cached`：LRU 物理页池 + 更大的内容缓存 + 保守驻留边距 + 粗页回退链，
  页离开视野后内容不销毁，复访时从缓存即时恢复（`CacheHits`）。

## 运行

```
go run . ./artifacts
go test ./...
```

每个场景在 `artifacts/<scenario>/` 下产出：

- `frames/frame_000.png ...`：逐帧左右对照（naive vs cached），含树影、
  页网格、页码与状态边框（红=加载中，绿=保守驻留，紫=活动页）。
- `diagrams/strip_{naive,cached}.png`：10 列连续帧条带。
- `diagrams/residency_grid_{naive,cached}.png`：采样帧的物理页池快照。
- `diagrams/residency_timeline_{naive,cached}.png`：逐帧页驻留时间线。
- `diagrams/compare_chart.png`：闪动像素与参考误差双面板折线，红线标灯光切换。
- `metrics.csv`：逐帧指标。

## 场景

- `serpentine`：蛇形漫游，含 3 次灯光切换（帧 30/60/90），验证跨灯代隔离。
- `revisit`：走廊来回扫掠，页反复离开并重返视野，验证缓存与保守驻留。

## 关键设计与不变量

- **灯代隔离**：`PageID{Gen, Level, TX, TY}` 把灯光世代并入页身份。
  切灯即递增 `Gen` 并使所有旧代页失效，`ReadyPage` 拒绝旧代请求并计入
  `StaleReuseBlocked`，结构上杜绝“上一灯光的页复用到当前灯”。
- **粗页严格超集**：每层 `tileSize` 是下一层的 2 倍，clipmap 窗口嵌套，
  因此粗页在几何上严格包含其下细页，回退只降低锐度、不改变轮廓拓扑。
- **缺失低模回退**：无任何就绪页时使用 `lowModelShadow`，它是解析阴影的
  覆盖超集（测试 `TestLowModelConservative` 保证不漏影）。
- **到达连续性**：新页就绪当帧与上一级回退结果做 0.5/0.5 交叉淡化
  （`StateArrivalBlend`），轮廓淡入而非硬切。
- **保守驻留**：cached 策略按 `marginTiles` 扩大请求矩形，页在进入视野
  前就已驻留；池满时 LRU 淘汰但网格保留在内容缓存中。

指标包括上传数、缓存命中、槽位/内容淘汰、立即释放、陈旧复用拦截、
按层回退采样、低模采样、闪动像素、参考误差与回退像素。
