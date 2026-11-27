# 20261128

Repository initialized for 20261128.

## Cube Shadow Renderer

Pure Go software renderer for a point-light cube shadow map. It uses only the
Go standard library and writes PNG files; there is no GPU, graphics SDK, or
third-party module.

### Algorithm

- Renders six radial depth views from the point light using ray/object
  intersection for spheres, axis-aligned boxes, and the indoor room shell.
- Selects a cube face from the dominant absolute axis and converts each light
  direction to face-local UV coordinates.
- Filters shadows in direction/tangent space: each PCF tap rebuilds a 3D
  direction, then reselects the cube face, so taps crossing a face edge route
  to the neighboring face instead of sampling the wrong edge.
- Uses the same filtered visibility factor for diffuse shading and specular
  highlights, preventing highlights and shadows from taking different paths at
  cube-face boundaries.
- Builds a seam heatmap from neighboring-face routing and radial depth
  disagreement around each texel.
- Detects when the light is inside a solid object. That case explicitly
  disables shadow-map sampling, keeps unshadowed ambient/diffuse lighting,
  marks the images with an amber fallback frame, and reports
  `fallback=on` on stdout.

### Run

```sh
go run . -out output/normal
go run . -inside -out output/inside
```

Optional flags are `-width`, `-height`, `-face`, `-zoom-face`, `-out`, and
`-inside`. Zoom faces are `0=+X`, `1=-X`, `2=+Y`, `3=-Y`, `4=+Z`, and `5=-Z`.

### Outputs

- `indoor_complete.png`: shaded full indoor view.
- `cube_six_views.png`: all six radial depth faces in a 3x2 atlas.
- `single_face_zoom.png`: enlarged +X depth face in the normal mode.
- `seam_heatmap.png`: six-face seam/depth-disagreement heatmap.

In fallback mode the same four paths are written, but shadow-map-specific
images are replaced by clearly marked fallback indicators rather than carrying
invalid depth data.

### Verification

```sh
go test ./... -count=1
go build ./...
```

Tests cover cube-face selection, pixel-direction round trips, cross-face
filtered visibility, the cross-face panel shadow, finite seam stress, output
creation, and light-inside-object fallback.
