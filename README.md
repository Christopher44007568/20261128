# 地形流量累积与局部侵蚀

纯 Go 标准库实现的确定性山地生成器。它把流量累积和水系固定在一次 seed
构建中，侵蚀按固定迭代预算、沿脏队列局部推进，因此连续渲染不会因每帧重算
汇流而出现河谷随机漂移。

## 运行

```bash
go run .
go test ./...
```

默认生成 `660x540`、`seed=42`、`36` 次侵蚀迭代的产物：

- `artifacts/seed42_initial.png`：初始地形
- `artifacts/seed42_eroded.png`：侵蚀结果，叠加完整河网
- `artifacts/seed42_drop_heatmap.png`：落差热图
- `artifacts/incremental_eroded.png`：逐帧增量执行结果
- `artifacts/incremental_drop_heatmap.png`：逐帧增量落差热图
- `artifacts/report.json`：水系、预算、局部更新和一致性指标

常用参数：

```bash
go run . -seed 43 -width 960 -height 720 -iterations 48 -out out
```

## 实现要点

- 高度场由种子化 value-noise fBm、ridged noise 与主山体共同生成；没有全局
  `math/rand` 状态。
- 开放地图边界是出口。优先队列填洼后建立 D8 单接收者水系，再由拓扑逆序做
  流量累积。构建时逐单元校验路径，任何路径都必须在有限步内到达边界。
- `FlowNetwork` 是 seed 专属的不可变快照。`Step` 只使用该快照，不重算汇流；
  新 seed 通过新的 `terrain.New` 创建全新高度场与水系，绝不继承上一地形。
- `Step` 正好执行一轮侵蚀，`ErodeFixed(n)` 正好执行 `n` 轮，不存在“直到收敛”
  的循环。默认固定预算为 36 轮。
- 活跃集仅包含高流量河道单元。每次只更新河道、下游接收单元和局部河岸，并
  用带时间戳的脏队列去重；不会全图反复扫描或重铺水系。
- 热图使用 `初始高度 - 当前高度`：红色为下切侵蚀，蓝色为局部沉积，浅色为
  基本不变。

`report.json` 中的 `routes_reach_outlet` 为水系连通校验，
`incremental_matches_one_shot` 和 `max_incremental_diff` 用来证明逐帧执行与
固定预算一次执行完全一致。
