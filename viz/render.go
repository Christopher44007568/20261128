// Package viz renders PLY point clouds and supplied-normal diagnostics using
// only the Go standard library.
package viz

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

	"plyviz/ply"
)

type RenderOptions struct {
	Width       int
	Height      int
	Projection  string
	PointRadius int
	Background  color.RGBA
}

func DefaultRenderOptions() RenderOptions {
	return RenderOptions{
		Width:       800,
		Height:      800,
		Projection:  "xy",
		PointRadius: 1,
		Background:  color.RGBA{R: 18, G: 20, B: 24, A: 255},
	}
}

type RenderStats struct {
	Projection string
	Plotted    int
	Skipped    int
	MinX       float64
	MaxX       float64
	MinY       float64
	MaxY       float64
}

type plane struct {
	name  string
	horiz int
	vert  int
	depth int
}

func validateRenderOptions(opt RenderOptions) (RenderOptions, error) {
	if opt.Width <= 0 || opt.Height <= 0 {
		return opt, errors.New("image dimensions must be positive")
	}
	if opt.Width > 16384 || opt.Height > 16384 {
		return opt, errors.New("image dimensions exceed 16384 pixels")
	}
	if opt.PointRadius < 0 {
		return opt, errors.New("point radius must be non-negative")
	}
	if opt.PointRadius > 32 {
		return opt, errors.New("point radius exceeds 32 pixels")
	}
	if opt.Background.A == 0 {
		opt.Background.A = 255
	}
	if opt.Projection == "" {
		opt.Projection = "xy"
	}
	return opt, nil
}

func choosePlane(name string, vertices []ply.Vertex) (plane, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "xy":
		return plane{name: "xy", horiz: 0, vert: 1, depth: 2}, nil
	case "xz":
		return plane{name: "xz", horiz: 0, vert: 2, depth: 1}, nil
	case "yz":
		return plane{name: "yz", horiz: 1, vert: 2, depth: 0}, nil
	case "auto":
		var sum [3]float64
		var count [3]int
		for _, v := range vertices {
			values := [3]float64{v.X, v.Y, v.Z}
			for i, value := range values {
				if isFinite(value) {
					sum[i] += value
					count[i]++
				}
			}
		}
		var mean [3]float64
		for i := range mean {
			if count[i] > 0 {
				mean[i] = sum[i] / float64(count[i])
			}
		}
		var variance [3]float64
		for _, v := range vertices {
			values := [3]float64{v.X, v.Y, v.Z}
			for i, value := range values {
				if isFinite(value) {
					d := value - mean[i]
					variance[i] += d * d
				}
			}
		}
		order := []int{0, 1, 2}
		for i := 0; i < len(order); i++ {
			for j := i + 1; j < len(order); j++ {
				if variance[order[j]] > variance[order[i]] {
					order[i], order[j] = order[j], order[i]
				}
			}
		}
		pair := map[[2]int]string{
			{0, 1}: "xy", {0, 2}: "xz", {1, 2}: "yz",
		}
		first, second := order[0], order[1]
		if first > second {
			first, second = second, first
		}
		return choosePlane(pair[[2]int{first, second}], vertices)
	default:
		return plane{}, fmt.Errorf("projection must be xy, xz, yz, or auto; got %q", name)
	}
}

func validatePositionMapping(m ply.Mapping) error {
	for _, role := range []ply.Role{ply.RoleX, ply.RoleY, ply.RoleZ} {
		if m.Roles[string(role)] == nil {
			return fmt.Errorf("missing required vertex property for %s", role)
		}
	}
	return nil
}

func validateGroup(m ply.Mapping, label string, roles ...ply.Role) (bool, error) {
	present := 0
	for _, role := range roles {
		if m.Roles[string(role)] != nil {
			present++
		}
	}
	if present == 0 {
		return false, nil
	}
	if present != len(roles) {
		return false, fmt.Errorf("incomplete %s field group: only %d of %d properties found", label, present, len(roles))
	}
	return true, nil
}

func vertexValue(v ply.Vertex, axis int) float64 {
	switch axis {
	case 0:
		return v.X
	case 1:
		return v.Y
	default:
		return v.Z
	}
}

func validPoint(v ply.Vertex) bool {
	return isFinite(v.X) && isFinite(v.Y) && isFinite(v.Z)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func boundsFor(vertices []ply.Vertex, p plane) (bounds [4]float64, count int) {
	bounds = [4]float64{math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)}
	for _, v := range vertices {
		if !validPoint(v) {
			continue
		}
		h := vertexValue(v, p.horiz)
		vert := vertexValue(v, p.vert)
		bounds[0] = math.Min(bounds[0], h)
		bounds[1] = math.Max(bounds[1], h)
		bounds[2] = math.Min(bounds[2], vert)
		bounds[3] = math.Max(bounds[3], vert)
		count++
	}
	return bounds, count
}

