# 直接体渲染：前向 Alpha 积分、两层传递函数与步长校正

纯 Go 标准库实现（仅依赖 `math`、`image`、`image/png`、`runtime`、`sync` 等），
无第三方依赖、无 cgo。运行后在 `artifacts/` 输出原始密度、传递函数、渲染结果和
步长校正对照图，并打印可解析核对的数值报告。

## 运行

```bash
go run . artifacts     # 渲染 + 数值核对
go test ./...          # 单元测试
```

## 解决的问题

单透明度滑块只能在“看见烟层”和“看见内部结构”之间二选一。本实现把标量密度
映射为两个重叠的材质层（`transfer.go`）：

- 烟层层：低密度宽区间（密度 0.04–0.60），蓝灰色、低消光；
- 结构层：高密度窄区间（密度 0.32 以上），橙色、高消光；
- 重叠区间按两层权重混合颜色，烟层与内部核心可同时可见。

## 前向 Alpha 积分

沿视线从前到后发射-吸收合成（`render.go`）：

```
alpha = 1 - exp(-sigma * dt)
C     += T * alpha * C_emission
T     *= 1 - alpha
```

`T` 为剩余透射率，低于 `1e-4` 时提前终止。颜色在线性光空间累加，写 PNG 前
做 sRGB 传递函数编码（`image.go`）。

## 步长校正（重点）

朴素做法 `alpha = clamp(sigma*dt)` 只是一阶近似：`dt` 变大就变亮、变小就变暗，
`sigma*dt > 1` 还会被截断。本实现使用概率形式 `alpha = 1-exp(-sigma*dt)`：

- 均匀介质中，长度 `L` 的解析透射率为 `T = exp(-sigma*L)`；
- 离散积分每步 `T *= exp(-sigma*dt)`，望远镜乘积恒等于 `exp(-sigma*总和dt)`，
  因此任何步长（含边界裁剪切）都与解析解一致，误差仅来自浮点舍入（实测 ~1e-16）；
- 非均匀体上随 `dt` 减小收敛到同一结果，而朴素模式持续漂移。

`artifacts/04_step_size_comparison.png` 并排展示校正/朴素两种模式在
`dt=1/32` 与 `1/128` 下的差异；`verification_report.txt` 给出完整数值。
每射线加入确定性哈希相位抖动，把固定步长的同心环走样变成细颗粒噪声。

## 输出文件

- `artifacts/01_raw_density.png`：原始标量密度（MIP，灰度，无传递函数）；
- `artifacts/02_transfer_function.png`：两层权重、消光与颜色曲线；
- `artifacts/03_dvr_result.png`：前向 Alpha 积分渲染结果；
- `artifacts/04_step_size_comparison.png`：步长校正对照；
- `artifacts/verification_report.txt`：均匀体解析核对与真实体步长扫描。

## 代码结构

- `volume.go`：96³ 合成密度场（水平烟层 + 核心球 + 薄壳 + 次团块）与三线性采样；
- `transfer.go`：两层传递函数、正交相机与单位立方体射线求交；
- `render.go`：前向积分、两种 alpha 模式、MIP、相位抖动；
- `verify.go`：均匀介质解析解核对与步长收敛扫描；
- `plot.go` / `image.go` / `font.go`：标准库绘图、PNG 编码与内置 5x7 字体；
- `main.go`：并行渲染（按行分发到 `GOMAXPROCS` 个 worker）与入口。
