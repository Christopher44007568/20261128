// Package upscale implements small, dependency-free 2x image upscalers with
// straight-alpha RGBA input, depth guidance, and coverage-preserving output.
package upscale

import (
	"image"
	"image/color"
	"math"
)

// Color is straight-alpha RGBA in the range [0, 1].
type Color struct {
	R float64
	G float64
	B float64
	A float64
}

// RGBA converts a Color to the standard library's 16-bit color type.
func (c Color) RGBA() (r, g, b, a uint32) {
	a = to16(c.A)
	return to16(c.R) * a / 65535, to16(c.G) * a / 65535, to16(c.B) * a / 65535, a
}

// Frame contains straight-alpha color and an optional depth guide. Smaller
// depth values are nearer to the camera. Depth is sampled independently from
// color so a foreground silhouette can remain a hard guide during filtering.
type Frame struct {
	Width  int
	Height int
	Pixels []Color
	Depth  []float64
}

// NewFrame allocates a transparent black frame and a zero-filled depth guide.
func NewFrame(width, height int) *Frame {
	if width < 0 || height < 0 {
		panic("upscale: negative frame dimensions")
	}
	n := width * height
	return &Frame{
		Width:  width,
		Height: height,
		Pixels: make([]Color, n),
		Depth:  make([]float64, n),
	}
}

// Index returns the flat pixel index at x, y.
func (f *Frame) Index(x, y int) int {
	return y*f.Width + x
}

// At returns the straight-alpha color at x, y.
func (f *Frame) At(x, y int) Color {
	return f.Pixels[f.Index(x, y)]
}

// Set stores the straight-alpha color at x, y.
func (f *Frame) Set(x, y int, c Color) {
	f.Pixels[f.Index(x, y)] = c
}

// DepthAt returns the depth guide at x, y.
func (f *Frame) DepthAt(x, y int) float64 {
	return f.Depth[f.Index(x, y)]
}

// SetDepth stores the depth guide at x, y.
func (f *Frame) SetDepth(x, y int, depth float64) {
	f.Depth[f.Index(x, y)] = depth
}

// Clone returns a deep copy of f.
func (f *Frame) Clone() *Frame {
	out := NewFrame(f.Width, f.Height)
	copy(out.Pixels, f.Pixels)
	copy(out.Depth, f.Depth)
	return out
}

// NRGBA returns an image suitable for encoding as a PNG. Colors are clamped
// and rounded once, after all filtering has happened in floating point.
func (f *Frame) NRGBA() *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, f.Width, f.Height))
	for i, c := range f.Pixels {
		j := 4 * i
		out.Pix[j+0] = to8(c.R)
		out.Pix[j+1] = to8(c.G)
		out.Pix[j+2] = to8(c.B)
		out.Pix[j+3] = to8(c.A)
	}
	return out
}

// FromNRGBA converts an image into a frame. All depth values are zero.
func FromNRGBA(src image.Image) *Frame {
	b := src.Bounds()
	f := NewFrame(b.Dx(), b.Dy())
	for y := 0; y < f.Height; y++ {
		for x := 0; x < f.Width; x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			if a == 0 {
				continue
			}
			f.Set(x, y, Color{
				R: float64(r) / float64(a),
				G: float64(g) / float64(a),
				B: float64(bl) / float64(a),
				A: float64(a) / 65535,
			})
		}
	}
	return f
}

// Bilinear sampling uses premultiplied color, then unpremultiplies once. That
// keeps fully transparent texels from contributing RGB and preserves alpha as
// fractional coverage instead of thresholding it.
func bilinear(f *Frame, sx, sy float64) Color {
	sx = clamp(sx, 0, float64(f.Width-1))
	sy = clamp(sy, 0, float64(f.Height-1))
	x0 := int(math.Floor(sx))
	y0 := int(math.Floor(sy))
	x1 := minInt(x0+1, f.Width-1)
	y1 := minInt(y0+1, f.Height-1)
	tx := sx - float64(x0)
	ty := sy - float64(y0)

	c00 := f.At(x0, y0)
	c10 := f.At(x1, y0)
	c01 := f.At(x0, y1)
	c11 := f.At(x1, y1)
	w00 := (1 - tx) * (1 - ty)
	w10 := tx * (1 - ty)
	w01 := (1 - tx) * ty
	w11 := tx * ty

	var pr, pg, pb, pa float64
	add := func(c Color, w float64) {
		pr += c.R * c.A * w
		pg += c.G * c.A * w
		pb += c.B * c.A * w
		pa += c.A * w
	}
	add(c00, w00)
	add(c10, w10)
	add(c01, w01)
	add(c11, w11)
	if pa <= 1e-12 {
		return Color{}
	}
	return Color{R: pr / pa, G: pg / pa, B: pb / pa, A: clamp(pa, 0, 1)}
}

func nearestDepth(f *Frame, sx, sy float64) float64 {
	x := int(math.Floor(clamp(sx, 0, float64(f.Width-1)) + 0.5))
	y := int(math.Floor(clamp(sy, 0, float64(f.Height-1)) + 0.5))
	x = minInt(maxInt(x, 0), f.Width-1)
	y = minInt(maxInt(y, 0), f.Height-1)
	return f.DepthAt(x, y)
}

func targetCoord(dst, scale int) float64 {
	return (float64(dst)+0.5)/float64(scale) - 0.5
}

func to8(v float64) uint8 {
	return uint8(math.Round(clamp(v, 0, 1) * 255))
}

func to16(v float64) uint32 {
	return uint32(math.Round(clamp(v, 0, 1) * 65535))
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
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

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

var _ color.Color = Color{}
