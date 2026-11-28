# plyviz

`plyviz` 是一个只使用 Go 标准库的 PLY 点云检查工具。它按属性名而不是字节位置建立语义映射，专门避免 `x/y/z`、RGB、法线和置信度交错排列时颜色被读成常量蓝色的问题。

## 构建与运行

```bash
go build -o plyviz .
./plyviz cloud.ply --out result
```

也可以直接运行：

```bash
go run . cloud.ply -o result --projection auto --width 1024 --height 1024
```

参数可以放在输入文件前后。完整参数见 `./plyviz --help`。

## 输出

每次成功运行会在输出目录生成：

- `field-mapping.json`：完整头布局、每个属性的类型/序号/固定二进制偏移、命中的语义角色，以及被安全跳过的未知属性。
- `field-mapping.csv`：同一映射表的表格版本，便于人工检查。
- `point-cloud-color.png`：按 `xy`、`xz`、`yz` 或自动主轴投影的 RGB 着色点云图；无完整 RGB 组时回退为置信度灰度。
- `normal-error.png`：文件法线与邻域 PCA 法线之间的无方向夹角热图，绿=0°，黄=45°，红=90°。

默认投影为 `xy`。`--projection auto` 选择方差最大的两个坐标轴，深度轴使用简单 z-buffer 消除重叠时的先后歧义。

## 解析范围

- `ascii 1.0`
- `binary_little_endian 1.0`
- `binary_big_endian 1.0`
- 标量类型：`char/int8`、`uchar/uint8`、`short/int16`、`ushort/uint16`、`int/int32`、`uint/uint32`、`float/float32`、`double/float64`，并额外接受 `int64/uint64`
- 所有 `property list` 声明，包括 `face` 中的索引列表

语义角色由属性名解析，支持 `x/y/z`、`red/green/blue`（及 `r/g/b`、`diffuse_*`）、`nx/ny/nz`（及 `normal_*`）、`confidence`（及 `conf/weight/quality`）。未知标量属性和未知列表属性仍会按声明类型读取完整长度，但不会进入点数据。

读取器会遍历头中声明的每一个元素。即使顶点已经读完，后续面列表被截断也会报错。只有整个文件、两张图和两种映射表都在内存中成功生成后，程序才先把文件写入临时文件并统一改名发布。因此截断输入会以非零状态退出，不会留下半张图或覆盖旧结果。

## 法线误差定义

对每个顶点，在 k-d 树中查找最近 `--neighbors` 个点（默认 16），用其 3×3 协方差矩阵最小特征向量作为局部法线估计。文件法线与估计法线先归一化，再计算：

```text
error = acos(abs(dot(n_file, n_estimate))) * 180 / pi
```

法线朝向的正负号不视为误差。共线邻域、重复点、零法线和邻居不足会标记为无法估计并从热图中跳过，统计信息在命令行摘要中给出。

## 验证

```bash
go test ./...
go vet ./...
```

测试覆盖大小端、ASCII、字段乱序、未知标量与列表跳过、语义角色映射、平面/退化邻域，以及截断文件不产生输出目录的端到端行为。
