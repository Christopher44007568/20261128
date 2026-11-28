package svgscene

import (
	"fmt"
	"math"
	"strings"
)

const circleKappa = 0.5522847498307936

func parseShape(tag string, attrs map[string]string) (Path, error) {
	num := func(name string, def float64) float64 {
		return parseLength(attrs[name], 1, def)
	}
	switch strings.ToLower(tag) {
	case "rect":
		x, y := num("x", 0), num("y", 0)
		w, h := num("width", 0), num("height", 0)
		if w <= 0 || h <= 0 {
			return Path{}, nil
		}
		rx, hasRX := attrs["rx"]
		ry, hasRY := attrs["ry"]
		var rxVal, ryVal float64
		if hasRX {
			rxVal = parseLength(rx, 1, 0)
		}
		if hasRY {
			ryVal = parseLength(ry, 1, 0)
		}
		if hasRX && !hasRY {
			ryVal = rxVal
		} else if hasRY && !hasRX {
			rxVal = ryVal
		}
		rxVal = math.Min(math.Max(rxVal, 0), w/2)
		ryVal = math.Min(math.Max(ryVal, 0), h/2)
		if rxVal == 0 || ryVal == 0 {
			var p Path
			p.MoveTo(x, y)
			p.LineTo(x+w, y)
			p.LineTo(x+w, y+h)
			p.LineTo(x, y+h)
			p.Close()
			return p, nil
		}
		kx, ky := circleKappa*rxVal, circleKappa*ryVal
		var p Path
		p.MoveTo(x+rxVal, y)
		p.LineTo(x+w-rxVal, y)
		p.CubicTo(x+w-rxVal+kx, y, x+w, y+ryVal-ky, x+w, y+ryVal)
		p.LineTo(x+w, y+h-ryVal)
		p.CubicTo(x+w, y+h-ryVal+ky, x+w-rxVal+kx, y+h, x+w-rxVal, y+h)
		p.LineTo(x+rxVal, y+h)
		p.CubicTo(x+rxVal-kx, y+h, x, y+h-ryVal+ky, x, y+h-ryVal)
		p.LineTo(x, y+ryVal)
		p.CubicTo(x, y+ryVal-ky, x+rxVal-kx, y, x+rxVal, y)
		p.Close()
		return p, nil
	case "circle", "ellipse":
		rx, ry := num("r", 0), num("r", 0)
		if strings.EqualFold(tag, "ellipse") {
			rx, ry = num("rx", 0), num("ry", 0)
		}
		if rx <= 0 || ry <= 0 {
			return Path{}, nil
		}
		cx, cy := num("cx", 0), num("cy", 0)
		kx, ky := circleKappa*rx, circleKappa*ry
		var p Path
		p.MoveTo(cx+rx, cy)
		p.CubicTo(cx+rx, cy+ky, cx+kx, cy+ry, cx, cy+ry)
		p.CubicTo(cx-kx, cy+ry, cx-rx, cy+ky, cx-rx, cy)
		p.CubicTo(cx-rx, cy-ky, cx-kx, cy-ry, cx, cy-ry)
		p.CubicTo(cx+kx, cy-ry, cx+rx, cy-ky, cx+rx, cy)
		p.Close()
		return p, nil
	case "line":
		var p Path
		p.MoveTo(num("x1", 0), num("y1", 0))
		p.LineTo(num("x2", 0), num("y2", 0))
		return p, nil
	case "polygon", "polyline":
		vals, err := parseNumberList(attrs["points"])
		if err != nil || len(vals) < 4 {
			return Path{}, fmt.Errorf("invalid points: %v", err)
		}
		var p Path
		p.MoveTo(vals[0], vals[1])
		for i := 2; i+1 < len(vals); i += 2 {
			p.LineTo(vals[i], vals[i+1])
		}
		if strings.EqualFold(tag, "polygon") {
			p.Close()
		}
		return p, nil
	case "path":
		return ParsePath(attrs["d"])
	default:
		return Path{}, fmt.Errorf("unsupported shape %q", tag)
	}
}

