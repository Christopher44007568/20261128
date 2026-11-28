package vtex

import (
	"fmt"
	"image"
	"image/color"
)

type ResidencyFrame struct {
	Frame        int
	Label        string
	Views        []PageView
	Stats        Stats
	EvictedTotal int
}

func CaptureResidency(cache *Cache, tex Texture, frame int, label string) ResidencyFrame {
	keys := tex.AllKeys()
	views := make([]PageView, 0, len(keys))
	for _, key := range keys {
		views = append(views, cache.PageView(key))
	}
	return ResidencyFrame{
		Frame:        frame,
		Label:        label,
		Views:        views,
		Stats:        cache.Stats(),
		EvictedTotal: len(cache.Evictions()),
	}
}

func RenderResidency(frames []ResidencyFrame) *image.RGBA {
	const w, h = 1280, 720
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	drawReportBackground(img)

	DrawTextShadow(img, 34, 24, "PAGE RESIDENCY / REFS / EVICTION", 3,
		color.RGBA{R: 228, G: 247, B: 242, A: 255}, color.RGBA{A: 255})
	DrawText(img, 36, 58,
		"L0 PAGE GRID + PARENT MIP TAIL    GREEN=REFERENCED   BLUE=RESIDENT R0   AMBER=PENDING",
		2, color.RGBA{R: 126, G: 178, B: 181, A: 255})

	panelX := []int{34, 443, 852}
	for i, frame := range frames {
		if i >= len(panelX) {
			break
		}
		drawResidencyPanel(img, panelX[i], 96, frame)
	}

	drawResidencyLegend(img)
	return img
}

func drawResidencyPanel(img *image.RGBA, x, y int, frame ResidencyFrame) {
	const panelW, panelH = 394, 540
	panel := image.Rect(x, y, x+panelW, y+panelH)
	blendRect(img, panel, color.RGBA{R: 8, G: 20, B: 27, A: 255}, 0.91)
	strokeRect(img, panel, 1, color.RGBA{R: 46, G: 82, B: 92, A: 255})
	accent := color.RGBA{R: 89, G: 219, B: 190, A: 255}
	if frame.Frame == 1 {
		accent = color.RGBA{R: 238, G: 173, B: 70, A: 255}
	}
	blendRect(img, image.Rect(x, y, x+panelW, y+4), accent, 1)
	DrawText(img, x+18, y+18, fmt.Sprintf("FRAME %02d", frame.Frame), 3,
		color.RGBA{R: 231, G: 247, B: 242, A: 255})
	DrawText(img, x+18, y+46, frame.Label, 2, accent)

	drawTextLabel := func(tx, ty int, text string) {
		DrawText(img, tx, ty, text, 1, color.RGBA{R: 133, G: 160, B: 168, A: 255})
	}
	drawTextLabel(x+22, y+76, "L0 / 4X4 / 64 KB EACH")

	cell, gap := 66, 6
	gridX, gridY := x+26, y+94
	for _, view := range frame.Views {
		if view.Key.Mip != 0 {
			continue
		}
		cx := gridX + view.Key.X*(cell+gap)
		cy := gridY + view.Key.Y*(cell+gap)
		drawPageCell(img, image.Rect(cx, cy, cx+cell, cy+cell), view, 2)
	}

	drawTextLabel(x+22, y+392, "L1 / 2X2")
	parentCell, parentGap := 44, 5
	for _, view := range frame.Views {
		if view.Key.Mip != 1 {
			continue
		}
		cx := x + 24 + view.Key.X*(parentCell+parentGap)
		cy := y + 410 + view.Key.Y*(parentCell+parentGap)
		drawPageCell(img, image.Rect(cx, cy, cx+parentCell, cy+parentCell), view, 1)
	}

	drawTextLabel(x+156, y+392, "L2 / ROOT")
	for _, view := range frame.Views {
		if view.Key.Mip != 2 {
			continue
		}
		cx, cy := x+154, y+410
		drawPageCell(img, image.Rect(cx, cy, cx+parentCell, cy+parentCell), view, 1)
	}

	stats := frame.Stats
	DrawText(img, x+236, y+410,
		fmt.Sprintf("RESIDENT %02d", stats.ResidentPages), 2,
		color.RGBA{R: 209, G: 229, B: 226, A: 255})
	DrawText(img, x+236, y+434,
		fmt.Sprintf("REFS %02d", stats.ReferencedPages), 2,
		color.RGBA{R: 74, G: 212, B: 157, A: 255})
	DrawText(img, x+236, y+458,
		fmt.Sprintf("R0 %02d   PIN %02d", stats.UnreferencedPages, stats.PinnedPages), 1,
		color.RGBA{R: 116, G: 175, B: 206, A: 255})
	DrawText(img, x+18, y+518,
		fmt.Sprintf("EVICTED TOTAL %02d   PENDING %02d", frame.EvictedTotal, stats.PendingPages), 2,
		color.RGBA{R: 224, G: 177, B: 93, A: 255})
}

