# 20261128

Repository initialized for 20261128.

## 多体积排序渲染器（纯 Go 标准库）

演示两个及以上体积对象重叠时的正确渲染：多体积采样排序 + 共享积分 + 层 ID 着色，
并给出错误顺序与能量重复计数的对照。

运行：

```
go run .                # 渲染全部图像到 out/，并打印能量/边界/层统计报告
go run . -size 512      # 指定分辨率
go run . -px 128,100    # 查询某像素的层号与各层能量贡献
```

输出（out/）：

- `volume_A/B/C.png`：单独体积
- `composite_correct.png`：正确合成（采样排序 + 共享积分）
- `composite_wrong_order.png`：错误顺序对照（逐体积渲染后按固定层号 over）
- `order_diff_x4.png`：两种合成差异 ×4
- `naive_add.png`：朴素相加对照（重叠区能量重复计数、超界）
- `layers.png`：层 ID 着色图（层0 橙 / 层1 青 / 层2 品红）

原理：

- `volume.go: buildSegments` 把每条射线上的体积进入/离开事件按 t 归并排序，
  切成"活跃体积集合恒定"的段。
- `render.go: traceShared` 沿段一次性积分所有活跃体积：sigma 求和、发射按密度加权、
  透过率 T 单调消耗，因此重叠区透明颜色不会重复计能量（报告中有数值验证）。
- 层 ID 取每像素能量贡献权重最大的层号，遮挡边界即相邻像素主导层号变化处，
  报告直接给出边界的像素坐标与两侧层号。
