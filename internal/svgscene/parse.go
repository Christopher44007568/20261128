package svgscene

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strings"
)

type svgNode struct {
	Name     string
	Attrs    map[string]string
	Children []*svgNode
	Text     string
}

func readSVGTree(r io.Reader) (*svgNode, error) {
	dec := xml.NewDecoder(r)
	var root *svgNode
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if start, ok := tok.(xml.StartElement); ok {
			var err error
			root, err = readNode(dec, start)
			if err != nil {
				return nil, err
			}
			break
		}
	}
	if root == nil || !strings.EqualFold(root.Name, "svg") {
		return nil, fmt.Errorf("root element must be <svg>")
	}
	return root, nil
}

func readNode(dec *xml.Decoder, start xml.StartElement) (*svgNode, error) {
	n := &svgNode{Name: strings.ToLower(start.Name.Local), Attrs: make(map[string]string)}
	for _, a := range start.Attr {
		n.Attrs[strings.ToLower(a.Name.Local)] = a.Value
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			child, err := readNode(dec, t)
			if err != nil {
				return nil, err
			}
			n.Children = append(n.Children, child)
		case xml.CharData:
			n.Text += string(t)
		case xml.EndElement:
			if strings.EqualFold(t.Name.Local, start.Name.Local) {
				return n, nil
			}
		}
	}
}

// Parse reads the supported SVG subset and converts every drawable shape to
// an internal path. The returned scene is already a converted scene.
func Parse(r io.Reader) (*Scene, error) {
	root, err := readSVGTree(r)
	if err != nil {
		return nil, err
	}
	w := parseLength(root.Attrs["width"], 1, 300)
	h := parseLength(root.Attrs["height"], 1, 150)
	if w <= 0 {
		w = 300
	}
	if h <= 0 {
		h = 150
	}
	vb := Rect{X: 0, Y: 0, Width: w, Height: h}
	if raw, ok := root.Attrs["viewbox"]; ok {
		vals, err := parseNumberList(raw)
		if err != nil || len(vals) != 4 || vals[2] <= 0 || vals[3] <= 0 {
			return nil, fmt.Errorf("invalid viewBox %q", raw)
		}
		vb = Rect{X: vals[0], Y: vals[1], Width: vals[2], Height: vals[3]}
	}
	par := root.Attrs["preserveaspectratio"]
	scene := &Scene{
		Width: int(math.Round(w)), Height: int(math.Round(h)),
		ViewBox: vb, PreserveAspectRatio: par,
		RootMatrix:   ComputeViewBoxMatrix(vb, w, h, par),
		Gradients:    make(map[string]*Gradient),
		ClipPaths:    make(map[string]*ClipPath),
		SourceCounts: make(map[string]int),
		Converted:    true,
	}
	base, err := applyStyle(defaultStyle(), root.Attrs)
	if err != nil {
		return nil, err
	}
	defs := collectDefinitions(root)
	if err := resolveGradients(scene, defs.gradients); err != nil {
		return nil, err
	}
	if err := resolveClips(scene, defs.clips); err != nil {
		return nil, err
	}
	if err := walkScene(scene, root, base, Identity, false); err != nil {
		return nil, err
	}
	return scene, nil
}

type definitionSet struct {
	gradients map[string]*svgNode
	clips     map[string]*svgNode
}

func collectDefinitions(root *svgNode) definitionSet {
	defs := definitionSet{
		gradients: make(map[string]*svgNode),
		clips:     make(map[string]*svgNode),
	}
	var visit func(*svgNode)
	visit = func(n *svgNode) {
		id := strings.TrimSpace(n.Attrs["id"])
		switch n.Name {
		case "lineargradient", "radialgradient":
			if id != "" {
				defs.gradients[id] = n
			}
		case "clippath":
			if id != "" {
				defs.clips[id] = n
			}
		}
		for _, child := range n.Children {
			visit(child)
		}
	}
	visit(root)
	return defs
}

