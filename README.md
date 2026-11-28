# shotpack

可自查的 PPM + JSON 截图包。目标不是“生成一张图”，而是让同一场景在不同
机器、不同曝光设置下生成的截图能够被正确线性化、比较和恢复显示。

实现只使用 Go 标准库。

## 包结构

```text
screenshot-package/
  manifest.json       # 全部帧的元数据
  scene-low.ppm       # 16-bit binary P6
  scene-high.ppm      # 16-bit binary P6
```

`manifest.json` 为每一帧记录：

- `exposure`：相机曝光值 `ev`、ISO 归一后的 `ev100`、相对参考曝光的
  `relative_ev`、以及读回时直接使用的线性增益 `linear_scale`。
- `camera`：ISO、光圈、快门、焦距、传感器尺寸、白平衡色温、曝光补偿。
- `color_space`：传递函数、基色、白点。写入器使用 sRGB transfer、BT.709
  primaries、D65 白点。
- `bit_depth`、`max_value`、`byte_order`、尺寸和 PPM 文件路径。

没有从 `*.gamma22.ppm`、`*_srgb.ppm` 之类文件名推导任何显示参数。

## 曝光与显示模型

场景先作为 scene-referred 线性光渲染。参考曝光定义为 ISO 100、f/4、1/60 s，
其线性增益为 1。其余相机设置的增益为：

```text
linear_scale = (ISO / 100) * (shutter / (1/60)) * (4 / f_number)^2 * 2^EV_comp
ev           = log2(f_number^2 / shutter)
ev100        = ev - log2(ISO / 100)
```

编码进 PPM 时：

```text
encoded = transfer(radiance * linear_scale)
```

读回时严格按元数据反向执行：

```text
linear  = transfer_decode(code / max_value)
scene   = linear / exposure.linear_scale
display = transfer_out(scene * 2^reference_ev)
```

需要输出到其他基色时，会经过 RGB -> XYZ -> RGB 矩阵转换。目前支持
BT.709/sRGB 与 Display P3（D65）；传递函数支持 `srgb`、`linear` 和显式
`gamma`。

## 命令

生成同一场景的暗、亮两套模拟曝光：

```bash
go run ./cmd/shotpack render \
  -out screenshot-package \
  -width 640 -height 360
```

读取 JSON 和 PPM，校验元数据，并打印每帧的相机参数、曝光增益和恢复后的
平均场景亮度：

```bash
go run ./cmd/shotpack inspect -dir screenshot-package
```

按保存的元数据恢复为统一参考曝光和 sRGB 显示，写出 PPM 和
`restore.json`：

```bash
go run ./cmd/shotpack restore \
  -dir screenshot-package \
  -out restored \
  -ev 0
```

`restore.json` 记录源帧的完整元数据、归一化后的曝光和输出色彩空间，便于
跨机器复核。加 `-preserve` 可保留各帧原本的曝光，只做传递函数和基色恢复。

## Go API

```go
pkg, err := shotpack.DemoPackage(640, 360)
err = pkg.Write("screenshot-package")

loaded, err := shotpack.LoadPackage("screenshot-package")
linear, err := loaded.Frames[0].SceneLinear()
restored, err := loaded.Frames[0].RestoreDisplay(shotpack.DisplayOptions{
    ReferenceEV:      0,
    OutputColorSpace: shotpack.SRGBColorSpace(),
})
err = shotpack.WritePPM(file, restored.PPM)
```

`LoadPackage` 会校验清单、文件 basename、PPM 尺寸和 max value；尺寸或位深与
JSON 不一致时拒绝读入，而不是尝试修补。

## 验证

```bash
go test ./...
go test ./... -race
```

测试覆盖 8/16 位 PPM、路径穿越拒绝、双曝光包往返、传递函数与曝光元数据
确实参与恢复、以及 sRGB/Display P3 基色矩阵往返。
