# 20261128

Repository initialized for 20261128.

## renderdebug — 渲染调试通道工具

纯 Go 标准库软件渲染器（无第三方依赖），单相机一次渲染产出全部调试通道。

### 构建与运行

```sh
go build -o renderdebug .
./renderdebug -out out          # 完整套件：场景图 + 四通道网格 + 叠加图 + 脏像素定位图
./renderdebug -channel depth    # 单通道视图（depth|normal|material|pass|beauty），相机不变
./renderdebug -overlay depth,pass  # 可叠加通道：任意组合叠在 beauty 上
go test ./...                   # 不变量测试
```

### 输出

- `scene_beauty.png` — 完整场景渲染（含透明 pass 混合）
- `debug_grid.png` — 深度 / 法线 / 材质 ID / pass 边界 2x2 网格，每格带图例
- `overlay_depth_pass.png` — 通道叠加示例（深度着色 + pass 边界描边）
- `dirty_map.png` — 脏像素定位图：变暗基线 + 变化像素高亮 + 连通区域编号包围盒，
  同时在 stdout 打印每个区域的 bbox 与像素数

### 设计要点

- 所有通道从同一个 `Frame`（同一相机、同一 z-buffer）派生，切换通道不可能移动相机
- 深度用固定范围（3–16m）的 Viridis 色带；法线 RGB=法线*0.5+0.5；材质/pass 用分类色板；
  每个通道都有对应图例（色带刻度 / 轴向色样 / 材质清单 / pass 边界色）
- pass 边界 = 相邻像素 pass ID 不同的位置，以品红描边，叠加时始终最上层
