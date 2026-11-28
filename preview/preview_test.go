package preview_test

import (
	"image/color"
	"testing"

	"assetpack/fixtures"
	"assetpack/preview"
	"assetpack/scan"
)

func TestCellColorsMatchBadges(t *testing.T) {
	report := scan.Run(fixtures.MissingTexture())
	img, layout := preview.Render(report)

	if len(layout.Cells) != len(report.Nodes) {
		t.Fatalf("cells=%d nodes=%d", len(layout.Cells), len(report.Nodes))
	}
	for _, cell := range layout.Cells {
		want := preview.ColorForBadge(cell.Node.Badge)
		cx, cy := cell.X+cell.Size/2, cell.Y+cell.Size/2
		r, g, b, _ := img.At(cx, cy).RGBA()
		got := color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 255}
		light := lighter(want)
		if got != want && got != light {
			t.Errorf("cell %s badge %s rendered with wrong color %+v",
				cell.Node.ID, cell.Node.Badge, got)
		}
	}
}

func TestPreviewIsNeverAllBlack(t *testing.T) {
	for _, report := range []*scan.Report{
		scan.Run(fixtures.Complete()),
		scan.Run(fixtures.MissingTexture()),
		scan.Run(fixtures.Cycle()),
		scan.Run(fixtures.DuplicateID()),
	} {
		img, _ := preview.Render(report)
		bounds := img.Bounds()
		var nonBlack int
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r|g|b != 0 {
					nonBlack++
				}
			}
		}
		if nonBlack == 0 {
			t.Errorf("preview for %s is entirely black", report.PackageName)
		}
	}
}

func TestDistinctBadgeColors(t *testing.T) {
	badges := []string{
		scan.BadgeOK,
		scan.BadgeMissingTex,
		scan.BadgeMissingRef,
		scan.BadgeDuplicateID,
		scan.BadgeCycle,
	}
	seen := map[color.RGBA]string{}
	for _, badge := range badges {
		c := preview.ColorForBadge(badge)
		if c.R == 0 && c.G == 0 && c.B == 0 {
			t.Errorf("badge %s maps to black", badge)
		}
		if other, ok := seen[c]; ok {
			t.Errorf("badges %q and %q share color %+v", other, badge, c)
		}
		seen[c] = badge
	}
}

func lighter(c color.RGBA) color.RGBA {
	scale := func(v uint8) uint8 {
		s := uint16(v) + 70
		if s > 255 {
			s = 255
		}
		return uint8(s)
	}
	return color.RGBA{R: scale(c.R), G: scale(c.G), B: scale(c.B), A: 255}
}
