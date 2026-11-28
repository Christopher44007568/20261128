# 20261128

Repository initialized for 20261128.

## statelab：渲染 pass 状态泄漏演示

纯 Go 标准库实现的微型软件光栅器，演示两个 pass 之间的固定功能状态
（scissor、blend、stencil）如何泄漏并只污染特定像素。

### 场景

- `pass 1` 结束时故意保留 `scissor=(20,20)-(80,60)` 与 `blend=alpha`。
- `pass 2` 的入口契约要求关闭 scissor、关闭 blend，并启用 stencil 测试。
- 正常变体重置完整入口状态；泄漏变体只恢复 stencil，保留 scissor 与 blend 污染。
- 每个 pass 的入口、结束状态和颜色/stencil 指纹都会记录到状态快照。

### 诊断

- 首个错误像素 `(10,6)` 通过单状态对照回指 `render_state.scissor.enabled`
  与 `render_state.scissor.rect`。
- 混合污染证人像素 `(40,30)` 回指 `render_state.blend.mode`。
- 修复不重画整帧：只把 pass2 损伤矩形恢复到 pass2 入口检查点，再在该矩形内
  回放同一批 pass2 命令；损伤区外像素保持不变。

### 运行

```sh
go run .
go test ./...
```

产物：

- `artifacts/normal.ppm`：入口状态符合契约的正常画面。
- `artifacts/leak.ppm`：scissor 与 blend 泄漏后的稀疏错误画面。
- `artifacts/fixed.ppm`：定点恢复后的画面，像素数据与 normal 完全一致。
