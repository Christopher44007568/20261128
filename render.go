package icecrack

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
)

// Renderer rasterizes the simulated world with one pixel per grid cell.
type Renderer struct {
	W *World
}

func NewRenderer(w *World) *Renderer { return &Renderer{W: w} }

type rgba struct{ r, g, b uint8 }

func mix(a, b rgba, t float64) rgba {
	return rgba{
		r: uint8(float64(a.r) + (float64(b.r)-float64(a.r))*t),
		g: uint8(float64(a.g) + (float64(b.g)-float64(a.g))*t),
		b: uint8(float64(a.b) + (float64(b.b)-float64(a.b))*t),
	}
}

var depthRamp = []rgba{
	{0xe8, 0xf4, 0xfb}, // shallowest: pale translucent blue
	{0x8f, 0xc7, 0xe8},
	{0x3f, 0x7f, 0xb8},
	{0x12, 0x3f, 0x73},
	{0x06, 0x17, 0x2e}, // deepest: near-black blue
}

func rampAt(t float64) rgba {
	t = clamp(t, 0, 1)
	seg := t * float64(len(depthRamp)-1)
	i := int(seg)
	if i >= len(depthRamp)-1 {
		return depthRamp[len(depthRamp)-1]
	}
	return mix(depthRamp[i], depthRamp[i+1], seg-float64(i))
}

func (r *Renderer) baseLandAndIce(img *image.RGBA) {
	w := r.W
	maxD := w.maxDist()
	for y := 0; y < w.N; y++ {
		for x := 0; x < w.N; x++ {
			k := idx(w.N, x, y)
			var c rgba
			switch {
			case !w.Lake.Inside[k]:
				c = rgba{0x5b, 0x4a, 0x3c} // frozen tundra / bank
			default:
				// Pale ice darkening slightly toward the lake centre.
				t := float64(w.Lake.Dist[k]) / float64(maxD)
				c = mix(rgba{0xd7, 0xea, 0xf2}, rgba{0xb6, 0xd7, 0xe8}, t)
			}
			img.SetRGBA(x, y, color.RGBA{c.r, c.g, c.b, 255})
		}
	}
}

// RenderSurface draws the ice sheet with cracks colored by their depth profile.
func (r *Renderer) RenderSurface() *image.RGBA {
	w := r.W
	img := image.NewRGBA(image.Rect(0, 0, w.N, w.N))
	r.baseLandAndIce(img)
	for k := 0; k < w.N*w.N; k++ {
		if !w.Crack[k] {
			continue
		}
		c := mix(rgba{0xbf, 0xe2, 0xf2}, rgba{0x04, 0x12, 0x2a}, w.Depth[k])
		img.SetRGBA(k%w.N, k/w.N, color.RGBA{c.r, c.g, c.b, 255})
	}
	r.drawShoreOutline(img)
	r.markJunctions(img, rgba{0xff, 0x5a, 0x2e})
	return img
}

// RenderDepthMap draws an isolated crack depth map: black outside cracks, with a
// blue ramp encoding penetration depth and a yellow marker for through-thickness cells.
func (r *Renderer) RenderDepthMap() *image.RGBA {
	w := r.W
	img := image.NewRGBA(image.Rect(0, 0, w.N, w.N))
	black := color.RGBA{0, 0, 0, 255}
	for k := 0; k < w.N*w.N; k++ {
		img.SetRGBA(k%w.N, k/w.N, black)
		if w.Crack[k] {
			c := rampAt(w.Depth[k])
			if w.Through[k] {
				c = rgba{0xff, 0xd2, 0x3f}
			}
			img.SetRGBA(k%w.N, k/w.N, color.RGBA{c.r, c.g, c.b, 255})
		}
	}
	r.drawShoreOutline(img)
	return img
}

