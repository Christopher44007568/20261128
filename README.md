# pfmtool

纯 Go（仅标准库）实现的 PFM 浮点 HDR 解析、亮度映射、回写与校验工具，
专门处理两类会让 HDR 场景上下翻转或变成黑块的故障：

- 字节序颠倒：PFM 头部 scale 的符号声明与实际 4 字节载荷顺序不一致；
- 行方向颠倒：载荷按 top-down 写入，而 PFM 约定是 bottom-up。

## 目录结构

- `pfm`：PFM 头部解析、字节序双候选评分、行方向标记检测、规范化存储与回写。
- `tonemap`：Reinhard 全局亮度映射、gamma 编码；NaN 用专属品红色，>1 高光保留原始数值并在预览中红色标记。
- `orient`：在预览上绘制 TOP/BOTTOM、方向三角与检测状态覆盖。
- `overlay`：内置 5x7 位图字体和基础绘制，不依赖任何第三方字体或图像库。
- `hdrcompare`：基于原始 float32 与 NaN 位置的严格比较，统计高光像素，禁止先统一截断再比较。
- `scene`：合成包含渐变、>1 高光盘、NaN 方块和方向三角的 RGB HDR 场景。
- `cli`、`cmd/pfmtool`：端到端演示与命令行入口。

## 快速开始

```bash
go test ./...
go run ./cmd/pfmtool demo -out out
go run ./cmd/pfmtool info out/03_both_broken.pfm
go run ./cmd/pfmtool render out/03_both_broken.pfm -out out/cli_render.png
```

`demo` 会在 `out` 下生成：

- `scene.pfm`：规范的 little-endian、bottom-up 参考文件；
- `01_swap_endian.pfm` / `02_rows_topdown.pfm` / `03_both_broken.pfm`：三类故障输入；
- 每个故障对应的 `*_naive.png`（盲信头部，出现黑块/翻转）、
  `*_recovered.png`（自动纠偏后）、`*_reread.png`（回写后重新解析）、
  `*_overlay.png`（方向标记与检测状态覆盖）；
- `report.txt`：朴素解码与自动恢复的逐通道比较报告。

## 关键设计

### 规范化 HDR 表示

`pfm.Image` 始终以视觉顶行优先、RGB 通道顺序存储物理场景值。
解析时已应用 PFM scale，NaN/Inf 与大于 1 的高光不做截断，按原始 float32 保留。

### 字节序检测

对同一份载荷分别按头部声明顺序和交换顺序解码并打分：
亚正规/极小值和超过 `1e4` 的不合理辐射度记罚分，NaN/Inf 不参与评分，
因为 HDR 输入中的 NaN 是合法标记且字节交换常保留 NaN 位模式。
罚分更低的解释胜出。

### 行方向检测

场景在视觉顶带烘焙一个向上的亮三角。解码后用同一个向上三角掩码
分别测量顶带和底带的内外亮度差：标记落在哪个带，就说明行序方向，
必要时整体翻转行以回到顶行优先布局。

### 亮度映射与特殊值

显示映射只影响 8 位预览，不修改 HDR 缓冲：

- 全 NaN 像素统一使用可配置的品红色；
- 有限值经 `v/(1+v)` Reinhard 算子与 gamma 编码；
- 任一通道 >1 的像素叠加红色高光标记，数值仍在 HDR 缓冲中原样保留。

### 不截断的比较

`hdrcompare.Compare` 逐通道比较 float32 位模式，NaN 仅按位置匹配。
把 `3.2` 截成 `1` 的实现会被直接报告为不匹配，无法被平均误差掩盖。
