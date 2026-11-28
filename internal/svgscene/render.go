package svgscene

import (
	"math"
)

type RenderOptions struct {
	SuperSample int
	Original    bool
}

type clipGroup struct {
	subpaths []flatSubpath
	rule     string
	bounds   Rect
}

type preparedShape struct {
	shape       *Shape
	fillSubs    []flatSubpath
	strokePolys []polygon
	clip        []clipGroup
	bounds      Rect
	inv         Matrix
}

// Render rasterizes the converted internal path scene.
func Render(scene *Scene, options ...RenderOptions) *Image {
	opt := RenderOptions{SuperSample: 4}
	if len(options) > 0 {
		opt = options[0]
		if opt.SuperSample <= 0 {
			opt.SuperSample = 4
		}
	}
	return renderScene(scene, opt)
}

// RenderOriginal rasterizes the source primitives again. It shares paint,
// clipping and compositing logic but does not consume Shape.Path directly.
func RenderOriginal(scene *Scene, options ...RenderOptions) *Image {
	opt := RenderOptions{SuperSample: 4, Original: true}
	if len(options) > 0 {
		opt = options[0]
		opt.Original = true
		if opt.SuperSample <= 0 {
			opt.SuperSample = 4
		}
	}
	return renderScene(scene, opt)
}

func renderScene(scene *Scene, opt RenderOptions) *Image {
	im := NewImage(scene.Width, scene.Height, White)
	prepared := make([]preparedShape, 0, len(scene.Shapes))
	for i := range scene.Shapes {
		ps := prepareShape(scene, &scene.Shapes[i], opt)
		if !ps.bounds.Empty() {
			prepared = append(prepared, ps)
		}
	}
	for _, ps := range prepared {
		drawPreparedShape(im, scene, &ps, opt.SuperSample)
	}
	return im
}

func prepareShape(scene *Scene, sh *Shape, opt RenderOptions) preparedShape {
	geom := sh.Path
	if opt.Original && len(sh.SourceAttrs) > 0 {
		if p, err := parseShape(sh.Source, sh.SourceAttrs); err == nil {
			geom = p
		}
	}
	scale := matrixScale(sh.Matrix)
	tol := 0.06 / math.Max(scale, 1e-9)
	tol = math.Max(0.001, math.Min(tol, 1.0))
	ps := preparedShape{shape: sh, inv: Identity}
	ps.fillSubs = flattenToDevice(geom, sh.Matrix, tol)
	for _, sub := range ps.fillSubs {
		ps.bounds = unionRect(ps.bounds, sub.Bounds)
	}
	if sh.Stroke.Type != "none" && sh.StrokeStyle.Width > 0 {
		localSubs := geom.Flatten(tol)
		ps.strokePolys = buildStrokePolygons(localSubs, sh.StrokeStyle, sh.Matrix)
		for _, poly := range ps.strokePolys {
			ps.bounds = unionRect(ps.bounds, poly.Bounds)
		}
	}
	if inv, err := sh.Matrix.Inverse(); err == nil {
		ps.inv = inv
	}
	if sh.ClipID != "" {
		ps.clip = prepareClip(scene, sh)
	}
	return ps
}

func prepareClip(scene *Scene, sh *Shape) []clipGroup {
	def := scene.ClipPaths[sh.ClipID]
	if def == nil {
		return nil
	}
	var groups []clipGroup
	for _, cs := range def.Shapes {
		m := sh.Matrix
		if def.Units == "objectBoundingBox" {
			b := sh.LocalBounds
			if b.Empty() {
				continue
			}
			m = m.Mul(Translate(b.X, b.Y)).Mul(Scale(b.Width, b.Height))
		}
		m = m.Mul(def.Transform).Mul(cs.Transform)
		subs := flattenToDevice(cs.Path, m, 0.05)
		if len(subs) == 0 {
			continue
		}
		g := clipGroup{subpaths: subs, rule: cs.FillRule}
		for _, sub := range subs {
			g.bounds = unionRect(g.bounds, sub.Bounds)
		}
		groups = append(groups, g)
	}
	return groups
}

func clipContains(clip []clipGroup, p Point) bool {
	if len(clip) == 0 {
		return true
	}
	for _, g := range clip {
		if fillContains(g.subpaths, p, g.rule) {
			return true
		}
	}
	return false
}

func drawPreparedShape(im *Image, scene *Scene, ps *preparedShape, samples int) {
	sh := ps.shape
	x0 := int(math.Floor(ps.bounds.X - 1))
	y0 := int(math.Floor(ps.bounds.Y - 1))
	x1 := int(math.Ceil(ps.bounds.X + ps.bounds.Width + 1))
	y1 := int(math.Ceil(ps.bounds.Y + ps.bounds.Height + 1))
	x0, y0 = maxInt(x0, 0), maxInt(y0, 0)
	x1, y1 = minInt(x1, im.Width), minInt(y1, im.Height)
	n := samples * samples
	invSamples := 1.0 / float64(n)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			var premulR, premulG, premulB, alpha float64
			for sy := 0; sy < samples; sy++ {
				for sx := 0; sx < samples; sx++ {
					p := Point{
						X: float64(x) + (float64(sx)+0.5)/float64(samples),
						Y: float64(y) + (float64(sy)+0.5)/float64(samples),
					}
					if !clipContains(ps.clip, p) {
						continue
					}
					var sample Color
					if sh.Fill.Type != "none" && fillContains(ps.fillSubs, p, sh.FillRule) {
						c := paintAt(scene, sh, ps.inv, sh.Fill, p)
						c.A *= clamp01(sh.FillOpacity)
						sample = blendOver(sample, c)
					}
					if sh.Stroke.Type != "none" && strokeContains(ps.strokePolys, p) {
						c := paintAt(scene, sh, ps.inv, sh.Stroke, p)
						c.A *= clamp01(sh.StrokeOpacity)
						sample = blendOver(sample, c)
					}
					premulR += sample.R * sample.A
					premulG += sample.G * sample.A
					premulB += sample.B * sample.A
					alpha += sample.A
				}
			}
			if alpha <= 1e-12 {
				continue
			}
			out := Color{
				R: premulR / alpha,
				G: premulG / alpha,
				B: premulB / alpha,
				A: alpha * invSamples * clamp01(sh.Opacity),
			}
			im.Set(x, y, blendOver(im.At(x, y), out))
		}
	}
}

func paintAt(scene *Scene, sh *Shape, inv Matrix, paint Paint, device Point) Color {
	switch paint.Type {
	case "solid":
		return paint.Color
	case "gradient":
		return gradientColor(scene, sh, inv, paint, device)
	default:
		return Transparent
	}
}

func matrixScale(m Matrix) float64 {
	c1 := math.Hypot(m.A, m.B)
	c2 := math.Hypot(m.C, m.D)
	return math.Max(c1, c2)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
