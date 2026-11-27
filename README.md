# Go PCSS 阴影渲染器

纯 Go 标准库实现的 CPU 渲染示例，不依赖图形 SDK。目标是解决单一阴影半径在
复杂遮挡物前丢失半影形状的问题，并输出硬光、PCSS 柔光和遮挡体移动三组结果。

## 运行

```bash
go run ./cmd/pcss
go test ./...
```

默认输出：

- `artifacts/hard_light.png`：解析硬光阴影。
- `artifacts/soft_light.png`：PCSS 柔光阴影。
- `artifacts/occluder_motion.png`：遮挡横梁离地 `0.00 / 0.75 / 1.65 / 2.65 m`
  的四帧序列。

可调参数：

```bash
go run ./cmd/pcss \
  -out artifacts \
  -width 960 -height 600 \
  -shadow-res 1400 \
  -samples 2
```

## 实现

渲染器分为主视图解析求交和正交方向光阴影图两部分：

1. 阴影图沿光源方向记录最近遮挡深度。场景由 AABB 组成，主视图和阴影图使用
   同一套求交代码。
2. 硬光组对每个接收点发射解析阴影射线，得到干净的锐利边缘。
3. PCSS 组先在接收点投影周围做 blocker search。搜索半径取该接收深度下可能
   出现的最大半影宽度，并使用 32 点泊松盘采样。
4. 用 blocker 平均深度计算可变半影半径：

   `penumbra = lightRadius * (receiverDepth - blockerDepth) / blockerDepth`

   遮挡体离接收面越近，半影越窄；遮挡体越远离接触面，半影越宽。
5. 最终可见性用 64 点泊松盘 PCF 计算。blocker search 和 PCF 分别使用逐像素
   哈希旋转，避免固定采样图案在复杂阴影边界形成条带。
6. 当 blocker 与接收点距离小于 `ContactDepth` 时进入接触硬化分支，用解析
   阴影射线代替低采样率卷积。接触处因此保持连续实体阴影，不产生块状空洞；
   法线偏移和深度偏置用于抑制自阴影痤疮。

关键实现位于：

- `internal/render/shadowmap.go`：阴影图、投影和半影宽度公式。
- `internal/render/sampling.go`：blocker search、旋转泊松 PCF、接触分支。
- `internal/render/scene_builder.go`：条板、基座、方块和可移动横梁场景。
- `internal/render/results.go`：三组结果与序列帧输出。

## 验证

`internal/render/pcss_test.go` 覆盖：

- 遮挡体远离接收面时半影单调变宽。
- 泊松核位于单位圆内、具有最小间距，并能被确定性旋转。
- blocker search 正确读取阴影图并聚合平均遮挡深度。
- 同一场景中硬光边缘为二值，PCSS 产生连续的分数可见性半影。
- 接触线上的采样保持全暗，不出现亮色孔洞。
- 三组 PNG 和四帧运动序列均能生成。
