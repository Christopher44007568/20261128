# 20261128

Repository initialized for 20261128.

## objtool

OBJ subset (v/vn/vt/f/usemtl) round-trip tool, Go standard library only.

```
go run . <input.obj> [outdir]   # outdir defaults to ./artifacts
```

- Parses `v`/`vt`/`vn`/`f`/`usemtl`; reports negative indices, duplicate
  vertices and faces without material item by item.
- Re-exports to `roundtrip.obj` (positive indices, vertices/normals and
  per-face materials preserved; face groups are material runs).
- Renders `original.png`, `reloaded.png` and a per-group color image
  `groups.png` with a built-in software rasterizer.
- Verifies the round trip: face count, topology, materials, groups and the
  rendered silhouette must be unchanged.

Try it with the bundled `sample.obj`, which intentionally contains negative
indices, duplicated corners and a face without material.
