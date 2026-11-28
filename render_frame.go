package main

import "image"

const panelW = viewPx

// RenderFrame draws the side-by-side naive vs cached viewport for one frame.
func RenderFrame(res *Result, f int) *image.RGBA {
	snap := res.Snaps[f]
	W := 10 + panelW + 10 + panelW + 10
	H := 24 + panelW + 10
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fillRect(img, 0, 0, W, H, colBG)

	drawText(img, 8, 8, 1, "FRAME "+itoa(f)+"  LIGHT GEN G"+itoa(snap.Gen), colText)

	leftX := 8
	rightX := 8 + panelW + 10
	renderPanel(img, res, snap, leftX, 22, snap.NaiveGrid, snap.NaiveSnap, "NAIVE", colNaive)
	renderPanel(img, res, snap, rightX, 22, snap.CachedGrid, snap.CachedSnap, "CACHED", colCached)
	return img
}

func renderPanel(img *image.RGBA, res *Result, snap FrameSnap, ox, oy int,
	shade []float64, states map[PageID]PageState, label string, labelCol RGBA) {
	fillRect(img, ox, oy, panelW, panelW, colGround)

	// Shadow field.
	n := viewPx / sampleStep
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			t := shade[j*n+i]
			fillRect(img, ox+i*sampleStep, oy+j*sampleStep, sampleStep, sampleStep, shadeColor(t))
		}
	}

	// Page grid + state borders + page numbers. Only clipmap L0/L1 tiles are
	// small enough to label legibly inside a 180px viewport.
	drawPageOverlay(img, res, snap, ox, oy, states)

	// Trees on top so the canopy that casts the shadow is visible.
	drawTrees(img, res.World, snap.Cam, ox, oy)

	rectBorder(img, ox, oy, panelW, panelW, colText)
	// Strategy tag in the lower-left corner.
	fillRect(img, ox+2, oy+panelW-16, textWidth(label, 2)+6, 14, colBG)
	drawText(img, ox+5, oy+panelW-14, 2, label, labelCol)
}

func drawPageOverlay(img *image.RGBA, res *Result, snap FrameSnap, ox, oy int,
	states map[PageID]PageState) {
	cam := snap.Cam
	worldLeft := cam.X - viewPx/2
	worldTop := cam.Y - viewPx/2

	for id, st := range states {
		size := tileSize(id.Level)
		if size < tilePx || size > viewPx {
			continue
		}
		wx0 := float64(id.TX)*size - worldLeft
		wy0 := float64(id.TY)*size - worldTop
		px0 := ox + int(wx0)
		py0 := oy + int(wy0)
		px1 := ox + int(wx0+size)
		py1 := oy + int(wy0+size)
		if px1 <= ox || py1 <= oy || px0 >= ox+panelW || py0 >= oy+panelW {
			continue
		}
		var line RGBA
		switch st {
		case PageLoading:
			line = colLoading
		case PageMargin:
			line = colMargin
		default:
			line = colGrid
		}
		rectBorder(img, maxInt(px0, ox), maxInt(py0, oy),
			minInt(px1, ox+panelW)-maxInt(px0, ox),
			minInt(py1, oy+panelW)-maxInt(py0, oy), line)

		// Page number in the tile's corner; orange when ready, red while
		// loading, green when held only by the conservative margin.
		if id.Level <= 1 {
			num := id.TY*tileCount(id.Level) + id.TX
			tc := colReady
			if st == PageLoading {
				tc = colLoading
			} else if st == PageMargin {
				tc = colMargin
			}
			drawText(img, maxInt(px0, ox)+1, maxInt(py0, oy)+1, 1, itoa(num%100), tc)
		}
	}
}

func drawTrees(img *image.RGBA, w *World, cam Camera, ox, oy int) {
	worldLeft := cam.X - viewPx/2
	worldTop := cam.Y - viewPx/2
	for _, t := range w.Trees {
		px := ox + int(t.X-worldLeft)
		py := oy + int(t.Y-worldTop)
		if px < ox-8 || py < oy-8 || px > ox+panelW+8 || py > oy+panelW+8 {
			continue
		}
		fillCircle(img, px, py, int(t.Radius*0.45), colTree)
	}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [16]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
