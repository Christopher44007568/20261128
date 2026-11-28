# svgscene

纯 Go 标准库实现的 SVG 场景转换器。它把受支持的 SVG 图形转换为内部
路径与仿射矩阵，渲染原图、转换图和像素差分，并生成结构差分报告。
实现不会把场景整体烘焙成低清位图；光栅化只用于最终预览与差分。

## 运行

```sh
go run ./cmd/svgscene
go test ./...
```

默认读取 `examples/scene.svg`，输出到 `artifacts/scene/`：

- `original.png`：按源图形（rect/circle/path/...）直接渲染。
- `converted.png`：按转换后的内部路径、矩阵、渐变和裁剪渲染。
- `pixel-diff.png`：逐像素差异图。
- `structural-diff.md`：viewBox、渐变、裁剪、描边和路径结构报告。
- `pixel-diff.md`：差异像素数、最大/平均通道差值。
- `converted.json`：内部路径、矩阵、渐变、裁剪和文本声明快照。

可选参数：

```sh
go run ./cmd/svgscene -in scene.svg -out artifacts/scene -samples 4
```

## 支持的子集

- viewBox 映射，以及 `meet`、`slice`、`none` 和九种对齐方式。
- `matrix/translate/scale/rotate/skewX/skewY` 变换列表与嵌套组继承。
- path 的 `M L H V C S Q T A Z`（含相对命令）。
- rect、circle、ellipse、line、polygon、polyline、path。
- 线性/径向渐变、百分比坐标、`objectBoundingBox`、
  `userSpaceOnUse`、`gradientTransform`、stop 继承与 spread 模式。
- `clipPathUnits` 两种单位、裁剪路径变换、nonzero/evenodd 规则。
- fill/stroke 颜色、透明度、fill-rule、线帽、连接、虚线、miter limit。
- `<text>` 保留为声明轮廓；可用 `data-outline="M..."` 提供外部声明路径。
  没有字体引擎时不伪造字形，也不把文字栅格化成位图。

## 关键约定

路径坐标保留在图形的局部用户空间，`Shape.Matrix` 负责局部坐标到视口坐标
的映射。描边先在局部空间成形，再应用矩阵，因此非均匀缩放、旋转和
viewBox 缩放不会把 `stroke-width` 误当成设备像素。渐变和裁剪也分别保留
其单位与变换，便于与源图做结构级核对。

当前未实现 CSS 选择器、滤镜、遮罩、pattern、外部字体和完整 SVG DOM；
这些会进入警告而不是静默烘焙。
