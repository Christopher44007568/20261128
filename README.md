# Scene Pack Renderer

一个只用 Go 标准库实现的轻量场景包渲染器。场景清单引用相机、模型和材质；资源解析顺序固定，失败资源会在画面中显示可读占位、资源引用和来源路径。

## 运行

```bash
go run ./cmd/scenerender -examples examples -out renders
```

生成：

- `renders/normal.png`：全部资源正常解析。
- `renders/missing-material.png`：材质缺失，模型使用洋红色危险条纹占位。
- `renders/missing-model.png`：模型缺失，位置显示橙色线框占位体。
- `renders/report.json`：每个资源的解析来源、全部精确候选路径和失败原因。

单包渲染：

```bash
go run ./cmd/scenerender \
  -scene examples/missing-material/scene.json \
  -out renders/one.png \
  -report renders/one.json
```

## 解析顺序

每个清单引用严格按以下顺序解析，命中即停止：

1. 显式覆盖：清单中的 `overrides`，再叠加 CLI `-override`（同名键由 CLI 覆盖）。
2. 清单所在目录：`<manifest-dir>/<reference>`。
3. 搜索目录：依次尝试每个目录下的完整引用 `<search-dir>/<reference>`。

相对搜索目录以清单目录为基准。绝对引用只尝试该绝对路径。覆盖目标可以是绝对路径，也可以是相对清单目录的路径。

覆盖键可写成普通引用，也可写成 `kind:reference` 以只影响某一类资源：

```bash
go run ./cmd/scenerender \
  -scene examples/normal/scene.json \
  -out renders/normal-cli.png \
  -search ../shared \
  -override material:materials/graphite.json=overrides/graphite-live.json
```

可重复使用 `-search` 与 `-override`。CLI 搜索目录追加在清单 `searchDirs` 之后。

## 失败语义

- 显式覆盖一旦设置就具有终止性：覆盖目标不存在或不是普通文件时直接失败，不再尝试清单目录或搜索目录。
- 引用中的目录部分永不丢弃。例如 `models/robot.json` 不会命中搜索目录中的裸文件 `robot.json`。
- 文件存在但 JSON 无效时同样视为该资源失败，不会改用其他同名或同引用文件。
- 模型失败：在该对象位置渲染橙色线框占位体，并标注 `MISSING MODEL` 与来源引用。
- 材质失败：模型继续渲染，但使用洋红色危险条纹占位材质，并标注 `MISSING MATERIAL` 与来源引用。
- 相机失败：使用安全默认相机完成渲染，诊断面板列出相机失败。
- 所有失败都进入画面诊断面板和 JSON 报告；完整候选列表保存在报告里。

## 清单格式

```json
{
  "name": "normal",
  "camera": "camera.json",
  "searchDirs": ["../shared"],
  "overrides": {
    "materials/graphite.json": "overrides/graphite-live.json"
  },
  "width": 960,
  "height": 540,
  "objects": [
    {
      "id": "core",
      "model": "models/block.json",
      "material": "materials/cyan.json",
      "position": [0, 0.62, 0],
      "rotation": [0, 28, 0],
      "scale": [1.15, 1.15, 1.15]
    }
  ]
}
```

`width`、`height`、`rotation`、`scale` 可省略；省略宽高时使用 `960x540`，省略缩放分量时使用 `1`。旋转单位为度，顺序为 X、Y、Z。

相机：

```json
{
  "position": [5, 3.4, 7],
  "target": [0, 1.05, 0],
  "up": [0, 1, 0],
  "fov": 43
}
```

材质：

```json
{
  "name": "cyan",
  "baseColor": [0.08, 0.72, 0.86],
  "specular": 0.55,
  "checker": false
}
```

模型由顶点和三角形索引组成：

```json
{
  "name": "block",
  "vertices": [[-0.5, 0, -0.5], [0.5, 0, -0.5], [0.5, 1, -0.5]],
  "triangles": [{"vertices": [0, 1, 2]}]
}
```

## 示例包

- `examples/normal`：同时覆盖相对路径（相机、模型）、搜索目录（共享模型和材质）与显式覆盖（石墨材质）。
- `examples/missing-material`：引用 `materials/glass.json`，但 `decoys/glass.json` 只有同名裸文件；渲染必须失败为材质占位，且候选列表中不能出现该裸文件。
- `examples/missing-model`：引用 `models/robot.json`，但 `decoys/robot.json` 只有同名裸文件；渲染必须失败为模型占位。

## 验证

```bash
go test ./...
go vet ./...
```

测试覆盖解析优先级、覆盖失效终止、搜索目录顺序、目录部分不被丢弃、三类示例包加载及渲染。
