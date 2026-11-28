# vegscatter

纯 Go（仅标准库）的植被被撒点系统：在程序地形上按坡度、高度、道路遮让和
密度权重分布植被，避免"只在平地均匀撒点"导致的坡面空隙与悬根。

## 运行

```sh
go run ./cmd/vegscatter -seed 42 -size 512 -px 768 -out out
```

参数：`-seed` 世界种子，`-size` 世界边长，`-px` 输出图像边长，
`-out` 输出目录，`-move-road` 演示移动道路后的增量重算（默认开启）。

## 输出

- `out/distribution.png` — 彩色分布图：地形底色 + 水面 + 道路 + 密度权重暖色叠加 + 植被点
- `out/instances.png` — 模型实例图：按树种着色的树冠圆盘 + 树干点
- `out/root_errors.png` — 悬根错误图：红色圆圈 + 十字标出悬根实例
- `out/distribution_moved.png` / `out/root_errors_moved.png` — 道路移动后的增量重算结果

## 设计

- `internal/terrain` — 种子化值噪声高度场，零均值山脊 octave 制造陡坡与谷地，提供坡度与水面查询
- `internal/road` — 折线道路：硬清除带 + 软过渡 margin，给出编辑后受影响的 chunk 集合
- `internal/scatter` — 密度权重（水面/高度带/坡度/道路/噪声 mask），chunk 级缓存；
  逐 cell 独立 RNG（jittered grid），保证同 seed 下未受影响 chunk 逐位一致；
  根系圆盘 8 向采样，下沉到最低点，高差超阈值标记悬根
- `internal/render` — 仅用 `image/png` 渲染三张图

## 测试

```sh
go test ./...
```

覆盖：不落水/不上路、同 seed 确定性、道路移动只重算受影响 chunk 且其余逐位一致、
悬根检测阈值正确性。
