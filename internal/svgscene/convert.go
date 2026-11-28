package svgscene

import "fmt"

// Convert materializes every drawable source primitive as an internal Path.
// The shape matrix remains a local-to-viewport affine transform so stroke
// widths continue to live in the source user-space units.
func Convert(source *Scene) (*Scene, error) {
	out := source.Clone()
	out.Converted = true
	for i := range out.Shapes {
		sh := &out.Shapes[i]
		if len(sh.SourceAttrs) == 0 {
			continue
		}
		path, err := parseShape(sh.Source, sh.SourceAttrs)
		if err != nil {
			return nil, fmt.Errorf("shape %d (%s): %w", i, sh.Source, err)
		}
		if path.Empty() {
			return nil, fmt.Errorf("shape %d (%s): empty converted path", i, sh.Source)
		}
		sh.Path = path
		sh.LocalBounds = path.Bounds()
	}
	return out, nil
}
