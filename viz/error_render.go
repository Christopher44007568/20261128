package viz

import (
	"errors"
	"image"
	"image/color"
	"math"

	"plyviz/ply"
)

// RenderNormalErrorMap paints per-vertex angular errors in degrees. Invalid
// entries remain at the background color.
func RenderNormalErrorMap(cloud *ply.Cloud, errorsDeg []float64, valid []bool, opt RenderOptions) (*image.RGBA, RenderStats, error) {
	var stats RenderStats
	opt, err := validateRenderOptions(opt)
	if err != nil {
		return nil, stats, err
	}
	if err := validatePositionMapping(cloud.Mapping); err != nil {
		return nil, stats, err
	}
	if len(errorsDeg) != len(cloud.Vertices) || len(valid) != len(cloud.Vertices) {
		return nil, stats, errors.New("normal error arrays do not match vertex count")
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

	for i, v := range cloud.Vertices {
		if !validPoint(v) || !valid[i] || !isFinite(errorsDeg[i]) {
			stats.Skipped++
			continue
		}
		x, y := proj.pixel(v)
		paintPoint(img, depth, x, y, vertexValue(v, p.depth), opt.PointRadius, errorColor(errorsDeg[i]))
		stats.Plotted++
	}
	return img, stats, nil
}

func errorColor(degrees float64) color.RGBA {
	t := degrees / 90
	if math.IsNaN(t) {
		t = 1
	}
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	type stop struct {
		at float64
		c  color.RGBA
	}
	stops := [...]stop{
		{0.00, color.RGBA{R: 30, G: 190, B: 105, A: 255}},
		{0.50, color.RGBA{R: 248, G: 205, B: 55, A: 255}},
		{1.00, color.RGBA{R: 224, G: 50, B: 45, A: 255}},
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].at {
			u := (t - stops[i-1].at) / (stops[i].at - stops[i-1].at)
			return color.RGBA{
				R: lerpByte(stops[i-1].c.R, stops[i].c.R, u),
				G: lerpByte(stops[i-1].c.G, stops[i].c.G, u),
				B: lerpByte(stops[i-1].c.B, stops[i].c.B, u),
				A: 255,
			}
		}
	}
	return stops[len(stops)-1].c
}

func lerpByte(a, b uint8, t float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*t))
}
