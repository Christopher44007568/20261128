# Frustum Culling Diagnostic

A dependency-free Go tool that reproduces and diagnoses the "many hidden
objects but the final image still has holes" frustum-culling failure. It runs
a deterministic scene through two cullers, classifies every cull against an
exact ground-truth test, and emits overlaid metrics, a path-continuity view,
and an error-object list.

Standard library only; no third-party components are installed.

## Run

```sh
go test ./...
go run ./cmd/frustumdiag -out reports -margin 0.35
```

`-margin` sets the conservative guard band in world units (default `0.35`).

## The two cullers

- `naive-center`: culls a box when its **center** is outside any plane. Cheap,
  but false-culls large or boundary boxes whose center is outside while the
  box still overlaps the frustum.
- `conservative-aabb`: culls only when the **entire box** is provably beyond a
  plane, expanded by a guard-band margin. Boundary boxes are retained on
  purpose; over-retention is safe, false culls produce visible holes.

Ground truth is an exact AABB-vs-frustum Separating Axis Theorem test in
`internal/frustum/cull.go`. A cull of a box that the SAT test says intersects
is a **false cull**.

## Why total count is the wrong metric

The naive culler reports more objects hidden (lower kept count) yet loses
screen coverage. The report therefore overlays four quantities per frame on
one shared frame axis — candidates, ground-truth visible, false culls, and
screen coverage — and additionally measures **hole coverage**: truth-visible
screen grid cells that a culler dropped. The conservative culler trades a
small amount of safe guard-band over-retention for zero holes.

## Artifacts (`reports/`)

- `overlay_chart.svg` — candidates, visibility, false culls, and coverage on
  one frame axis (dual left/right scales).
- `path_continuity.svg` — top-down camera path; red markers size by the number
  of naive false culls at each frame.
- `frame_view.svg` — worst frame's screen: green cells correctly visible, red
  cells are holes from naive false culls.
- `report.md` — summary, a per-object/per-frame continuity matrix
  (`#` kept, `!` falsely culled, `.` outside), and the error-object table.
- `report.html` — standalone page with all three SVGs inlined and the summary.
- `frame_metrics.csv` — one row per frame with every overlaid metric.
- `error_objects.csv` — one row per false-cull event with violating plane and
  the screen rectangle the object would have occupied.
- `object_summary.csv` — false-cull counts and frame spans per object.

## Layout

- `internal/geom` — vectors, AABBs, planes, camera/frustum construction.
- `internal/frustum` — naive, conservative, and exact SAT tests plus screen
  projection and coverage-grid rasterization.
- `internal/sim` — deterministic scene, curved camera path, per-frame runner.
- `internal/report` — CSV, Markdown, SVG, and HTML writers.
- `cmd/frustumdiag` — CLI entry point.
