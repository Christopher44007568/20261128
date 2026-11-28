# 20261128

渲染资产打包工具：在预览阶段暴露缺失纹理、重复 ID 和循环依赖，输出带错误着色的
预览图和打包清单，并通过验收闸门阻止错误包被判为通过。全部逻辑使用 Go 标准库
（`encoding/json`、`image`、`image/png`、`crypto/sha256` 等），无第三方依赖。

## 目录结构

- `asset/`：资产领域模型（纹理、材质、网格、场景）与打包清单结构。
- `scan/`：依赖扫描器，输出诊断和逐节点预览标记。
- `preview/`：把扫描报告渲染成错误着色 PNG，并生成单元到问题来源的映射 JSON。
- `pack/`：打包（纹理 PNG、清单、SHA-256 校验和）与重新加载验收闸门。
- `fixtures/`：完整包、缺纹理包、循环引用包、重复 ID 包四套夹具。
- `cmd/assetpack/`：命令行入口。

## 预览阶段检测

扫描在打包前执行，三类问题都会落进诊断列表并标记到具体资产：

- `MISSING_TEXTURE`：材质未指定纹理，或引用了不存在的纹理 ID。
- `MISSING_REFERENCE`：网格/场景引用了不存在的材质、网格或父节点。
- `DUPLICATE_ID`：多个资产共用同一 ID。
- `CYCLIC_DEPENDENCY`：资产引用图或场景 parent 链中存在环，附具体环路。

## 错误着色预览

每个资产渲染为一个彩色单元，颜色直接指向问题来源，绝不为黑色；每个包底部带图例，
`preview.json` 记录每个单元的坐标、资产 ID、问题标记和十六进制颜色：

| 颜色 | 图案 | 含义 |
| --- | --- | --- |
| 绿色 `#2ea043` | 纯色 | 健康资产 |
| 洋红 `#d81bc4` | 棋盘格 | 缺失纹理 |
| 橙色 `#e68c1e` | 横条纹 | 缺失网格/材质/父节点引用 |
| 红色 `#dc2828` | 竖条纹 | 重复 ID |
| 紫色 `#783cc8` | 斜条纹 | 循环依赖 |

验收闸门会重新解码 `preview.png` 并逐单元比对颜色与标记，整图全黑或颜色不符都直接失败，
因此错误包不可能渲染成全黑后仍被判定通过。

## 打包清单

每个包目录包含：

- `manifest.json`：状态（`pass`/`fail`）、资产列表、诊断信息、文件 SHA-256 清单。
- `assets.json`、`textures/*.png`、`preview.png`、`preview.json`。

## 使用方式

```sh
# 生成完整包、缺纹理包、循环引用包三张对照
go run ./cmd/assetpack build --out dist

# 批量验收（错误包以非零退出码结束）
go run ./cmd/assetpack verify-all --out dist

# 单独验收一个包
go run ./cmd/assetpack verify dist/cycle-package

# 重复 ID 夹具单独构建（对照测试的一部分）
go run ./cmd/assetpack build --out dist duplicate-id
```

三张对照包的预期结果：

- `dist/complete-package`：无诊断，状态 `pass`，验收通过、退出码 0。
- `dist/missing-texture-package`：2 条缺纹理诊断，状态 `fail`，验收拒绝。
- `dist/cycle-package`：1 条 parent 环诊断，状态 `fail`，验收拒绝。

## 测试

```sh
go test -race -cover ./...
```

测试覆盖三类问题检测、颜色与标记一致性、全黑预览拒绝、颜色篡改拒绝、校验和篡改拒绝。
