package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// DrawRecord describes one draw call in the recorded draw order.
type DrawRecord struct {
	Seq       int     `json:"seq"`
	Instance  string  `json:"instance"`
	Material  string  `json:"material"`
	DepthKey  float64 `json:"depth_key"`
	Triangles int     `json:"triangles"`
	Pixels    int     `json:"pixels"`
}

// Frame is the render output: pixels plus a per-pixel provenance map.
type Frame struct {
	Img       *image.RGBA
	Coverage  []int32 // per pixel: draw-call seq that won the z-buffer, -1 = background
	DrawOrder []DrawRecord
	Width     int
	Height    int
}

var cubeVerts = []Vec3{
	{-0.5, -0.5, -0.5}, {0.5, -0.5, -0.5}, {0.5, 0.5, -0.5}, {-0.5, 0.5, -0.5},
	{-0.5, -0.5, 0.5}, {0.5, -0.5, 0.5}, {0.5, 0.5, 0.5}, {-0.5, 0.5, 0.5},
}

// 12 triangles, CCW faces.
var cubeTris = [][3]int{
	{0, 3, 2}, {0, 2, 1}, // back
	{4, 5, 6}, {4, 6, 7}, // front
	{0, 1, 5}, {0, 5, 4}, // bottom
	{3, 7, 6}, {3, 6, 2}, // top
	{1, 2, 6}, {1, 6, 5}, // right
	{0, 4, 7}, {0, 7, 3}, // left
}

// Render draws the scene deterministically: instances are sorted by
// view-space depth (far to near) with instance ID as a stable tie-break,
// then rasterized into a z-buffer.
func Render(scene *Scene) *Frame {
	w, h := scene.Width, scene.Height
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{24, 26, 30, 255}
	for i := 0; i < w*h; i++ {
		img.Pix[i*4+0] = bg.R
		img.Pix[i*4+1] = bg.G
		img.Pix[i*4+2] = bg.B
		img.Pix[i*4+3] = 255
	}
	coverage := make([]int32, w*h)
	zbuf := make([]float64, w*h)
	for i := range coverage {
		coverage[i] = -1
		zbuf[i] = math.Inf(1)
	}

	cam := scene.Camera
	view := Mat4LookAt(cam.Eye, cam.Target, cam.Up)
	proj := Mat4Perspective(cam.FovY, float64(w)/float64(h), cam.Near, cam.Far)
	vp := Mat4Mul(proj, view)
	light := scene.LightDir.Normalize()

	type drawCall struct {
		inst  Instance
		depth float64
	}
	calls := make([]drawCall, 0, len(scene.Instances))
	for _, inst := range scene.Instances {
		center := view.MulPoint(inst.Position)
		calls = append(calls, drawCall{inst, -center.Z})
	}
	sort.SliceStable(calls, func(i, j int) bool {
		if calls[i].depth != calls[j].depth {
			return calls[i].depth > calls[j].depth
		}
		return calls[i].inst.ID < calls[j].inst.ID
	})

	frame := &Frame{Img: img, Coverage: coverage, Width: w, Height: h}
	for seq, call := range calls {
		inst := call.inst
		model := Mat4Mul(Mat4Translate(inst.Position),
			Mat4Mul(Mat4RotateY(inst.RotY),
				Mat4Mul(Mat4RotateX(inst.RotX), Mat4Scale(inst.Scale))))
		mvp := Mat4Mul(vp, model)

		world := make([]Vec3, len(cubeVerts))
		clip := make([]Vec3, len(cubeVerts))
		for i, v := range cubeVerts {
			world[i] = model.MulPoint(v)
			clip[i] = mvp.MulPoint(v)
		}
		mat := scene.material(inst.Material)
		pixels := 0
		for _, tri := range cubeTris {
			normal := world[tri[1]].Sub(world[tri[0]]).
				Cross(world[tri[2]].Sub(world[tri[0]])).Normalize()
			ndotl := normal.Dot(light.Scale(-1))
			if ndotl < 0 {
				ndotl = 0
			}
			intensity := mat.Ambient + mat.Diffuse*ndotl
			col := color.RGBA{
				clamp8(float64(mat.Color[0]) * intensity),
				clamp8(float64(mat.Color[1]) * intensity),
				clamp8(float64(mat.Color[2]) * intensity),
				255,
			}
			p0 := toScreen(clip[tri[0]], w, h)
			p1 := toScreen(clip[tri[1]], w, h)
			p2 := toScreen(clip[tri[2]], w, h)
			pixels += rasterize(img, zbuf, coverage, w, h, p0, p1, p2, col, int32(seq))
		}
		frame.DrawOrder = append(frame.DrawOrder, DrawRecord{
			Seq:       seq,
			Instance:  inst.ID,
			Material:  inst.Material,
			DepthKey:  call.depth,
			Triangles: len(cubeTris),
			Pixels:    pixels,
		})
	}
	return frame
}

type screenPt struct {
	x, y, z float64
}

func toScreen(clip Vec3, w, h int) screenPt {
	return screenPt{
		x: (clip.X + 1) * 0.5 * float64(w),
		y: (1 - clip.Y) * 0.5 * float64(h),
		z: clip.Z,
	}
}

func clamp8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// rasterize fills one triangle with a z-buffer test and records coverage.
// Edge functions use float64 exclusively, so results are reproducible.
func rasterize(img *image.RGBA, zbuf []float64, cov []int32, w, h int,
	p0, p1, p2 screenPt, col color.RGBA, seq int32) int {
	minX := int(math.Floor(math.Min(p0.x, math.Min(p1.x, p2.x))))
	maxX := int(math.Ceil(math.Max(p0.x, math.Max(p1.x, p2.x))))
	minY := int(math.Floor(math.Min(p0.y, math.Min(p1.y, p2.y))))
	maxY := int(math.Ceil(math.Max(p0.y, math.Max(p1.y, p2.y))))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX > w-1 {
		maxX = w - 1
	}
	if maxY > h-1 {
		maxY = h - 1
	}
	area := edge(p0, p1, p2.x, p2.y)
	if area == 0 {
		return 0
	}
	written := 0
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := edge(p1, p2, px, py)
			w1 := edge(p2, p0, px, py)
			w2 := edge(p0, p1, px, py)
			if (w0 >= 0 && w1 >= 0 && w2 >= 0) || (w0 <= 0 && w1 <= 0 && w2 <= 0) {
				z := (w0*p0.z + w1*p1.z + w2*p2.z) / area
				idx := y*w + x
				if z < zbuf[idx] {
					zbuf[idx] = z
					cov[idx] = seq
					off := idx * 4
					img.Pix[off+0] = col.R
					img.Pix[off+1] = col.G
					img.Pix[off+2] = col.B
					img.Pix[off+3] = 255
					written++
				}
			}
		}
	}
	return written
}

func edge(a, b screenPt, x, y float64) float64 {
	return (x-a.x)*(b.y-a.y) - (y-a.y)*(b.x-a.x)
}
