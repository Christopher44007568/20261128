# sdftree — hierarchical sphere tracing of an SDF tree

Pure Go standard library. Renders a recursively generated tree of
tapered round-cone segments with sphere tracing accelerated by a BVH.

## Run

```sh
go build -o sdftree . && ./sdftree
go test ./...
```

Outputs (written to the working directory):

- `tree_full.png` — full tree with shadows
- `branch_zoom.png` — close-up of a thin peripheral branch
- `heatmap.png` — sphere-tracing step count per pixel
- `interior_exit.png` — camera inside the trunk; normals + exit depth

## Design

- **Exact SDF**: `sdf.go` evaluates the exact signed distance to
  round cones, so a step of size `d` never oversteps geometry —
  thin twigs and sharp edges survive.
- **Hierarchical distance bounds**: `bvh.go` stores per-node AABBs;
  `AABB.dist` is a conservative minimum distance bound used to prune
  subtrees during distance queries, keeping large empty-space steps
  cheap while leaves return exact distances.
- **Safe hit threshold**: `trace.go` uses a coarse threshold
  `eps(t) = EpsAbs + EpsRel*t` to detect candidates, then refines
  each candidate against the fixed safe `EpsAbs`. If the distance
  bottoms out and rises again, the candidate is a grazing near miss
  and the ray keeps marching — background is never reported as a hit.
- **Interior rays**: when the ray starts with negative SDF, the
  tracer marches the negated field and bisects the sign crossing to
  locate the exit surface.
