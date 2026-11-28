# 20261128

World-space surface weathering pipeline in pure Go (standard library only).

It generates a welded cabinet mesh whose six faces live in separate UV
islands, then evaluates three aging masks entirely from **world-space** data so
the patterns never break at UV seams:

- `wear` — broad fBm surface wear plus fine grain.
- `rain` — gravity-directed vertical streaks; horizontal surfaces receive none.
- `chipping` — paint loss on convex edges derived from Laplacian curvature.

## Why naive texturing breaks

Sampling noise from UV coordinates is independent per island, so the two sides
of a welded edge draw unrelated values and the pattern tears at the seam. The
included `uv_mask_naive_reference.png` reproduces that broken baseline. Every
production mask here is instead a pure function of world position plus an
interpolated surface normal / curvature, which is identical on both sides of
the seam. See `TestSeamContinuity` and `TestBakeSeamContinuity`.

## Design

- `internal/mesh` — cabinet builder with welded positions but per-corner UVs
  (the box edges are therefore real UV seams); area-weighted normals and a
  uniform Laplacian curvature computed from deterministic sorted adjacency.
- `internal/noise` — deterministic lattice value noise and fBm, sampled in
  world coordinates with optional per-axis anisotropy for streaks.
- `internal/weathering` — the three masks. Rain uses a vertically stretched
  field, per-column flow start/length parameters, a smooth column-weight ramp,
  and a face-normal verticality gate (`1 - |N.y|`) so up/down faces stay dry.
- `internal/render` — dependency-free triangle rasterizer with a depth buffer
  and perspective-correct interpolation, a UV baker, and the naive reference.
  Flat face normals drive surface classification; smooth normals drive lighting.
- `cmd/weather` — assembles the scene and writes all PNGs.

## Run

```sh
go run ./cmd/weather -out artifacts -size 800 -bake 512
go test ./...
```

Flags: `-out` output directory, `-size` render resolution, `-bake` UV texture
resolution, `-seed` deterministic seed.

## Outputs (in `artifacts/`)

| File | Meaning |
| --- | --- |
| `model_clean.png` | New/undamaged painted cabinet. |
| `model_aged.png` | Aged cabinet combining all three masks. |
| `mask_wear.png` | Mask visualization: R=wear, G=rain, B=chipping. |
| `uv_mask_worldspace.png` | Total mask baked into UV space (seam-continuous). |
| `uv_mask_wear.png` / `uv_mask_rain.png` / `uv_mask_chipping.png` | Per-channel UV bakes. |
| `uv_mask_naive_reference.png` | UV-local noise baseline showing seam breaks. |

No third-party modules are used; there is no `go.sum`.
