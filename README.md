# glassshadow

用 Go 实现的正交阴影渲染器：光线穿过多层半透明彩色玻璃时，按每一层的
厚度和 RGB 吸收系数累积光密度，而不是用深度缓冲只保留最远一层。

项目不依赖图形 SDK，PNG 由 Go 标准库 `image/png` 编码。

![累计阴影、单层近似与误差对照](out/comparison.png)

左：多层累计透射。中：错误的最远层单层模型。右：5 倍放大的 RGB 误差。

## 运行

```bash
go run .
go test ./...
```

指定分辨率、超采样数和输出目录：

```bash
go run . -width 1200 -height 800 -samples 6 -out out
```

程序默认生成 `out/`。任一自检失败时会返回非零退出码。

## 透射模型

对每个输出像素做 `Samples x Samples` 超采样。每个子样本沿观察方向收集所有
命中的玻璃层，并按 `ZNear` 排序：

```text
tau_c = sum_i(absorption_i,c * thickness_i)
T_c   = exp(-tau_c)
```

其中 `c` 为 R/G/B 通道，`T` 是线性光透射率。多层蓝绿玻璃重叠时：

```text
T_overlap = exp(-tau_blue - tau_green)
          = T_blue * T_green
```

这保证蓝、绿两层同时产生吸收，重叠区颜色由两者的光谱吸收共同决定，不会
退化成单一最深层的颜色。最终线性 RGB 再经 sRGB 传递函数编码到 PNG。

示例场景包含：

- 蓝色玻璃：吸收系数 `(8.0, 2.2, 0.6)`，厚度 `0.08`
- 绿色玻璃：吸收系数 `(6.2, 0.9, 6.5)`，厚度 `0.07`
- 细丝：半径 `0.0012` 的胶囊体，默认分辨率下约 1.8 像素宽

默认蓝绿重叠点的累计透射为 `(0.34164, 0.78741, 0.60471)`，呈青绿色，而不是
只剩绿色。细丝用同一个累积透射路径和超采样栅格化，避免落在像素中心之间时
整根消失。

## 输出

| 文件 | 内容 |
| --- | --- |
| `out/shadow_accumulated.png` | 所有深度的累计彩色阴影 |
| `out/layer_count.png` | 每像素最大命中层数图；颜色依次表示 0、1、2、3 层 |
| `out/shadow_single_layer.png` | 故意错误的最远层单层近似 |
| `out/error_amplified.png` | 累计结果与单层结果的 RGB 绝对误差，放大 5 倍 |
| `out/comparison.png` | 累计阴影 / 单层近似 / 放大误差三栏对照 |
| `out/stats.json` | 均值、RMSE、最大误差、层数直方图和自检结果 |

层数图使用像素内的最大层数，因此细丝和边界不会因面积平均而消失。颜色图则
在线性光空间做面积平均，边缘和细丝保持抗锯齿。

## 自检项

`go run .` 会验证并输出：

- `beer_lambert_blue_green`：蓝绿重叠严格等于两段光密度相加
- `layer_count_preserved`：叠层区层数为 2，细丝穿过时达到 3
- `single_layer_error_detected`：最远层近似产生可测的颜色偏差
- `thin_filament_survives_raster`：细丝在最终栅格中仍有覆盖和光学对比

当前默认参数下，单层近似相对累计结果的 max RGB 误差约为 `0.410`，受影响
像素约 `70,272`。

核心实现位于 `internal/glass/`：

- `scene.go`：形状、深度层、命中栈和 Beer-Lambert 累积
- `render.go`：超采样、彩色阴影、层数图和细丝覆盖检查
- `report.go`：单层误差统计与自检
- `output.go`：标准库 PNG 输出和三栏对照图
