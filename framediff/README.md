# framediff

Deterministic frame recorder and differ, implemented with the Go standard
library only (no external dependencies).

Two frames that look identical can still differ in draw order or resource
versions. `framediff` records the camera, instances, materials, draw order
and a SHA-256 pixel hash for every render, and compares two runs to produce
a side-by-side image, a provenance table and a first-divergence marker.

## Commands

```sh
go build -o framediff .

./framediff demo    -out scene.json        # write the default scene
./framediff render  -scene scene.json -out runA/
./framediff verify  -scene scene.json -runs 3
./framediff compare -a runA -b runB -out cmp/
```

## Render run artifacts

Each `render` writes a run directory:

- `frame.png` — the rendered frame
- `record.json` — camera, light, materials, instances, draw order
  (per draw call: instance, material, depth key, triangle count, pixels
  written), scene hash and pixel hash
- `coverage.bin` — per-pixel provenance (int32 LE): which draw call won
  the z-buffer at each pixel, `-1` for background

## Compare output

`compare` loads two run directories (verifying each `frame.png` against its
recorded pixel hash) and writes:

- `sidebyside.png` — panels `A | B | diff heatmap`, with a red crosshair
  at the first diverging pixel (row-major order) on every panel
- `report.md` — hashes, recorded-field equality (camera / light /
  materials / instances / draw order), draw-order table, first-divergence
  details (pixel, colors, owning draw call per side) and a provenance
  table of differing pixels per draw call

## Determinism

Rendering uses float64 math only, a stable draw-order sort (view-space
depth, then instance ID) and no time/randomness, so repeated runs of the
same scene produce identical pixel hashes (`verify` checks this). Any
scene parameter change alters the scene hash and re-renders the affected
regions; the provenance map attributes every differing pixel to the draw
call that produced it.

## Tests

```sh
go test ./...
```

Covers hash determinism, camera/material parameter sensitivity, regional
confinement of material changes, save/load round-trip and identical-run
comparison.
