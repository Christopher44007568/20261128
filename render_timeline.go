package main

import "image"

// RenderResidencyTimeline draws one row per frame. Each row shows the frame's
// resident pages in a fixed number of columns; cell color is the clipmap
// level and the border marks loading (red) / conservative margin (green).
// Rows are left-aligned so growing and shrinking residency is visible.
func RenderResidencyTimeline(res *Result, cached bool) *image.RGBA {
	const (
		cols    = 40
		cell    = 8
		gap     = 1
		headerH = 30
		legendH = 22
	)
	W := 12 + cols*(cell+gap)
	H := headerH + frameCount*(cell+gap) + legendH
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fillRect(img, 0, 0, W, H, colBG)

	title := "PAGE RESIDENCY TIMELINE: NAIVE"
	if cached {
		title = "PAGE RESIDENCY TIMELINE: CACHED"
	}
	drawText(img, 8, 6, 1, title, colText)

	for f := 0; f < frameCount; f++ {
		snap := res.Snaps[f]
		states := snap.NaiveSnap
		if cached {
			states = snap.CachedSnap
		}
		ids := sortedPageIDs(states)
		y := headerH + f*(cell+gap)
		for i, id := range ids {
			if i >= cols {
				break
			}
			x := 8 + i*(cell+gap)
			// State takes visual priority; level hue is kept for active pages.
			switch states[id] {
			case PageLoading:
				fillRect(img, x, y, cell, cell, colLoading)
			case PageMargin:
				fillRect(img, x, y, cell, cell, colMargin)
			default:
				fillRect(img, x, y, cell, cell, levelColor(id.Level))
			}
		}
	}

	lx, ly := 8, H-15
	for l := 0; l < levels; l++ {
		fillRect(img, lx, ly, 8, 8, levelColor(l))
		drawText(img, lx+10, ly+1, 1, "L"+itoa(l), colText)
		lx += 24
	}
	fillRect(img, lx, ly, 8, 8, colLoading)
	drawText(img, lx+10, ly+1, 1, "LOAD", colText)
	lx += 52
	fillRect(img, lx, ly, 8, 8, colMargin)
	drawText(img, lx+10, ly+1, 1, "MARGIN", colText)
	return img
}
