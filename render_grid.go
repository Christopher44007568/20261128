package main

import "image"

// RenderResidencyGrid draws the physical page-pool contents at sampled
// frames: each cell is one page, colored by clipmap level, with a border
// encoding ready/loading/margin state. Frame blocks are sized to their
// actual row count so nothing overlaps.
func RenderResidencyGrid(res *Result, cached bool) *image.RGBA {
	const (
		cellW   = 78
		cellH   = 26
		cols    = 8
		gap     = 4
		maxRows = 4
		maxCell = cols * maxRows
	)
	sampleFrames := []int{0, 20, 40, 60, 80, 100}

	type block struct {
		frame  int
		gen    int
		ids    []PageID
		states map[PageID]PageState
		rows   int
	}
	blocks := make([]block, 0, len(sampleFrames))
	for _, f := range sampleFrames {
		if f >= len(res.Snaps) {
			continue
		}
		snap := res.Snaps[f]
		states := snap.NaiveSnap
		if cached {
			states = snap.CachedSnap
		}
		ids := sortedPageIDs(states)
		if len(ids) > maxCell {
			ids = ids[:maxCell]
		}
		rows := (len(ids) + cols - 1) / cols
		if rows == 0 {
			rows = 1
		}
		blocks = append(blocks, block{f, snap.Gen, ids, states, rows})
	}

	const (
		headerH  = 26
		blockGap = 12
		labelH   = 14
	)
	W := 12 + cols*(cellW+gap)
	H := headerH + 8
	for _, b := range blocks {
		H += labelH + b.rows*(cellH+gap) + blockGap
	}

	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fillRect(img, 0, 0, W, H, colBG)
	title := "POOL: NAIVE GRID"
	if cached {
		title = "POOL: CACHED GRID"
	}
	drawText(img, 8, 7, 1, title, colText)

	y := headerH
	for _, b := range blocks {
		drawText(img, 8, y, 1, "FRAME "+itoa(b.frame)+" GEN "+itoa(b.gen), colMuted)
		y += labelH
		for i, id := range b.ids {
			col := i % cols
			row := i / cols
			cx := 8 + col*(cellW+gap)
			cy := y + row*(cellH+gap)
			fillRect(img, cx, cy, cellW, cellH, levelColor(id.Level))
			border := colText
			switch b.states[id] {
			case PageLoading:
				border = colLoading
			case PageMargin:
				border = colMargin
			}
			rectBorder(img, cx, cy, cellW, cellH, border)
			drawText(img, cx+3, cy+3, 1,
				"L"+itoa(id.Level)+" "+itoa(id.TX)+","+itoa(id.TY), colBG)
			drawText(img, cx+3, cy+14, 1, "G"+itoa(id.Gen), colBG)
		}
		y += b.rows*(cellH+gap) + blockGap
	}
	return img
}
