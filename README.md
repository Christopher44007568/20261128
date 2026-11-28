# 20261128

Repository initialized for 20261128.

## pfmtool

PFM（Portable Float Map）HDR 图像处理工具，仅用 Go 标准库：

- `pfm.go` — PFM 读写，像素以原始 float32 位模式存储，有限像素写回再读位级一致；支持大/小端（scale 符号）与彩色/灰度。
- `repair.go` — 坏像素分类（NaN / Inf / 负值 / 超阈值亮度）与邻域扩张环中值修复，好像素绝不被改动。
- `render.go` — Reinhard 色调映射渲染、异常值覆盖图（暗化背景 + 分类着色）、多曝光缩略图条带。
- `gen.go` — 合成 HDR 测试场景生成器（注入 NaN、Inf、负值块、超亮斑）。

### 用法

```sh
go run .                          # 生成 scene.pfm 并全流程处理到 out/
go run . gen scene.pfm 320 200    # 只生成测试场景
go run . fix in.pfm outdir 1e4    # 处理指定 PFM，最后参数为超亮阈值
go test ./...                     # 位级回读、分类、修复测试
```

### 输出（outdir）

- `original.png` — 原始色调映射，异常像素按类别着色（NaN 品红、Inf 红、负值青、超亮黄），不做整体钳制隐藏。
- `repaired.png` — 修复后色调映射。
- `overlay.png` — 修复图暗化背景上的异常值覆盖图。
- `thumbs.png` — 修复图的多曝光缩略图条带（EV -4/-2/0/+2/+4）。
- `repaired.pfm` — 修复后写回的 PFM，程序会自动重读并校验全部有限像素位级一致。
