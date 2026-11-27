# 20261128

Repository initialized for 20261128.

## Film Grain (Go standard library only)

Film-grain renderer with luminance-modulated amplitude, a temporally
correlated seed, and per-channel differences. No graphics SDK, no
external dependencies (`image`, `image/png`, `math` only).

### How it works

- **Temporal seed** (`grain.go`): the pattern index is `frame / grainHold`
  (hold = 6 frames) with a smoothstep crossfade between holds, so
  consecutive frames are ~0.997 correlated instead of flickering like
  white noise. A coarse value-noise octave adds film-like clumping.
- **Luminance modulation**: amplitude peaks in lower midtones and is
  attenuated in deep blacks and blown highlights, with a floor so
  shadows keep visible texture.
- **Channel differences**: each RGB channel gets an independent noise
  draw and its own amplitude (R 1.0 / G 0.85 / B 1.25).
- **Readability**: a luminance-gradient edge map suppresses grain on
  high-contrast edges (text strokes), so text stays crisp.
- **Clean toggle**: the source image is never mutated; `-grain=false`
  (or `applyGrain(..., false)`) returns a pixel-identical copy.

### Usage

```sh
go run . -out out            # render all demo images
go run . -out out -grain=false   # clean reference only
go test ./...                # determinism, coherence, clean-toggle tests
```

### Outputs

- `out/static.png` — static frame with grain
- `out/highlight_f00..f02.png` — moving-highlight sequence (temporal coherence)
- `out/shadow_zoom.png` / `out/shadow_zoom_clean.png` — 4x magnified shadow crop, grained vs clean
- `out/clean.png` — grain disabled, identical to the source frame
