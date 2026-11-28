package svgscene

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

type Finding struct {
	Level   string
	Subject string
	Message string
}

type StructureReport struct {
	Findings []Finding
	Errors   bool
}

func StructuralDiff(converted *Scene) *StructureReport {
	r := &StructureReport{}
	info := func(subject, format string, args ...any) {
		r.Findings = append(r.Findings, Finding{"INFO", subject, fmt.Sprintf(format, args...)})
	}
	warn := func(subject, format string, args ...any) {
		r.Findings = append(r.Findings, Finding{"WARNING", subject, fmt.Sprintf(format, args...)})
	}
	fail := func(subject, format string, args ...any) {
		r.Findings = append(r.Findings, Finding{"ERROR", subject, fmt.Sprintf(format, args...)})
		r.Errors = true
	}

	shapeCount := len(converted.Shapes)
	info("shapes", "all %d shape elements converted to paths", shapeCount)
	scale := matrixScale(converted.RootMatrix)
	info("viewBox", "viewBox %.0f %.0f %.0f %.0f mapped to %dx%d with scale %.4f",
		converted.ViewBox.X, converted.ViewBox.Y, converted.ViewBox.Width, converted.ViewBox.Height,
		converted.Width, converted.Height, scale)
	if !finiteMatrix(converted.RootMatrix) || math.Abs(scale) < 1e-12 {
		fail("viewBox", "viewBox transform is not invertible")
	}

	gradientIDs := sortedKeys(converted.Gradients)
	for _, id := range gradientIDs {
		g := converted.Gradients[id]
		info("gradient:"+id, "retained with %d stops, units=%s, radial=%t",
			len(g.Stops), g.Units, g.Radial)
	}
	clipIDs := sortedKeys(converted.ClipPaths)
	for _, id := range clipIDs {
		c := converted.ClipPaths[id]
		info("clip:"+id, "retained with %d vector paths, units=%s", len(c.Shapes), c.Units)
	}

	for i := range converted.Shapes {
		sh := &converted.Shapes[i]
		if sh.Path.Empty() {
			fail("shape:"+sh.Source, "converted path is empty")
			continue
		}
		if !finiteMatrix(sh.Matrix) {
			fail("shape:"+sh.Source, "matrix contains a non-finite value")
		}
		if sh.Fill.Type == "gradient" && converted.Gradients[sh.Fill.Gradient] == nil {
			fail("shape:"+sh.Source, "missing gradient %q", sh.Fill.Gradient)
		}
		if sh.Stroke.Type == "gradient" && converted.Gradients[sh.Stroke.Gradient] == nil {
			fail("shape:"+sh.Source, "missing gradient %q", sh.Stroke.Gradient)
		}
		if sh.ClipID != "" && converted.ClipPaths[sh.ClipID] == nil {
			fail("shape:"+sh.Source, "missing clip path %q", sh.ClipID)
		}
		if len(sh.SourceAttrs) > 0 {
			if src, err := parseShape(sh.Source, sh.SourceAttrs); err == nil && !src.Empty() {
				if src.SegmentCount() != sh.Path.SegmentCount() {
					fail("shape:"+sh.Source, "source has %d segments, converted path has %d",
						src.SegmentCount(), sh.Path.SegmentCount())
				}
			}
		}
		info("shape:"+sh.Source, "<%s> -> %d path segments, fill=%s, stroke=%t",
			sh.Source, sh.Path.SegmentCount(), paintName(sh.Fill), sh.Stroke.Type != "none" && sh.StrokeStyle.Width > 0)
	}
	for _, text := range converted.Texts {
		if text.DeclaredOutline != nil {
			info("text:"+text.Value, "declared vector outline for %q at (%.2f, %.2f), font-size %.2f, segments=%d",
				text.Value, text.X, text.Y, text.FontSize, text.DeclaredOutline.SegmentCount())
		} else {
			info("text:"+text.Value, "declared outline placeholder for %q at (%.2f, %.2f), font-size %.2f",
				text.Value, text.X, text.Y, text.FontSize)
		}
	}
	if len(converted.Texts) > 0 {
		warn("text", "text is kept as declared outlines; glyph rasterization requires a font engine")
	}
	for _, w := range converted.Warnings {
		warn("svg", "%s", w)
	}
	return r
}

