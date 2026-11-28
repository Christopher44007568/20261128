package main

import "image"

// RenderStrip lays every frame out as a 10-column thumbnail sheet so the
// walkthrough can be read as continuous frames.
func RenderStrip(res *Result, cached bool) *image.RGBA {
	const (
		cols    = 10
		thumb   = 96
		gap     = 6
		labelH  = 12
		headerH = 20
	)
	rows := (frameCount + cols - 1) / cols
	W := 10 + cols*(thumb+gap)
	H := headerH + rows*(thumb+labelH+gap) + 6
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fillRect(img, 0, 0, W, H, colBG)

	title := "SHADOW PAGES: NAIVE"
	if cached {
		title = "SHADOW PAGES: CACHED"
	}
	drawText(img, 8, 5, 1, title, colText)

	for f := 0; f < frameCount; f++ {
		col := f % cols
		row := f / cols
		ox := 8 + col*(thumb+gap)
		oy := headerH + row*(thumb+labelH+gap)
		snap := res.Snaps[f]
		grid := snap.NaiveGrid
		states := snap.NaiveSnap
		if cached {
			grid = snap.CachedGrid
			states = snap.CachedSnap
		}
		renderThumbnail(img, res, snap, ox, oy, thumb, grid, states)
		drawText(img, ox+1, oy+thumb+1, 1,
			"F"+itoa(f)+" G"+itoa(snap.Gen), colMuted)
	}
	return img
}

func renderThumbnail(img *image.RGBA, res *Result, snap FrameSnap, ox, oy, size int,
	shade []float64, states map[PageID]PageState) {
	fillRect(img, ox, oy, size, size, colGround)
	n := viewPx / sampleStep
	cell := size / n
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			t := shade[j*n+i]
			px := ox + i*cell
			py := oy + j*cell
			fillRect(img, px, py, cell, cell, shadeColor(t))
		}
	}
	// Lightweight page overlay: level-1 tiles only to keep thumbnails legible.
	cam := snap.Cam
	worldLeft := cam.X - viewPx/2
	worldTop := cam.Y - viewPx/2
	scale := float64(size) / float64(viewPx)
	for id, st := range states {
		if id.Level != 1 {
			continue
		}
		ts := tileSize(id.Level)
		wx0 := float64(id.TX)*ts - worldLeft
		wy0 := float64(id.TY)*ts - worldTop
		px0 := ox + int(wx0*scale)
		py0 := oy + int(wy0*scale)
		dim := int(ts * scale)
		line := colGrid
		if st == PageLoading {
			line = colLoading
		} else if st == PageMargin {
			line = colMargin
		}
		rectBorder(img, px0, py0, dim, dim, line)
	}
	drawTreesScaled(img, res.World, cam, ox, oy, scale)
	rectBorder(img, ox, oy, size, size, colMuted)
}

func drawTreesScaled(img *image.RGBA, w *World, cam Camera, ox, oy int, scale float64) {
	worldLeft := cam.X - viewPx/2
	worldTop := cam.Y - viewPx/2
	for _, t := range w.Trees {
		px := ox + int((t.X-worldLeft)*scale)
		py := oy + int((t.Y-worldTop)*scale)
		r := maxInt(2, int(t.Radius*0.7*scale))
		fillCircle(img, px, py, r, colTree)
	}
}
