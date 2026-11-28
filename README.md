# Draw Call 优化质量校验（Go，零第三方依赖）

Draw Call 数量下降但画面变差，不能算优化成功。本项目用 Go 标准库实现一个带
Z 缓冲的软件光栅器，把“合批 / 裁剪”的收益和画面质量同时量化：

- 批次统计：`drawCalls`、每批材质与实例 ID、提交/光栅化三角形数。
- 三角形统计：`trianglesSubmitted` 与 `trianglesRasterized`，优化前后必须一致。
- 像素覆盖：覆盖像素、覆盖率、`shadedPixels`、平均/峰值 overdraw 和包围盒。
- 图像证据：优化前、优化后、4× 放大差异图、按批次着色的色块图。
- 危险对照：按材质全局重排并绕过深度测试，证明质量门能够识别画面回退。

## 合批与裁剪规则

- `SafeMergeBatches` 只合并提交序列中相邻且材质相同的实例，保留实例相对顺序；
  Z 缓冲仍按原顺序解析遮挡，因此安全路径逐像素一致。
- `UnsafeGlobalBatches` 把同材质实例全局搬到一起，仅作为“Draw Call 更少但画面
  变坏”的反面教材，不会进入生产路径。
- `CompressInstances` 使用闭区间 AABB/视锥求交：只要边界接触视锥平面就保留，
  只剔除严格位于视锥外的对象，避免压缩实例列表时漏掉擦边对象。
- `StrictExclusiveCull` 复现开区间裁剪的误删，用于在报告和测试中对比。

## 运行

```bash
go test ./...
go run . -out artifacts/output
```

输出目录包含：

- `before.png` / `after.png`：优化前后画面。
- `diff.png`：逐像素差异（安全路径为全黑）。
- `batch_blocks.png`：每个可见像素按所属批次/材质着色。
- `unsafe_after.png` / `unsafe_diff.png`：危险合批对照。
- `report.json`：机器可读统计与质量门结论。
- `index.html`：内嵌全部图片的可视化报告。

质量门要求差异像素与 MAE 均为 0，并保持覆盖像素和三角形数量；任一条件不满足，
主程序以非零状态退出。
