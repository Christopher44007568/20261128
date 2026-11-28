package svgscene

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

func resolveGradients(scene *Scene, nodes map[string]*svgNode) error {
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	state := make(map[string]int)
	var resolve func(string) (*Gradient, error)
	resolve = func(id string) (*Gradient, error) {
		if g, ok := scene.Gradients[id]; ok {
			return g, nil
		}
		node, ok := nodes[id]
		if !ok {
			return nil, fmt.Errorf("gradient %q not found", id)
		}
		if state[id] == 1 {
			return nil, fmt.Errorf("gradient href cycle at %q", id)
		}
		state[id] = 1
		units := "objectBoundingBox"
		if strings.EqualFold(gradientAttr(node, "gradientunits"), "userSpaceOnUse") {
			units = "userSpaceOnUse"
		}
		g := defaultGradient(scene, id, node.Name == "radialgradient", units)
		href := strings.TrimPrefix(gradientAttr(node, "href", "xlink:href"), "#")
		if href != "" {
			if parent, err := resolve(href); err == nil {
				cp := *parent
				cp.ID, cp.Radial = id, node.Name == "radialgradient"
				cp.Stops = append([]GradientStop(nil), parent.Stops...)
				g = &cp
			} else {
				scene.Warnings = append(scene.Warnings, fmt.Sprintf("gradient %s: %v", id, err))
			}
		}
		applyGradientAttrs(scene, g, node)
		if stops := parseGradientStops(node); len(stops) > 0 {
			g.Stops = stops
		}
		if len(g.Stops) == 0 {
			g.Stops = []GradientStop{{0, Black}, {1, Black}}
		}
		scene.Gradients[id] = g
		state[id] = 2
		return g, nil
	}
	for _, id := range ids {
		if _, err := resolve(id); err != nil {
			scene.Warnings = append(scene.Warnings, err.Error())
		}
	}
	return nil
}

func defaultGradient(scene *Scene, id string, radial bool, units string) *Gradient {
	g := &Gradient{
		ID: id, Radial: radial, Units: units,
		Spread: "pad", Transform: Identity,
	}
	if radial {
		if units == "userSpaceOnUse" {
			g.CX, g.CY = float64(scene.Width)/2, float64(scene.Height)/2
			g.R = float64(scene.Width) / 2
		} else {
			g.CX, g.CY, g.R = 0.5, 0.5, 0.5
		}
		g.FX, g.FY = g.CX, g.CY
	} else {
		if units == "userSpaceOnUse" {
			g.X2 = float64(scene.Width)
		} else {
			g.X2 = 1
		}
	}
	return g
}

func gradientAttr(n *svgNode, names ...string) string {
	v, _ := attrValue(n.Attrs, names...)
	return strings.TrimSpace(v)
}

func applyGradientAttrs(scene *Scene, g *Gradient, n *svgNode) {
	if raw := gradientAttr(n, "gradientunits"); raw != "" {
		if strings.EqualFold(raw, "userSpaceOnUse") {
			g.Units = "userSpaceOnUse"
		} else {
			g.Units = "objectBoundingBox"
		}
	}
	if raw := gradientAttr(n, "spreadmethod"); raw != "" {
		g.Spread = strings.ToLower(raw)
	}
	if raw := gradientAttr(n, "gradienttransform"); raw != "" {
		if m, err := parseTransform(raw); err == nil {
			g.Transform = m
		}
	}
	coord := func(name string, ref, def float64) float64 {
		raw, ok := attrValue(n.Attrs, name)
		if !ok {
			return def
		}
		return parseLength(raw, ref, def)
	}
	if g.Radial {
		g.CX = coord("cx", gradientRef(g, scene, true), g.CX)
		g.CY = coord("cy", gradientRef(g, scene, false), g.CY)
		g.R = coord("r", gradientRef(g, scene, true), g.R)
		g.FX = coord("fx", gradientRef(g, scene, true), g.CX)
		g.FY = coord("fy", gradientRef(g, scene, false), g.CY)
	} else {
		g.X1 = coord("x1", gradientRef(g, scene, true), g.X1)
		g.Y1 = coord("y1", gradientRef(g, scene, false), g.Y1)
		g.X2 = coord("x2", gradientRef(g, scene, true), g.X2)
		g.Y2 = coord("y2", gradientRef(g, scene, false), g.Y2)
	}
}

func gradientRef(g *Gradient, scene *Scene, horizontal bool) float64 {
	if g.Units == "userSpaceOnUse" {
		if horizontal {
			return float64(scene.Width)
		}
		return float64(scene.Height)
	}
	return 1
}

func parseGradientStops(n *svgNode) []GradientStop {
	var stops []GradientStop
	for _, child := range n.Children {
		if child.Name != "stop" {
			continue
		}
		color := Black
		alpha := 1.0
		values := map[string]string{}
		for k, v := range child.Attrs {
			values[k] = v
		}
		if raw := values["style"]; raw != "" {
			for _, decl := range strings.Split(raw, ";") {
				kv := strings.SplitN(decl, ":", 2)
				if len(kv) == 2 {
					values[strings.ToLower(strings.TrimSpace(kv[0]))] = strings.TrimSpace(kv[1])
				}
			}
		}
		if raw := values["stop-color"]; raw != "" {
			if c, err := ParseColor(raw); err == nil {
				color = c
			}
		}
		if raw := values["stop-opacity"]; raw != "" {
			alpha = parseOpacity(raw, 1)
		}
		offset := 0.0
		if raw := values["offset"]; raw != "" {
			if strings.HasSuffix(strings.TrimSpace(raw), "%") {
				offset = parseLength(raw, 1, 0)
			} else {
				offset = parseLength(raw, 1, 0)
			}
		}
		color.A *= alpha
		stops = append(stops, GradientStop{Offset: clamp01(offset), Color: color})
	}
	sort.SliceStable(stops, func(i, j int) bool { return stops[i].Offset < stops[j].Offset })
	for i := 1; i < len(stops); i++ {
		if stops[i].Offset < stops[i-1].Offset {
			stops[i].Offset = stops[i-1].Offset
		}
	}
	return stops
}

func applySpread(t float64, method string) float64 {
	switch method {
	case "reflect":
		t = math.Mod(t, 2)
		if t < 0 {
			t += 2
		}
		if t > 1 {
			t = 2 - t
		}
	case "repeat":
		t -= math.Floor(t)
	default:
		t = clamp01(t)
	}
	return t
}

func sampleGradient(stops []GradientStop, t float64, spread string) Color {
	if len(stops) == 0 {
		return Transparent
	}
	t = applySpread(t, spread)
	if t <= stops[0].Offset {
		return stops[0].Color
	}
	last := stops[len(stops)-1]
	if t >= last.Offset {
		return last.Color
	}
	lo, hi := 0, len(stops)-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if stops[mid].Offset <= t {
			lo = mid
		} else {
			hi = mid
		}
	}
	span := stops[hi].Offset - stops[lo].Offset
	if span <= 1e-12 {
		return stops[hi].Color
	}
	return lerpColor(stops[lo].Color, stops[hi].Color, (t-stops[lo].Offset)/span)
}