func shapeIsSupported(tag string) bool {
	switch strings.ToLower(tag) {
	case "rect", "circle", "ellipse", "line", "polygon", "polyline", "path":
		return true
	}
	return false
}

type styleState struct {
	Fill          Paint
	Stroke        Paint
	StrokeWidth   float64
	FillRule      string
	LineCap       string
	LineJoin      string
	MiterLimit    float64
	Dash          []float64
	DashOffset    float64
	Opacity       float64
	FillOpacity   float64
	StrokeOpacity float64
	Color         Color
	FontSize      float64
	FontFamily    string
	TextAnchor    string
	ClipID        string
	Display       bool
}

func defaultStyle() styleState {
	return styleState{
		Fill: DefaultBlack, Stroke: NoPaint, StrokeWidth: 1,
		FillRule: "nonzero", LineCap: "butt", LineJoin: "miter",
		MiterLimit: 4, Opacity: 1, FillOpacity: 1, StrokeOpacity: 1,
		Color: Black, FontSize: 16, FontFamily: "sans-serif",
		TextAnchor: "start", Display: true,
	}
}

func applyStyle(base styleState, attrs map[string]string) (styleState, error) {
	values := make(map[string]string)
	for k, v := range attrs {
		values[strings.ToLower(k)] = v
	}
	if raw := values["style"]; raw != "" {
		for _, decl := range strings.Split(raw, ";") {
			kv := strings.SplitN(decl, ":", 2)
			if len(kv) != 2 {
				continue
			}
			values[strings.ToLower(strings.TrimSpace(kv[0]))] = strings.TrimSpace(kv[1])
		}
	}
	s := base
	for key, val := range values {
		switch key {
		case "fill":
			if strings.EqualFold(strings.TrimSpace(val), "currentColor") {
				s.Fill = Solid(s.Color)
			} else {
				p, _, err := parsePaint(val)
				if err != nil {
					return s, err
				}
				s.Fill = p
			}
		case "stroke":
			if strings.EqualFold(strings.TrimSpace(val), "currentColor") {
				s.Stroke = Solid(s.Color)
			} else {
				p, _, err := parsePaint(val)
				if err != nil {
					return s, err
				}
				s.Stroke = p
			}
		case "stroke-width":
			s.StrokeWidth = math.Max(0, parseLength(val, 1, s.StrokeWidth))
		case "fill-rule", "clip-rule":
			if strings.EqualFold(strings.TrimSpace(val), "evenodd") {
				s.FillRule = "evenodd"
			} else {
				s.FillRule = "nonzero"
			}
		case "stroke-linecap":
			s.LineCap = strings.ToLower(strings.TrimSpace(val))
		case "stroke-linejoin":
			s.LineJoin = strings.ToLower(strings.TrimSpace(val))
		case "stroke-miterlimit":
			s.MiterLimit = parseLength(val, 1, s.MiterLimit)
		case "stroke-dasharray":
			if strings.EqualFold(strings.TrimSpace(val), "none") {
				s.Dash = nil
			} else {
				d, err := parseNumberList(val)
				if err != nil {
					return s, err
				}
				s.Dash = d
			}
		case "stroke-dashoffset":
			s.DashOffset = parseLength(val, 1, 0)
		case "opacity":
			s.Opacity *= parseOpacity(val, 1)
		case "fill-opacity":
			s.FillOpacity = parseOpacity(val, s.FillOpacity)
		case "stroke-opacity":
			s.StrokeOpacity = parseOpacity(val, s.StrokeOpacity)
		case "color":
			c, err := ParseColor(val)
			if err == nil {
				s.Color = c
			}
		case "display":
			if strings.EqualFold(strings.TrimSpace(val), "none") {
				s.Display = false
			}
		case "font-size":
			s.FontSize = parseLength(val, 1, s.FontSize)
		case "font-family":
			s.FontFamily = strings.Trim(strings.TrimSpace(val), "'\"")
		case "text-anchor":
			s.TextAnchor = strings.ToLower(strings.TrimSpace(val))
		case "clip-path":
			s.ClipID = parseURLRef(val)
		}
	}
	return s, nil
}
