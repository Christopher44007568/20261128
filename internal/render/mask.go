package render

import (
	"image/color"
	"math"

	"rocklod/internal/geom"
)

type Mask struct {
	W, H  int
	Pix   []uint8
	Count int
}

func RenderSilhouette(mesh *geom.Mesh, camera Camera, w, h int) Mask {
	mask := Mask{W: w, H: h, Pix: make([]uint8, w*h)}
	if mesh == nil {
		return mask
	}
	projected := make([]geom.Vec2, len(mesh.Vertices))
	valid := make([]bool, len(mesh.Vertices))
	for i, v := range mesh.Vertices {
		p, _, ok := camera.Project(v, w, h)
		projected[i] = p
		valid[i] = ok
	}
	for i := 0; i+2 < len(mesh.Indices); i += 3 {
		a, b, c := mesh.Indices[i], mesh.Indices[i+1], mesh.Indices[i+2]
		if !valid[a] || !valid[b] || !valid[c] {
			continue
		}
		fillMaskTriangle(&mask, projected[a], projected[b], projected[c])
	}
	for _, v := range mask.Pix {
		if v != 0 {
			mask.Count++
		}
	}
	return mask
}

func fillMaskTriangle(mask *Mask, a, b, c geom.Vec2) {
	denom := (b.Y-c.Y)*(a.X-c.X) + (c.X-b.X)*(a.Y-c.Y)
	if math.Abs(denom) < 1e-9 {
		return
	}
	minX := int(math.Floor(math.Min(a.X, math.Min(b.X, c.X))))
	maxX := int(math.Ceil(math.Max(a.X, math.Max(b.X, c.X))))
	minY := int(math.Floor(math.Min(a.Y, math.Min(b.Y, c.Y))))
	maxY := int(math.Ceil(math.Max(a.Y, math.Max(b.Y, c.Y))))
	minX, maxX = clampInt(minX, 0, mask.W-1), clampInt(maxX, 0, mask.W-1)
	minY, maxY = clampInt(minY, 0, mask.H-1), clampInt(maxY, 0, mask.H-1)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			l0 := ((b.Y-c.Y)*(px-c.X) + (c.X-b.X)*(py-c.Y)) / denom
			l1 := ((c.Y-a.Y)*(px-c.X) + (a.X-c.X)*(py-c.Y)) / denom
			l2 := 1 - l0 - l1
			if l0 >= -1e-5 && l1 >= -1e-5 && l2 >= -1e-5 {
				mask.Pix[y*mask.W+x] = 1
			}
		}
	}
}

type SilhouetteDiff struct {
	IoU          float64
	Error        float64
	UnionPixels  int
	RefOnly      int
	LODOnly      int
	Intersection int
}

func CompareSilhouettes(ref, lod Mask) SilhouetteDiff {
	n := len(ref.Pix)
	if len(lod.Pix) < n {
		n = len(lod.Pix)
	}
	var diff SilhouetteDiff
	for i := 0; i < n; i++ {
		r, l := ref.Pix[i] != 0, lod.Pix[i] != 0
		switch {
		case r && l:
			diff.Intersection++
			diff.UnionPixels++
		case r:
			diff.RefOnly++
			diff.UnionPixels++
		case l:
			diff.LODOnly++
			diff.UnionPixels++
		}
	}
	if diff.UnionPixels > 0 {
		diff.IoU = float64(diff.Intersection) / float64(diff.UnionPixels)
		diff.Error = 1 - diff.IoU
	}
	return diff
}

func DiffImage(ref, lod Mask, scale int) *Canvas {
	if scale < 1 {
		scale = 1
	}
	img := NewCanvas(ref.W*scale, ref.H*scale, color.RGBA{R: 11, G: 17, B: 21, A: 255})
	overlap := color.RGBA{R: 147, G: 159, B: 155, A: 255}
	refOnly := color.RGBA{R: 73, G: 210, B: 225, A: 255}
	lodOnly := color.RGBA{R: 226, G: 95, B: 153, A: 255}
	for y := 0; y < ref.H; y++ {
		for x := 0; x < ref.W; x++ {
			i := y*ref.W + x
			r, l := ref.Pix[i] != 0, lod.Pix[i] != 0
			var col color.RGBA
			switch {
			case r && l:
				col = overlap
			case r:
				col = refOnly
			case l:
				col = lodOnly
			default:
				continue
			}
			for sy := 0; sy < scale; sy++ {
				for sx := 0; sx < scale; sx++ {
					img.Set(x*scale+sx, y*scale+sy, col)
				}
			}
		}
	}
	return img
}

func DrawMaskOutline(img *Canvas, mask Mask, col color.RGBA, alpha float64) {
	w, h := img.W, img.H
	if mask.W != w || mask.H != h {
		return
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if mask.Pix[y*w+x] == 0 {
				continue
			}
			edge := x == 0 || y == 0 || x == w-1 || y == h-1
			if !edge {
				edge = mask.Pix[y*w+x-1] == 0 || mask.Pix[y*w+x+1] == 0 ||
					mask.Pix[(y-1)*w+x] == 0 || mask.Pix[(y+1)*w+x] == 0
			}
			if edge {
				img.Blend(x, y, col, alpha)
			}
		}
	}
}
