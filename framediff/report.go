package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// WriteSideBySide renders A | B | diff panels into one PNG and marks the
// first divergence with a crosshair on every panel.
func WriteSideBySide(path string, a, b *RunDir, diff *DiffResult) error {
	w, h := a.Record.Width, a.Record.Height
	const gap = 8
	out := image.NewRGBA(image.Rect(0, 0, w*3+gap*2, h))
	panelBg := color.RGBA{60, 60, 66, 255}
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i+0] = panelBg.R
		out.Pix[i+1] = panelBg.G
		out.Pix[i+2] = panelBg.B
		out.Pix[i+3] = 255
	}
	blit := func(src []byte, x0 int) {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				s := (y*w + x) * 4
				d := out.PixOffset(x0+x, y)
				copy(out.Pix[d:d+4], src[s:s+4])
			}
		}
	}
	blit(a.Pixels, 0)
	blit(b.Pixels, w+gap)

	// Diff heatmap panel: identical pixels dimmed, differences in hot color.
	x0 := 2 * (w + gap)
	for idx := 0; idx < w*h; idx++ {
		off := idx * 4
		x, y := idx%w, idx/w
		d := out.PixOffset(x0+x, y)
		if equalPixel(a.Pixels[off:off+4], b.Pixels[off:off+4]) {
			out.Pix[d+0] = a.Pixels[off+0] / 3
			out.Pix[d+1] = a.Pixels[off+1] / 3
			out.Pix[d+2] = a.Pixels[off+2] / 3
			out.Pix[d+3] = 255
		} else {
			out.Pix[d+0] = 255
			out.Pix[d+1] = 48
			out.Pix[d+2] = 220
			out.Pix[d+3] = 255
		}
	}

	if diff.First != nil {
		mark := color.RGBA{255, 32, 32, 255}
		for _, px0 := range []int{0, w + gap, 2 * (w + gap)} {
			drawCross(out, px0+diff.First.X, diff.First.Y, 6, mark)
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

func drawCross(img *image.RGBA, cx, cy, r int, col color.RGBA) {
	bounds := img.Bounds()
	set := func(x, y int) {
		if x >= bounds.Min.X && x < bounds.Max.X && y >= bounds.Min.Y && y < bounds.Max.Y {
			off := img.PixOffset(x, y)
			img.Pix[off+0] = col.R
			img.Pix[off+1] = col.G
			img.Pix[off+2] = col.B
			img.Pix[off+3] = 255
		}
	}
	for d := -r; d <= r; d++ {
		set(cx+d, cy)
		set(cx, cy+d)
	}
	// Small ring around the crosshair.
	for d := -r - 2; d <= r+2; d++ {
		set(cx+d, cy-r-2)
		set(cx+d, cy+r+2)
		set(cx-r-2, cy+d)
		set(cx+r+2, cy+d)
	}
}

// WriteReport emits the provenance table and divergence summary as Markdown.
func WriteReport(path string, a, b *RunDir, diff *DiffResult) error {
	var sb strings.Builder
	ra, rb := a.Record, b.Record
	sb.WriteString("# Frame Comparison Report\n\n")
	fmt.Fprintf(&sb, "| field | A | B |\n|---|---|---|\n")
	fmt.Fprintf(&sb, "| scene hash | `%s` | `%s` |\n", short(ra.SceneHash), short(rb.SceneHash))
	fmt.Fprintf(&sb, "| pixel hash | `%s` | `%s` |\n", short(ra.PixelHash), short(rb.PixelHash))
	fmt.Fprintf(&sb, "| size | %dx%d | %dx%d |\n\n", ra.Width, ra.Height, rb.Width, rb.Height)

	sb.WriteString("## Recorded Fields\n\n")
	fmt.Fprintf(&sb, "- camera equal: %v\n", diff.CameraEqual)
	fmt.Fprintf(&sb, "- light equal: %v\n", diff.LightEqual)
	fmt.Fprintf(&sb, "- materials equal: %v\n", diff.MaterialsEqual)
	fmt.Fprintf(&sb, "- instances equal: %v\n", diff.InstancesEqual)
	fmt.Fprintf(&sb, "- draw order equal: %v\n\n", diff.DrawOrderEqual)

	sb.WriteString("## Draw Order\n\n")
	fmt.Fprintf(&sb, "| seq | A | B |\n|---|---|---|\n")
	n := len(ra.DrawOrder)
	if len(rb.DrawOrder) > n {
		n = len(rb.DrawOrder)
	}
	for i := 0; i < n; i++ {
		la, lb := "-", "-"
		if i < len(ra.DrawOrder) {
			d := ra.DrawOrder[i]
			la = fmt.Sprintf("%s/%s (%d px)", d.Instance, d.Material, d.Pixels)
		}
		if i < len(rb.DrawOrder) {
			d := rb.DrawOrder[i]
			lb = fmt.Sprintf("%s/%s (%d px)", d.Instance, d.Material, d.Pixels)
		}
		fmt.Fprintf(&sb, "| %d | %s | %s |\n", i, la, lb)
	}
	sb.WriteString("\n")

	if diff.Identical {
		sb.WriteString("## Result\n\nFrames are pixel-identical.\n")
	} else {
		pct := float64(diff.DiffPixels) / float64(diff.TotalPixels) * 100
		fmt.Fprintf(&sb, "## Result\n\nDiffering pixels: %d / %d (%.2f%%)\n\n",
			diff.DiffPixels, diff.TotalPixels, pct)
		fmt.Fprintf(&sb, "Diff bounding box: (%d,%d)-(%d,%d)\n\n",
			diff.BBox[0], diff.BBox[1], diff.BBox[2], diff.BBox[3])
		f := diff.First
		fmt.Fprintf(&sb, "### First Divergence\n\nPixel (%d, %d) — marked with a red crosshair in sidebyside.png\n\n",
			f.X, f.Y)
		fmt.Fprintf(&sb, "| side | color | produced by |\n|---|---|---|\n")
		fmt.Fprintf(&sb, "| A | rgba(%d,%d,%d,%d) | %s |\n",
			f.ColorA[0], f.ColorA[1], f.ColorA[2], f.ColorA[3], drawCallLabel(ra, f.SeqA))
		fmt.Fprintf(&sb, "| B | rgba(%d,%d,%d,%d) | %s |\n\n",
			f.ColorB[0], f.ColorB[1], f.ColorB[2], f.ColorB[3], drawCallLabel(rb, f.SeqB))

		sb.WriteString("### Provenance (differing pixels per draw call)\n\n")
		fmt.Fprintf(&sb, "| side | draw call | diff pixels |\n|---|---|---|\n")
		writeOwned(&sb, "A", ra, diff.OwnedA)
		writeOwned(&sb, "B", rb, diff.OwnedB)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

func writeOwned(sb *strings.Builder, side string, rec *FrameRecord, owned map[int32]int) {
	seqs := make([]int, 0, len(owned))
	for seq := range owned {
		seqs = append(seqs, int(seq))
	}
	sort.Ints(seqs)
	for _, seq := range seqs {
		fmt.Fprintf(sb, "| %s | %s | %d |\n",
			side, drawCallLabel(rec, int32(seq)), owned[int32(seq)])
	}
}

func short(hash string) string {
	if len(hash) > 16 {
		return hash[:16]
	}
	return hash
}