func walkScene(scene *Scene, parent *svgNode, inherited styleState, parentMatrix Matrix, inDefs bool) error {
	for _, n := range parent.Children {
		style, err := applyStyle(inherited, n.Attrs)
		if err != nil {
			scene.Warnings = append(scene.Warnings, fmt.Sprintf("%s: %v", n.Name, err))
			continue
		}
		if !style.Display {
			continue
		}
		local := Identity
		if raw := strings.TrimSpace(n.Attrs["transform"]); raw != "" {
			local, err = parseTransform(raw)
			if err != nil {
				scene.Warnings = append(scene.Warnings, fmt.Sprintf("%s transform: %v", n.Name, err))
				continue
			}
		}
		matrix := parentMatrix.Mul(local)
		switch n.Name {
		case "defs", "lineargradient", "radialgradient", "clippath", "symbol", "marker", "pattern":
			continue
		case "g":
			if err := walkScene(scene, n, style, matrix, inDefs); err != nil {
				return err
			}
		case "text":
			text := strings.TrimSpace(n.Text)
			for _, child := range n.Children {
				if child.Name == "tspan" {
					text += strings.TrimSpace(child.Text)
				}
			}
			var outline *Path
			if raw, ok := attrValue(n.Attrs, "data-outline", "outline"); ok {
				if p, err := ParsePath(raw); err == nil && !p.Empty() {
					outline = &p
				} else if err != nil {
					scene.Warnings = append(scene.Warnings, fmt.Sprintf("text outline: %v", err))
				}
			}
			scene.Texts = append(scene.Texts, TextDeclaration{
				ID: n.Attrs["id"], Value: text,
				X: parseLength(n.Attrs["x"], 1, 0), Y: parseLength(n.Attrs["y"], 1, 0),
				FontSize: style.FontSize, FontFamily: style.FontFamily,
				Anchor: style.TextAnchor, Matrix: scene.RootMatrix.Mul(matrix),
				Fill: style.Fill, DeclaredOutline: outline,
			})
		case "svg":
			if err := walkScene(scene, n, style, matrix, inDefs); err != nil {
				return err
			}
		default:
			if !shapeIsSupported(n.Name) {
				if n.Name != "title" && n.Name != "desc" && n.Name != "metadata" {
					scene.Warnings = append(scene.Warnings, fmt.Sprintf("unsupported element <%s>", n.Name))
				}
				continue
			}
			path, err := parseShape(n.Name, n.Attrs)
			if err != nil {
				return fmt.Errorf("<%s>: %w", n.Name, err)
			}
			if path.Empty() {
				continue
			}
			sh := Shape{
				ID: n.Attrs["id"], Source: n.Name, Path: path,
				SourceAttrs: cloneAttrs(n.Attrs),
				Matrix:      scene.RootMatrix.Mul(matrix),
				Fill:        style.Fill, Stroke: style.Stroke,
				FillRule: style.FillRule,
				StrokeStyle: StrokeStyle{
					Width: style.StrokeWidth, MiterLimit: style.MiterLimit,
					LineCap: style.LineCap, LineJoin: style.LineJoin,
					Dash: append([]float64(nil), style.Dash...), DashOffset: style.DashOffset,
				},
				Opacity: style.Opacity, FillOpacity: style.FillOpacity,
				StrokeOpacity: style.StrokeOpacity, ClipID: style.ClipID,
				LocalBounds: path.Bounds(),
			}
			scene.Shapes = append(scene.Shapes, sh)
			scene.SourceCounts[n.Name]++
		}
	}
	return nil
}

func parseURLRef(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(strings.ToLower(s), "url(") {
		return ""
	}
	close := strings.IndexByte(s, ')')
	if close < 0 {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(s[4:close], "#"))
}

func cloneAttrs(attrs map[string]string) map[string]string {
	out := make(map[string]string, len(attrs))
	for k, v := range attrs {
		out[k] = v
	}
	return out
}

func attrValue(attrs map[string]string, names ...string) (string, bool) {
	for _, name := range names {
		if v, ok := attrs[strings.ToLower(name)]; ok {
			return v, true
		}
	}
	return "", false
}
