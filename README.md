# Volumetric Smoke Shadow Renderer

一个只使用 Go 标准库的体积渲染器。它沿视线积分烟体，并从每个体积采样点向
方向光查询透射率，从而得到自遮挡、彩色地面烟影和完整的三维场景。

## 物理约定

介质在每个点返回两个独立量：

- `Density`：只用于消光与光学厚度。
- `Emission`：自发光辐射，直接加入最终颜色。

透射率查询为：

```text
T = exp(-integral(density(x) * extinctionRGB * ds))
```

因此高亮自发光不会进入阴影积分，亮烟不会把自己照暗。RGB 消光使用
`{1.72, 1.08, 0.46}` 的比例，烟影自然呈现蓝青色。

散射使用归一化 Henyey-Greenstein 相位函数：

```text
p(cosTheta) = (1 - g^2) /
              (4*pi * (1 + g^2 - 2*g*cosTheta)^(3/2))
```

主光线中的直接散射项为
`emission + sunRadiance * shadowTransmittance * phase * density * albedo`。

## 输出

运行 `go run .` 后生成：

- `output/transmittance.png`：沿光线方向的地面投影透射率灰度图。
- `output/smoke-shadow.png`：使用 RGB 消光透射率着色的烟影。
- `output/scene.png`：包含地面、天空、烟体自发光和体积阴影的完整场景。
- `output/unsampled-mask.png`：未采样掩码。正常预算下通常为黑色。

已生成一份低预算压力测试结果：

```bash
go run . -out output-budget -budget 28 -aa 1 \
  -width 600 -height 400 -map-width 640 -map-height 480
```

此时 `output-budget/unsampled-mask.png` 中的洋红色区域表示该像素的光线在
预算耗尽前仍未完成采样；同样的洋红色也会覆盖到透射率图和彩色烟影上。

预算掩码只标记仍有可见透射率、但步数已耗尽的射线。如果介质已经把透射率压到
`EarlyOut` 以下，查询会提前结束，不会再产生无意义的掩码区域。

## 运行参数

```text
-out          输出目录，默认 output
-width        场景宽度，默认 900
-height       场景高度，默认 600
-map-width    阴影图宽度，默认 760
-map-height   阴影图高度，默认 560
-budget       每条阴影光线的最大积分步数，默认 160
-seed         程序化烟体种子，默认 20261128
-aa           场景每轴超采样数，默认 2
```

渲染流程大约需要 5 秒。正常预算下，透射率图统计约为
`average=0.910, min=0.042, unsampled=0`，说明密度确实产生遮挡且默认查询已
完整覆盖烟体。`-budget 28` 会产生明显的未采样区域。

## 实现结构

- `medium.go`：密度/自发光分离的介质，程序化烟体和三维值噪声。
- `march.go`：自适应步长透射率查询、方向阴影查询和 HG 相位函数。
- `grid.go`：烟体素化与三线性采样；阴影路径只插值密度。
- `shadow.go`：预计算 RGB 光源透射率网格及预算状态。
- `scene.go`：相机、地面、天空、体积积分和完整场景着色。
- `maps.go`：同源生成透射率图、彩色烟影和未采样掩码。
- `main.go`：命令行入口和 PNG 输出。

阴影网格的包围盒向下扩展到地面，否则地平面查询会落在体积网格外而被误判为
全透射。阴影查询只使用密度专用采样路径，不在每个阴影步长中插值自发光。

## 验证

```bash
go test ./...
go vet ./...
```

测试覆盖：

- 自发光不改变透射率。
- 密度上升时三个消光通道的透射率都下降。
- 低预算返回 `BudgetExceeded` 和剩余未采样距离。
- 充足预算完整走完光线。
- 各向同性 HG 相位归一化，以及正各向异性前向散射更强。
- 阴影采样只受密度影响。
- 低预算渲染确实生成未采样图。
