package svgscene

import (
	"fmt"
	"sort"
	"strings"
)

func resolveClips(scene *Scene, nodes map[string]*svgNode) error {
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		n := nodes[id]
		units := "userSpaceOnUse"
		if strings.EqualFold(gradientAttr(n, "clippathunits"), "objectBoundingBox") {
			units = "objectBoundingBox"
		}
		transform := Identity
		if raw := gradientAttr(n, "transform"); raw != "" {
			m, err := parseTransform(raw)
			if err != nil {
				scene.Warnings = append(scene.Warnings, fmt.Sprintf("clipPath %s transform: %v", id, err))
			} else {
				transform = m
			}
		}
		clip := &ClipPath{ID: id, Units: units, Transform: transform}
		base := defaultStyle()
		if err := collectClipShapes(clip, n, base, Identity); err != nil {
			scene.Warnings = append(scene.Warnings, fmt.Sprintf("clipPath %s: %v", id, err))
		}
		scene.ClipPaths[id] = clip
	}
	return nil
}

func collectClipShapes(clip *ClipPath, parent *svgNode, inherited styleState, parentMatrix Matrix) error {
	for _, n := range parent.Children {
		style, err := applyStyle(inherited, n.Attrs)
		if err != nil {
			return err
		}
		local := Identity
		if raw := strings.TrimSpace(n.Attrs["transform"]); raw != "" {
			local, err = parseTransform(raw)
			if err != nil {
				return err
			}
		}
		matrix := parentMatrix.Mul(local)
		if n.Name == "g" {
			if err := collectClipShapes(clip, n, style, matrix); err != nil {
				return err
			}
			continue
		}
		if !shapeIsSupported(n.Name) {
			continue
		}
		path, err := parseShape(n.Name, n.Attrs)
		if err != nil {
			return err
		}
		if path.Empty() {
			continue
		}
		clip.Shapes = append(clip.Shapes, ClipShape{
			Path: path, Transform: matrix, FillRule: style.FillRule,
			BBox: path.Bounds(), Source: n.Name,
		})
	}
	return nil
}
