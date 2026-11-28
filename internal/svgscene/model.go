package svgscene

import (
	"math"
	"strconv"
	"strings"
)

type Color struct {
	R float64 `json:"r"`
	G float64 `json:"g"`
	B float64 `json:"b"`
	A float64 `json:"a"`
}

var (
	Transparent = Color{}
	Black       = Color{0, 0, 0, 1}
	White       = Color{1, 1, 1, 1}
)

func (c Color) WithAlpha(a float64) Color {
	c.A = clamp01(c.A * a)
	return c
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

type Paint struct {
	Type     string `json:"type"` // none, solid, gradient
	Color    Color  `json:"color,omitempty"`
	Gradient string `json:"gradient,omitempty"`
}

func Solid(c Color) Paint { return Paint{Type: "solid", Color: c} }

var (
	NoPaint      = Paint{Type: "none"}
	DefaultBlack = Solid(Black)
)

type GradientStop struct {
	Offset float64 `json:"offset"`
	Color  Color   `json:"color"`
}

type Gradient struct {
	ID        string         `json:"id"`
	Radial    bool           `json:"radial"`
	Units     string         `json:"units"`
	Spread    string         `json:"spread"`
	Transform Matrix         `json:"transform"`
	X1        float64        `json:"x1,omitempty"`
	Y1        float64        `json:"y1,omitempty"`
	X2        float64        `json:"x2,omitempty"`
	Y2        float64        `json:"y2,omitempty"`
	CX        float64        `json:"cx,omitempty"`
	CY        float64        `json:"cy,omitempty"`
	R         float64        `json:"r,omitempty"`
	FX        float64        `json:"fx,omitempty"`
	FY        float64        `json:"fy,omitempty"`
	Stops     []GradientStop `json:"stops"`
}

type ClipShape struct {
	Path      Path   `json:"path"`
	Transform Matrix `json:"transform"`
	FillRule  string `json:"fillRule"`
	BBox      Rect   `json:"bbox"`
	Source    string `json:"source"`
}

type ClipPath struct {
	ID        string      `json:"id"`
	Units     string      `json:"units"`
	Transform Matrix      `json:"transform"`
	Shapes    []ClipShape `json:"shapes"`
}

type StrokeStyle struct {
	Width      float64   `json:"width"`
	MiterLimit float64   `json:"miterLimit"`
	LineCap    string    `json:"lineCap"`
	LineJoin   string    `json:"lineJoin"`
	Dash       []float64 `json:"dash,omitempty"`
	DashOffset float64   `json:"dashOffset,omitempty"`
}

type Shape struct {
	ID            string            `json:"id,omitempty"`
	Source        string            `json:"source"`
	SourceAttrs   map[string]string `json:"-"`
	Path          Path              `json:"path"`
	Matrix        Matrix            `json:"matrix"`
	Fill          Paint             `json:"fill"`
	Stroke        Paint             `json:"stroke"`
	FillRule      string            `json:"fillRule"`
	StrokeStyle   StrokeStyle       `json:"strokeStyle"`
	Opacity       float64           `json:"opacity"`
	FillOpacity   float64           `json:"fillOpacity"`
	StrokeOpacity float64           `json:"strokeOpacity"`
	ClipID        string            `json:"clipId,omitempty"`
	LocalBounds   Rect              `json:"localBounds"`
}

type TextDeclaration struct {
	ID              string  `json:"id,omitempty"`
	Value           string  `json:"value"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	FontSize        float64 `json:"fontSize"`
	FontFamily      string  `json:"fontFamily"`
	Anchor          string  `json:"textAnchor"`
	Matrix          Matrix  `json:"matrix"`
	Fill            Paint   `json:"fill"`
	DeclaredOutline *Path   `json:"declaredOutline,omitempty"`
}

type Scene struct {
	Width               int                  `json:"width"`
	Height              int                  `json:"height"`
	ViewBox             Rect                 `json:"viewBox"`
	PreserveAspectRatio string               `json:"preserveAspectRatio"`
	RootMatrix          Matrix               `json:"rootMatrix"`
	Shapes              []Shape              `json:"shapes"`
	Gradients           map[string]*Gradient `json:"gradients"`
	ClipPaths           map[string]*ClipPath `json:"clipPaths"`
	Texts               []TextDeclaration    `json:"texts"`
	SourceCounts        map[string]int       `json:"sourceCounts"`
	Warnings            []string             `json:"warnings,omitempty"`
	Converted           bool                 `json:"converted"`
}

func (s *Scene) Clone() *Scene {
	out := *s
	out.Shapes = make([]Shape, len(s.Shapes))
	for i, sh := range s.Shapes {
		out.Shapes[i] = sh
		out.Shapes[i].Path = sh.Path.Clone()
		out.Shapes[i].StrokeStyle.Dash = append([]float64(nil), sh.StrokeStyle.Dash...)
		out.Shapes[i].SourceAttrs = cloneAttrs(sh.SourceAttrs)
	}
	out.Texts = append([]TextDeclaration(nil), s.Texts...)
	for i := range out.Texts {
		if s.Texts[i].DeclaredOutline != nil {
			p := s.Texts[i].DeclaredOutline.Clone()
			out.Texts[i].DeclaredOutline = &p
		}
	}
	out.Warnings = append([]string(nil), s.Warnings...)
	out.SourceCounts = make(map[string]int, len(s.SourceCounts))
	for k, v := range s.SourceCounts {
		out.SourceCounts[k] = v
	}
	out.Gradients = make(map[string]*Gradient, len(s.Gradients))
	for k, g := range s.Gradients {
		cp := *g
		cp.Stops = append([]GradientStop(nil), g.Stops...)
		out.Gradients[k] = &cp
	}
	out.ClipPaths = make(map[string]*ClipPath, len(s.ClipPaths))
	for k, c := range s.ClipPaths {
		cp := *c
		cp.Shapes = make([]ClipShape, len(c.Shapes))
		for i, cs := range c.Shapes {
			cp.Shapes[i] = cs
			cp.Shapes[i].Path = cs.Path.Clone()
		}
		out.ClipPaths[k] = &cp
	}
	return &out
}

func ComputeViewBoxMatrix(vb Rect, width, height float64, par string) Matrix {
	if vb.Empty() || width <= 0 || height <= 0 {
		return Identity
	}
	sx, sy := width/vb.Width, height/vb.Height
	par = strings.TrimSpace(par)
	if par == "" {
		par = "xMidYMid meet"
	}
	parts := strings.Fields(par)
	align := "xMidYMid"
	mode := "meet"
	if len(parts) > 0 {
		align = parts[0]
	}
	if len(parts) > 1 {
		mode = parts[1]
	}
	if align == "none" {
		return Translate(0, 0).Mul(Matrix{A: sx, D: sy}).Mul(Translate(-vb.X, -vb.Y))
	}
	scale := math.Min(sx, sy)
	if mode == "slice" {
		scale = math.Max(sx, sy)
	}
	usedW, usedH := vb.Width*scale, vb.Height*scale
	offX, offY := 0.0, 0.0
	if strings.Contains(align, "xMid") {
		offX = (width - usedW) / 2
	} else if strings.Contains(align, "xMax") {
		offX = width - usedW
	}
	if strings.Contains(align, "YMid") {
		offY = (height - usedH) / 2
	} else if strings.Contains(align, "YMax") {
		offY = height - usedH
	}
	return Translate(offX, offY).Mul(Scale(scale, scale)).Mul(Translate(-vb.X, -vb.Y))
}

func parseLength(s string, ref float64, def float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	if strings.HasSuffix(s, "%") {
		v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64)
		if err != nil {
			return def
		}
		return ref * v / 100
	}
	factor := 1.0
	for _, unit := range []struct {
		name string
		px   float64
	}{
		{"px", 1}, {"pt", 96.0 / 72}, {"pc", 16},
		{"mm", 96.0 / 25.4}, {"cm", 96.0 / 2.54}, {"in", 96},
	} {
		if strings.HasSuffix(s, unit.name) {
			s = strings.TrimSpace(strings.TrimSuffix(s, unit.name))
			factor = unit.px
			break
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v * factor
}

func parseOpacity(s string, def float64) float64 {
	if strings.TrimSpace(s) == "" {
		return def
	}
	v := parseLength(s, 1, def)
	return clamp01(v)
}
