# 半分辨率上采样与边缘误差

一个只依赖 Go 标准库的程序：程序先生成包含文字、细栏杆、透明圆角背景板的
高分辨率参考图，再按 2×2 区域降采样得到半分辨率输入和深度引导。随后分别执行
双线性、深度引导、邻域权重三种 2× 放大，并把结果与参考图比较，输出边缘误差。

不使用任何图形 SDK、字体库或第三方图像库。绘制、滤波、合成、误差图和 PNG
编码全部由 Go 完成。

## 运行

```bash
go run . -out out
go test ./...
```

也可以直接构建：

```bash
go build -o halfres-upscale .
./halfres-upscale -out out
```

## 输出

`out/comparison.png` 是六格对比图：

- `LOW-RES INPUT`：`256×160` 输入，最近邻放大显示，保留原始台阶
- `BILINEAR`：双线性 2× 结果
- `DEPTH-GUIDED`：深度引导 2× 结果
- `NEIGHBORHOOD`：邻域权重 2× 结果
- `EDGE ERROR - DEPTH`：深度引导结果相对参考图的误差热图
- `METRICS`：三种方法的整体、边缘、P95 和覆盖率误差

同时输出独立图片：

```text
out/reference.png
out/input_lowres.png
out/bilinear.png
out/depth_guided.png
out/neighborhood.png
out/edge_error.png
out/edge_error_bilinear.png
out/edge_error_depth_guided.png
out/edge_error_neighborhood.png
out/comparison.png
out/report.txt
```

## 三种放大

**双线性**

把输出像素中心映射回低分辨率坐标，使用标准双线性权重。RGB 先在预乘 alpha
空间累加，再统一反预乘；alpha 直接作为覆盖率插值，不做阈值化。

**深度引导**

对每个输出像素，用最近低分辨率样本确定目标深度，并只接受与目标深度差不超过
`DepthTolerance` 的邻域样本。跨越深度断层的背景样本权重直接归零，因此前景
轮廓不会向外被背景颜色拉出光晕。RGB 还乘上相对于双线性底色的颜色相似度，
用于保留已经落在低分辨率像素里的抗锯齿混合。输出 alpha 始终取双线性覆盖率。

**邻域权重**

不使用深度。以最近的可见样本为锚点，用空间距离、RGB 相似度、覆盖率相似度
组成局部双边权重。跨强颜色边界的样本权重接近零，避免背景污染前景；低覆盖
样本只贡献很小的颜色权重。输出 alpha 仍取双线性覆盖率。

## 透明与误差约定

- 输入和输出都是直通 alpha 的 RGBA。
- 滤波时使用 `RGB × A` 的预乘颜色；透明像素的 RGB 不会变黑边。
- alpha 是分数覆盖率，不是二值遮罩；三种算法的输出 alpha 都走同一条双线性
  覆盖率路径。
- 误差在预乘 RGBA 上计算，包含覆盖率的丢失，而不只是可见 RGB 差异。
- 边缘掩码由参考图的深度、alpha 和预乘颜色梯度生成，并向外膨胀 1 像素。

当前合成场景上的参考结果：

```text
bilinear        mean=0.016291  edge=0.066334  p95=0.119824
depth-guided    mean=0.013171  edge=0.052649  p95=0.092842
neighborhood    mean=0.013894  edge=0.055432  p95=0.089347
```

具体数值写入 `out/report.txt`。

## 代码结构

```text
upscale/          帧类型、三种放大、误差和热图
internal/scene/   程序化参考场景、图层绘制、半分辨率降采样
internal/render/  位图字体、棋盘底合成、六格对比图
main.go           命令行、PNG 与报告输出
```
