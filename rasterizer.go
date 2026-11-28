package main

import (
	"image"
	"math"
)

// Batch is a single draw call. All instances in one batch share one material.
type Batch struct {
	Material  int
	Instances []Instance
}

// RenderConfig controls how a frame is produced.
type RenderConfig struct {
	// UseBatchColors shades every covered pixel with a stable per-batch color.
	UseBatchColors bool
	// DepthTest keeps correct occlusion. The unsafe path turns it off.
	DepthTest bool
}

// FrameStats captures batch, triangle and pixel-coverage statistics.
type FrameStats struct {
	DrawCalls           int      `json:"drawCalls"`
	Batches             int      `json:"batches"`
	Instances           int      `json:"instances"`
	TrianglesSubmitted  int      `json:"trianglesSubmitted"`
	TrianglesRasterized int      `json:"trianglesRasterized"`
	CoveredPixels       int      `json:"coveredPixels"`
	CoverageRatio       float64  `json:"coverageRatio"`
	ShadedPixels        int      `json:"shadedPixels"`
	Overdraw            float64  `json:"overdraw"`
	MaxOverdraw         int      `json:"maxOverdraw"`
	Bounds              PixelBox `json:"bounds"`
}

// PixelBox is an inclusive screen-space bounding box of shaded pixels.
type PixelBox struct {
	MinX int `json:"minX"`
	MinY int `json:"minY"`
	MaxX int `json:"maxX"`
	MaxY int `json:"maxY"`
}

// Renderer is a small fixed-resolution software rasterizer.
type Renderer struct {
	cam       Camera
	meshes    map[string]Mesh
	materials []Material

	fb       *image.RGBA
	depth    []float64
	overdraw []uint16

	shaded  int
	covered map[int]struct{}
	bounds  PixelBox
	stats   FrameStats
}

func NewRenderer(cam Camera, meshes []Mesh, materials []Material) *Renderer {
	byName := make(map[string]Mesh, len(meshes))
	for _, mesh := range meshes {
		byName[mesh.Name] = mesh
	}
	n := cam.Width * cam.Height
	r := &Renderer{
		cam:       cam,
		meshes:    byName,
		materials: materials,
		fb:        image.NewRGBA(image.Rect(0, 0, cam.Width, cam.Height)),
		depth:     make([]float64, n),
		overdraw:  make([]uint16, n),
		covered:   make(map[int]struct{}),
		bounds:    PixelBox{MinX: cam.Width, MinY: cam.Height, MaxX: -1, MaxY: -1},
	}
	for i := range r.depth {
		r.depth[i] = math.Inf(1)
		r.fb.Pix[i*4+3] = 255
		rgb := cam.Background
		r.fb.Pix[i*4] = rgb[0]
		r.fb.Pix[i*4+1] = rgb[1]
		r.fb.Pix[i*4+2] = rgb[2]
	}
	return r
}

// Render executes the supplied batches in order and returns frame statistics.
func (r *Renderer) Render(batches []Batch, cfg RenderConfig) (*image.RGBA, FrameStats) {
	r.stats = FrameStats{Batches: len(batches), DrawCalls: len(batches), Bounds: r.bounds}
	for _, batch := range batches {
		r.stats.Instances += len(batch.Instances)
		for _, inst := range batch.Instances {
			mesh := r.meshes[inst.Mesh]
			world := r.transformVerts(mesh, inst)
			for _, tri := range mesh.Tris {
				r.stats.TrianglesSubmitted++
				if r.rasterTriangle(world[tri[0]], world[tri[1]], world[tri[2]], batch, cfg) {
					r.stats.TrianglesRasterized++
				}
			}
		}
	}

	r.stats.CoveredPixels = len(r.covered)
	r.stats.CoverageRatio = float64(r.stats.CoveredPixels) / float64(r.cam.Width*r.cam.Height)
	r.stats.ShadedPixels = r.shaded
	if r.stats.CoveredPixels > 0 {
		r.stats.Overdraw = float64(r.shaded) / float64(r.stats.CoveredPixels)
	}
	if r.bounds.MaxX < 0 {
		r.stats.Bounds = PixelBox{}
	} else {
		r.stats.Bounds = r.bounds
	}
	return r.fb, r.stats
}

func (r *Renderer) transformVerts(mesh Mesh, inst Instance) []Vec3 {
	out := make([]Vec3, len(mesh.Verts))
	for i, v := range mesh.Verts {
		out[i] = Vec3{
			X: inst.Center.X + v.X*inst.Half.X,
			Y: inst.Center.Y + v.Y*inst.Half.Y,
			Z: inst.Center.Z + v.Z*inst.Half.Z,
		}
	}
	return out
}

// edge evaluates a counter-clockwise edge function at a pixel center.
func edge(ax, ay, bx, by, px, py float64) float64 {
	return (px-ax)*(by-ay) - (py-ay)*(bx-ax)
}

func (r *Renderer) rasterTriangle(a, b, c Vec3, batch Batch, cfg RenderConfig) bool {
	ax, ay, az := r.cam.Project(a)
	bx, by, bz := r.cam.Project(b)
	cx, cy, cz := r.cam.Project(c)

	area := edge(ax, ay, bx, by, cx, cy)
	if area <= 0 {
		return false
	}

	minX := int(math.Floor(math.Min(math.Min(ax, bx), cx)))
	maxX := int(math.Ceil(math.Max(math.Max(ax, bx), cx))) - 1
	minY := int(math.Floor(math.Min(math.Min(ay, by), cy)))
	maxY := int(math.Ceil(math.Max(math.Max(ay, by), cy))) - 1
	minX = maxInt(minX, 0)
	maxX = minInt(maxX, r.cam.Width-1)
	minY = maxInt(minY, 0)
	maxY = minInt(maxY, r.cam.Height-1)

	color := r.materials[batch.Material].Color
	if cfg.UseBatchColors {
		color = BatchColor(batch.Material)
	}

	drew := false
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			sx := float64(px) + 0.5
			sy := float64(py) + 0.5
			w0 := edge(bx, by, cx, cy, sx, sy)
			w1 := edge(cx, cy, ax, ay, sx, sy)
			w2 := edge(ax, ay, bx, by, sx, sy)
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}

			inv := 1.0 / area
			lambda0 := w0 * inv
			lambda1 := w1 * inv
			depth := lambda0*az + lambda1*bz + (1-lambda0-lambda1)*cz

			idx := py*r.cam.Width + px
			if cfg.DepthTest && depth >= r.depth[idx] {
				continue
			}
			if cfg.DepthTest {
				r.depth[idx] = depth
			}

			off := idx * 4
			r.fb.Pix[off] = color[0]
			r.fb.Pix[off+1] = color[1]
			r.fb.Pix[off+2] = color[2]
			r.fb.Pix[off+3] = 255

			r.shaded++
			r.overdraw[idx]++
			if int(r.overdraw[idx]) > r.stats.MaxOverdraw {
				r.stats.MaxOverdraw = int(r.overdraw[idx])
			}
			r.covered[idx] = struct{}{}
			if px < r.bounds.MinX {
				r.bounds.MinX = px
			}
			if px > r.bounds.MaxX {
				r.bounds.MaxX = px
			}
			if py < r.bounds.MinY {
				r.bounds.MinY = py
			}
			if py > r.bounds.MaxY {
				r.bounds.MaxY = py
			}
			drew = true
		}
	}
	return drew
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