func drawPageCell(img *image.RGBA, rect image.Rectangle, view PageView, scale int) {
	fill, stroke, ink := residencyPalette(view.State)
	fillRect(img, rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy(), fill)
	blendRect(img, image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+4), stroke, 1)
	strokeRect(img, rect, 1, stroke)

	coord := fmt.Sprintf("%d,%d", view.Key.X, view.Key.Y)
	DrawText(img, rect.Min.X+5, rect.Min.Y+7, coord, 1,
		color.RGBA{R: 190, G: 204, B: 207, A: 255})
	tag := pageCellTag(view)
	if scale > 1 {
		DrawText(img, rect.Min.X+8, rect.Min.Y+30, tag, 2, ink)
	} else {
		DrawText(img, rect.Min.X+5, rect.Min.Y+28, tag, 1, ink)
	}
}

func pageCellTag(view PageView) string {
	switch view.State {
	case PageReferenced:
		return fmt.Sprintf("R%d", view.Refs)
	case PagePinned:
		return "PIN"
	case PageStale:
		return "R0"
	case PagePending:
		return "WAIT"
	case PageEvicted:
		return "EV"
	default:
		return "--"
	}
}

func residencyPalette(state PageState) (color.RGBA, color.RGBA, color.RGBA) {
	switch state {
	case PageReferenced:
		return color.RGBA{R: 35, G: 105, B: 80, A: 255},
			color.RGBA{R: 75, G: 218, B: 158, A: 255},
			color.RGBA{R: 214, G: 255, B: 237, A: 255}
	case PageStale:
		return color.RGBA{R: 30, G: 65, B: 86, A: 255},
			color.RGBA{R: 79, G: 154, B: 197, A: 255},
			color.RGBA{R: 211, G: 239, B: 252, A: 255}
	case PagePinned:
		return color.RGBA{R: 88, G: 68, B: 31, A: 255},
			color.RGBA{R: 214, G: 166, B: 67, A: 255},
			color.RGBA{R: 255, G: 234, B: 179, A: 255}
	case PagePending:
		return color.RGBA{R: 102, G: 69, B: 23, A: 255},
			color.RGBA{R: 241, G: 171, B: 56, A: 255},
			color.RGBA{R: 255, G: 239, B: 197, A: 255}
	case PageEvicted:
		return color.RGBA{R: 67, G: 28, B: 35, A: 255},
			color.RGBA{R: 218, G: 89, B: 96, A: 255},
			color.RGBA{R: 255, G: 181, B: 180, A: 255}
	default:
		return color.RGBA{R: 17, G: 31, B: 38, A: 255},
			color.RGBA{R: 47, G: 67, B: 74, A: 255},
			color.RGBA{R: 104, G: 124, B: 129, A: 255}
	}
}

func drawResidencyLegend(img *image.RGBA) {
	y := 676
	x := 36
	items := []struct {
		state PageState
		text  string
	}{
		{PageReferenced, "REFERENCED"},
		{PageStale, "STALE R0"},
		{PagePinned, "PINNED PARENT"},
		{PagePending, "PENDING"},
		{PageEvicted, "EVICTED"},
		{PageCold, "NOT RESIDENT"},
	}
	for _, item := range items {
		fill, stroke, ink := residencyPalette(item.state)
		fillRect(img, x, y+3, 20, 14, fill)
		strokeRect(img, image.Rect(x, y+3, x+20, y+17), 1, stroke)
		DrawText(img, x+28, y+5, item.text, 2, ink)
		x += TextWidth(item.text, 2) + 76
	}
}

func drawReportBackground(img *image.RGBA) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		t := float64(y) / float64(img.Bounds().Dy())
		r := uint8(5 + 5*t)
		g := uint8(15 + 20*t)
		b := uint8(22 + 23*t)
		fillRect(img, 0, y, img.Bounds().Dx(), 1, color.RGBA{R: r, G: g, B: b, A: 255})
	}
	fillRect(img, 0, 0, img.Bounds().Dx(), 3, color.RGBA{R: 82, G: 219, B: 184, A: 255})
}