func (r *StructureReport) Markdown() string {
	var b strings.Builder
	shapes, gradients, clips, texts := 0, 0, 0, 0
	for _, f := range r.Findings {
		switch {
		case f.Subject == "shapes":
			fmt.Sscanf(f.Message, "all %d", &shapes)
		case strings.HasPrefix(f.Subject, "gradient:"):
			gradients++
		case strings.HasPrefix(f.Subject, "clip:"):
			clips++
		case strings.HasPrefix(f.Subject, "text:") && f.Level == "INFO":
			texts++
		}
	}
	fmt.Fprintf(&b, "# Structural diff report\n\n")
	fmt.Fprintf(&b, "shapes=%d gradients=%d clips=%d texts=%d findings=%d\n\n",
		shapes, gradients, clips, texts, len(r.Findings))
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "- %s `%s`: %s\n", f.Level, f.Subject, f.Message)
	}
	return b.String()
}

func (r *StructureReport) WriteTo(w io.Writer) (int64, error) {
	n, err := io.WriteString(w, r.Markdown())
	return int64(n), err
}

func paintName(p Paint) string {
	switch p.Type {
	case "gradient":
		return "gradient:" + p.Gradient
	case "solid":
		return "solid"
	default:
		return "none"
	}
}

func finiteMatrix(m Matrix) bool {
	for _, v := range []float64{m.A, m.B, m.C, m.D, m.E, m.F} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type PixelDiffReport struct {
	Width         int
	Height        int
	Compared      int
	Differing     int
	MaxDelta      int
	MeanDelta     float64
	StructuralErr bool
	SizeMismatch  bool
}

func CompareImages(a, b *Image, structuralErrors bool) PixelDiffReport {
	r := PixelDiffReport{Width: a.Width, Height: a.Height, StructuralErr: structuralErrors}
	if a.Width != b.Width || a.Height != b.Height {
		r.SizeMismatch = true
		r.StructuralErr = true
		return r
	}
	r.Compared = a.Width * a.Height
	total := 0
	for i := range a.Pix {
		maxd, sum := colorDistance(a.Pix[i], b.Pix[i])
		if maxd > 0 {
			r.Differing++
		}
		if maxd > r.MaxDelta {
			r.MaxDelta = maxd
		}
		total += sum
	}
	if r.Compared > 0 {
		r.MeanDelta = float64(total) / float64(r.Compared*4)
	}
	return r
}

func (r PixelDiffReport) Markdown() string {
	percent := 0.0
	if r.Compared > 0 {
		percent = float64(r.Differing) * 100 / float64(r.Compared)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Pixel diff report\n\n")
	fmt.Fprintf(&b, "- size: %dx%d\n", r.Width, r.Height)
	fmt.Fprintf(&b, "- compared pixels: %d\n", r.Compared)
	fmt.Fprintf(&b, "- differing pixels: %d (%.2f%%)\n", r.Differing, percent)
	fmt.Fprintf(&b, "- max channel delta: %d\n", r.MaxDelta)
	fmt.Fprintf(&b, "- mean channel delta: %.4f\n", r.MeanDelta)
	fmt.Fprintf(&b, "- structural errors: %t\n", r.StructuralErr)
	if r.SizeMismatch {
		fmt.Fprintf(&b, "- size mismatch: true\n")
	}
	return b.String()
}

func DiffImage(a, b *Image) *Image {
	w, h := a.Width, a.Height
	if b.Width > w {
		w = b.Width
	}
	if b.Height > h {
		h = b.Height
	}
	out := NewImage(w, h, White)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			maxd, _ := colorDistance(a.At(x, y), b.At(x, y))
			if maxd > 0 {
				t := clamp01(float64(maxd) / 255)
				out.Set(x, y, Color{1, 1 - 0.75*t, 1 - 0.75*t, 1})
			}
		}
	}
	return out
}
