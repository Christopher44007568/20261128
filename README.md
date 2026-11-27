# 20261128

Repository initialized for 20261128.

## Bloom (pure Go, no graphics SDK)

HDR bloom pipeline: soft-knee threshold -> mip downsample chain ->
energy-conserving tent upsample -> additive composite. The source
buffer is never mutated; disabling bloom returns a bit-identical copy.

- `go run .` renders `out/`: single light, light row (bloom on/off),
  energy error heat map, and 320p/1280p resolution-invariance pairs.
- `go test ./...` checks non-destructive bloom-off, upsample energy
  conservation, threshold rejection, and resolution-invariant halo
  radius.

Key files: `bloom.go` (pipeline), `hdr.go` (HDR buffer), `scene.go`
(lamp scenes in normalized units), `errormap.go` (round-trip energy
residual), `tonemap.go` (Reinhard + gamma PNG output).
