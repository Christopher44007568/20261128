package terrain

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
)

// RenderInitial writes the generated terrain without water overlay.
func (t *Terrain) RenderInitial(path string) error {
	img := t.heightImage(t.Initial, false)
	return writePNG(path, img)
}

// RenderEroded writes the post-erosion height field with its fixed drainage
// network. River segments are drawn as connected neighbor-to-neighbor lines.
func (t *Terrain) RenderEroded(path string) error {
	img := t.heightImage(t.Heights, true)
	return writePNG(path, img)
}

// RenderDropHeatmap writes a signed change map: red is erosion and blue is
// deposition, measured as initial height minus current height.
func (t *Terrain) RenderDropHeatmap(path string) error {
	img := t.dropHeatmap()
	return writePNG(path, img)
}

func (t *Terrain) heightImage(heights []float64, rivers bool) *image.RGBA {
	w, h := t.Config.Width, t.Config.Height
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	lo, hi := valueRange(t.Initial)
	span := math.Max(hi-lo, 1e-9)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			elevation := clamp01((heights[i] - lo) / span)
			shade := hillshade(heights, w, h, x, y)
			base := terrainPalette(elevation)
			light := 0.76 + 0.36*shade
			img.SetRGBA(x, y, color.RGBA{
				R: scaleColor(base.R, light),
				G: scaleColor(base.G, light),
				B: scaleColor(base.B, light),
				A: 255,
			})
		}
	}
	if rivers {
		t.drawRivers(img)
	}
	return img
}

func (t *Terrain) drawRivers(img *image.RGBA) {
	w := t.Config.Width
	for i, flow := range t.Accumulation {
		if flow < t.RiverThreshold || t.Flow.Receiver[i] < 0 {
			continue
		}
		x0, y0 := i%w, i/w
		r := int(t.Flow.Receiver[i])
		x1, y1 := r%w, r/w
		width := 1
		if flow >= t.RiverThreshold*10 {
			width = 2
		}
		if flow >= t.RiverThreshold*40 {
			width = 3
		}
		riverColor := color.RGBA{R: 23, G: 93, B: 218, A: 255}
		drawLine(img, x0, y0, x1, y1, width, riverColor)
	}
}

func (t *Terrain) dropHeatmap() *image.RGBA {
	w, h := t.Config.Width, t.Config.Height
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	diffs := make([]float64, len(t.Initial))
	for i := range diffs {
		diffs[i] = t.Initial[i] - t.Heights[i]
	}
	erosionScale := signedPercentile(diffs, 0.995, true)
	depositionScale := signedPercentile(diffs, 0.995, false)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			shade := hillshade(t.Heights, w, h, x, y)
			background := 242.0 - 12.0*shade
			base := color.RGBA{R: uint8(background), G: uint8(background - 2), B: uint8(background - 8), A: 255}
			img.SetRGBA(x, y, base)
			scale := erosionScale
			if diffs[i] < 0 {
				scale = depositionScale
			}
			normalized := math.Max(-1, math.Min(1, diffs[i]/scale))
			if math.Abs(normalized) < 1e-5 {
				continue
			}
			c := dropColor(normalized)
			alpha := math.Min(1, math.Sqrt(math.Abs(normalized))*1.35)
			img.SetRGBA(x, y, mixRGBA(base, c, alpha))
		}
	}
	return img
}

func valueRange(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}
	lo, hi := values[0], values[0]
	for _, v := range values[1:] {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	return lo, hi
}

func signedPercentile(values []float64, p float64, positive bool) float64 {
	selected := make([]float64, 0, len(values)/8)
	for _, v := range values {
		if positive && v > 0 {
			selected = append(selected, v)
		}
		if !positive && v < 0 {
			selected = append(selected, -v)
		}
	}
	if len(selected) == 0 {
		return 1e-9
	}
	sort.Float64s(selected)
	pos := int(math.Round(float64(len(selected)-1) * p))
	if selected[pos] < 1e-9 {
		return 1e-9
	}
	return selected[pos]
}

func hillshade(heights []float64, w, h, x, y int) float64 {
	left, right := heights[y*w+max(0, x-1)], heights[y*w+min(w-1, x+1)]
	up, down := heights[max(0, y-1)*w+x], heights[min(h-1, y+1)*w+x]
	nx, ny := (left-right)*95, (up-down)*95
	length := math.Sqrt(nx*nx + ny*ny + 1)
	lightLength := math.Sqrt(0.62*0.62 + 0.48*0.48 + 0.62*0.62)
	shade := (nx*-0.62 + ny*-0.48 + 0.62) / (length * lightLength)
	return math.Max(0, math.Min(1, shade))
}

func drawLine(img *image.RGBA, x0, y0, x1, y1, width int, c color.RGBA) {
	dx, dy := absInt(x1-x0), -absInt(y1-y0)
	sx, sy := -1, -1
	if x0 < x1 {
		sx = 1
	}
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	radius := width / 2
	for {
		drawDot(img, x0, y0, radius, c)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func drawDot(img *image.RGBA, x, y, radius int, c color.RGBA) {
	for oy := -radius; oy <= radius; oy++ {
		for ox := -radius; ox <= radius; ox++ {
			nx, ny := x+ox, y+oy
			if nx >= 0 && nx < img.Bounds().Dx() && ny >= 0 && ny < img.Bounds().Dy() {
				img.SetRGBA(nx, ny, c)
			}
		}
	}
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

func scaleColor(v uint8, shade float64) uint8 {
	n := int(math.Round(float64(v) * shade))
	if n < 0 {
		n = 0
	}
	if n > 255 {
		n = 255
	}
	return uint8(n)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