// RenderFracture draws a zoomed local fracture around the densest junction.
// Fragments (remaining ice bounded by cracks) are shaded individually and the
// junction topology is highlighted.
func (r *Renderer) RenderFracture(halfWidth int) *image.RGBA {
	w := r.W
	cx, cy := w.densestJunction()
	size := 2*halfWidth + 1
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for dy := 0; dy < size; dy++ {
		for dx := 0; dx < size; dx++ {
			sx, sy := cx-halfWidth+dx, cy-halfWidth+dy
			var c rgba = rgba{0x2b, 0x24, 0x20}
			k := w.Lake.At(sx, sy)
			if k >= 0 && w.Lake.Inside[k] {
				if w.Crack[k] {
					c = rampAt(w.Depth[k])
				} else {
					// Distinct fragment tints reveal the local shattering.
					fx, fy := sx/4, sy/4
					shade := 0.82 + 0.18*hash2(fx, fy, 1234)
					base := rgba{0xd7, 0xea, 0xf2}
					c = rgba{uint8(float64(base.r) * shade),
						uint8(float64(base.g) * shade),
						uint8(float64(base.b) * shade)}
				}
			}
			img.SetRGBA(dx, dy, color.RGBA{c.r, c.g, c.b, 255})
		}
	}
	// Highlight junctions with a 5x5 block so the merge topology is legible.
	for dy := 0; dy < size; dy++ {
		for dx := 0; dx < size; dx++ {
			sx, sy := cx-halfWidth+dx, cy-halfWidth+dy
			k := w.Lake.At(sx, sy)
			if k >= 0 && w.Junction[k] {
				img.SetRGBA(dx, dy, color.RGBA{0xff, 0x6b, 0x35, 255})
				for _, off := range neighbor4 {
					ax, ay := dx+off.dx*2, dy+off.dy*2
					if ax >= 0 && ay >= 0 && ax < size && ay < size {
						img.SetRGBA(ax, ay, color.RGBA{0x40, 0x14, 0x08, 255})
					}
				}
			}
		}
	}
	return img
}

// markJunctions paints a 3x3 highlight over every branch merge.
func (r *Renderer) markJunctions(img *image.RGBA, mark rgba) {
	w := r.W
	for k := 0; k < w.N*w.N; k++ {
		if !w.Junction[k] {
			continue
		}
		x, y := k%w.N, k/w.N
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				nx, ny := x+dx, y+dy
				if nx < 0 || ny < 0 || nx >= w.N || ny >= w.N {
					continue
				}
				fill := mark
				if absInt(dx) == 2 || absInt(dy) == 2 {
					fill = rgba{0x40, 0x14, 0x08} // dark outline ring
				}
				img.SetRGBA(nx, ny, color.RGBA{fill.r, fill.g, fill.b, 255})
			}
		}
	}
}

// RenderCollision draws green for collidable ice, red for fully penetrated
// cells and grey for the bank.
func (r *Renderer) RenderCollision(coll *Collidable) *image.RGBA {
	w := r.W
	img := image.NewRGBA(image.Rect(0, 0, w.N, w.N))
	for k := 0; k < w.N*w.N; k++ {
		var c rgba
		switch {
		case !w.Lake.Inside[k]:
			c = rgba{0x55, 0x55, 0x55}
		case coll.Mask[k]:
			c = rgba{0x3f, 0xa6, 0x5a}
		default:
			c = rgba{0xd6, 0x3a, 0x3a}
		}
		img.SetRGBA(k%w.N, k/w.N, color.RGBA{c.r, c.g, c.b, 255})
	}
	r.drawShoreOutline(img)
	return img
}

// densestJunction returns the junction with the most crack neighbors.
func (w *World) densestJunction() (int, int) {
	bestK, bestN := -1, -1
	for k := 0; k < w.N*w.N; k++ {
		if !w.Junction[k] {
			continue
		}
		x, y := k%w.N, k/w.N
		count := 0
		for _, d := range neighbor4 {
			if nk := w.Lake.At(x+d.dx, y+d.dy); nk >= 0 && w.Crack[nk] {
				count++
			}
		}
		if count > bestN {
			bestN, bestK = count, k
		}
	}
	if bestK < 0 {
		return w.N / 2, w.N / 2
	}
	return bestK % w.N, bestK / w.N
}

// drawShoreOutline traces the lake polygon onto the image.
func (r *Renderer) drawShoreOutline(img *image.RGBA) {
	stroke := color.RGBA{0x2f, 0x26, 0x1e, 255}
	poly := r.W.Lake.Poly
	for i := 0; i < len(poly); i++ {
		a := poly[i]
		b := poly[(i+1)%len(poly)]
		drawLine(img, a, b, stroke)
	}
}

func drawLine(img *image.RGBA, a, b Point, c color.RGBA) {
	steps := int(math.Max(math.Abs(b.X-a.X), math.Abs(b.Y-a.Y))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(lerp(a.X, b.X, t) + 0.5)
		y := int(lerp(a.Y, b.Y, t) + 0.5)
		if x >= 0 && y >= 0 && x < img.Bounds().Dx() && y < img.Bounds().Dy() {
			img.SetRGBA(x, y, c)
		}
	}
}

// WritePNG encodes an image as PNG.
func WritePNG(w io.Writer, img image.Image) error {
	return png.Encode(w, img)
}