type projector struct {
	p       plane
	width   int
	height  int
	scale   float64
	minH    float64
	minV    float64
	offsetX float64
	offsetY float64
}

func newProjector(p plane, bounds [4]float64, width, height int) projector {
	margin := width / 50
	if height/50 < margin {
		margin = height / 50
	}
	if margin < 2 {
		margin = 2
	}
	contentW := float64(width - 2*margin)
	contentH := float64(height - 2*margin)
	spanH := bounds[1] - bounds[0]
	spanV := bounds[3] - bounds[2]
	scale := 0.0
	switch {
	case spanH > 0 && spanV > 0:
		scale = math.Min(contentW/spanH, contentH/spanV)
	case spanH > 0:
		scale = contentW / spanH
	case spanV > 0:
		scale = contentH / spanV
	default:
		scale = 1
	}
	if !isFinite(scale) || scale <= 0 {
		scale = 1
	}
	return projector{
		p:       p,
		width:   width,
		height:  height,
		scale:   scale,
		minH:    bounds[0],
		minV:    bounds[2],
		offsetX: float64(margin) + (contentW-spanH*scale)/2,
		offsetY: float64(margin) + (contentH-spanV*scale)/2,
	}
}

func (p projector) pixel(v ply.Vertex) (int, int) {
	x := p.offsetX + (vertexValue(v, p.p.horiz)-p.minH)*p.scale
	y := float64(p.height-1) - (p.offsetY + (vertexValue(v, p.p.vert)-p.minV)*p.scale)
	ix := int(math.Round(x))
	iy := int(math.Round(y))
	if ix < 0 {
		ix = 0
	}
	if ix >= p.width {
		ix = p.width - 1
	}
	if iy < 0 {
		iy = 0
	}
	if iy >= p.height {
		iy = p.height - 1
	}
	return ix, iy
}

func fillImage(width, height int, background color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: background}, image.Point{}, draw.Src)
	return img
}

func paintPoint(img *image.RGBA, depth []float64, x, y int, z float64, radius int, c color.RGBA) {
	if radius == 0 {
		depth[y*img.Rect.Dx()+x] = z
		img.SetRGBA(x, y, c)
		return
	}
	r2 := radius * radius
	for dy := -radius; dy <= radius; dy++ {
		py := y + dy
		if py < 0 || py >= img.Rect.Dy() {
			continue
		}
		for dx := -radius; dx <= radius; dx++ {
			if dx*dx+dy*dy > r2 {
				continue
			}
			px := x + dx
			if px < 0 || px >= img.Rect.Dx() {
				continue
			}
			index := py*img.Rect.Dx() + px
			if z >= depth[index] {
				depth[index] = z
				img.SetRGBA(px, py, c)
			}
		}
	}
}

// RenderColorMap projects the cloud and paints each point with its mapped RGB
// values. If no complete color group exists, confidence or neutral gray is used.
func RenderColorMap(cloud *ply.Cloud, opt RenderOptions) (*image.RGBA, RenderStats, error) {
	var stats RenderStats
	opt, err := validateRenderOptions(opt)
	if err != nil {
		return nil, stats, err
	}
	if err := validatePositionMapping(cloud.Mapping); err != nil {
		return nil, stats, err
	}
	hasColor, err := validateGroup(cloud.Mapping, "color", ply.RoleRed, ply.RoleGreen, ply.RoleBlue)
	if err != nil {
		return nil, stats, err
	}
	p, err := choosePlane(opt.Projection, cloud.Vertices)
	if err != nil {
		return nil, stats, err
	}
	bounds, count := boundsFor(cloud.Vertices, p)
	if count == 0 {
		return nil, stats, errors.New("point cloud has no finite XYZ vertices to render")
	}
	proj := newProjector(p, bounds, opt.Width, opt.Height)
	img := fillImage(opt.Width, opt.Height, opt.Background)
	depth := make([]float64, opt.Width*opt.Height)
	for i := range depth {
		depth[i] = math.Inf(-1)
	}
	stats.Projection = p.name
	stats.MinX, stats.MaxX = bounds[0], bounds[1]
	stats.MinY, stats.MaxY = bounds[2], bounds[3]

	for _, v := range cloud.Vertices {
		if !validPoint(v) {
			stats.Skipped++
			continue
		}
		c := pointColor(v, hasColor)
		x, y := proj.pixel(v)
		paintPoint(img, depth, x, y, vertexValue(v, p.depth), opt.PointRadius, c)
		stats.Plotted++
	}
	return img, stats, nil
}

func pointColor(v ply.Vertex, hasColor bool) color.RGBA {
	if hasColor {
		return color.RGBA{R: v.R, G: v.G, B: v.B, A: 255}
	}
	if v.HasConfidence {
		g := uint8(math.Round(45 + 190*v.Confidence))
		return color.RGBA{R: g, G: g, B: g, A: 255}
	}
	return color.RGBA{R: 170, G: 176, B: 188, A: 255}
}
