package imagediff

import "image"

// RenderTriptych places reference, current and heatmap side by side with
// labels and a dark gutter, giving one PNG for visual triage.
func RenderTriptych(golden, current, heatmap *image.NRGBA) *image.NRGBA {
	w, h := golden.Bounds().Dx(), golden.Bounds().Dy()
	gutter := 6
	header := 16
	totalW := w*3 + gutter*4
	totalH := h + header + gutter*2
	c := newCanvas(totalW, totalH)
	c.fillRect(c.img.Bounds(), [3]uint8{24, 24, 28})

	xs := []int{gutter, gutter*2 + w, gutter*3 + w*2}
	labels := []string{"REF GOLDEN", "CURRENT", "ERROR HEATMAP"}
	for i, src := range []*image.NRGBA{golden, current, heatmap} {
		drawText(c, xs[i], 3, 1, labels[i], [3]uint8{230, 230, 230})
		blit(c, src, xs[i], header+gutter)
	}
	return c.img
}

func blit(dst *nrgbaCanvas, src *image.NRGBA, ox, oy int) {
	b := src.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, g, bl := pixel(src, b.Min.X+x, b.Min.Y+y)
			dst.set(ox+x, oy+y, [3]uint8{r, g, bl})
		}
	}
}
