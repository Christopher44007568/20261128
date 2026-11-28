package main

import (
	"image"
	"image/color"
	"path/filepath"

	"shadowbias/internal/art"
	"shadowbias/internal/render"
)

var (
	sheetBG  = color.RGBA{9, 12, 18, 255}
	sheetFG  = color.RGBA{232, 238, 246, 255}
	sheetDim = color.RGBA{142, 154, 171, 255}
	accent   = color.RGBA{255, 46, 92, 255}
	castBlue = color.RGBA{54, 150, 255, 255}
)

func writeSheets(outDir string, variants []variant, contacts, stripes []render.Frame, fullSlope, noneSlope, fullGap, noneGap, overGap render.Frame) error {
	contactSheet := contactSweep(variants, contacts, stripes)
	if err := savePNG(filepath.Join(outDir, "contact_bias_sweep.png"), contactSheet); err != nil {
		return err
	}
	scenarios := scenarioSheet(fullSlope, noneSlope, fullGap, overGap)
	if err := savePNG(filepath.Join(outDir, "scenario_checks.png"), scenarios); err != nil {
		return err
	}
	return nil
}

func contactSweep(variants []variant, contacts, stripes []render.Frame) *image.RGBA {
	const (
		w, h   = 384, 256
		margin = 24
		gap    = 14
		header = 76
		rowGap = 18
		labelH = 30
		footer = 46
	)
	sheetW := margin*2 + len(variants)*w + (len(variants)-1)*gap
	sheetH := header + labelH + h + rowGap + labelH + h + footer
	img := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	art.FillRect(img, img.Bounds(), sheetBG)
	art.DrawTextShadow(img, margin, 16, "SHADOW BIAS: CONTACT + ACNE SWEEP", 3, sheetFG)
	art.DrawText(img, margin, 48, "PURE GO SOFTWARE RASTERIZER / 640 X 640 LIGHT DEPTH MAP", 1, sheetDim)

	row1Y := header + labelH
	row2Y := row1Y + h + rowGap + labelH
	art.DrawTextShadow(img, margin, header, "CONTACT CLOSE-UP", 2, sheetFG)
	art.DrawTextShadow(img, margin, row1Y+h+rowGap, "SLOPE STRIPE PIXEL MAP", 2, sheetFG)
	for i, v := range variants {
		x := margin + i*(w+gap)
		drawTile(img, x, row1Y, contacts[i], []string{v.Title, v.Detail})
		drawTile(img, x, row2Y, stripes[i], []string{v.Title, "RED=ACNE  BLUE=CAST SHADOW"})
	}
	legendY := sheetH - footer + 12
	DrawLegend(img, margin, legendY, accent, "SELF-SHADOW ACNE")
	DrawLegend(img, margin+250, legendY, castBlue, "REAL CAST SHADOW")
	art.DrawText(img, margin+500, legendY, "CONTACT ROI = 0.24 M", 1, sheetDim)
	art.DrawText(img, sheetW-margin-art.TextWidth("GO / STDLIB ONLY", 1), legendY, "GO / STDLIB ONLY", 1, sheetDim)
	return img
}

func scenarioSheet(fullSlope, noneSlope, fullGap, overGap render.Frame) *image.RGBA {
	const (
		w, h   = 384, 256
		margin = 24
		gap    = 16
		header = 66
		footer = 46
	)
	sheetW := margin*2 + w*2 + gap
	sheetH := header + h*2 + gap*2 + footer
	img := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	art.FillRect(img, img.Bounds(), sheetBG)
	art.DrawTextShadow(img, margin, 16, "THIN WALL + SLOPE / REAL GAP", 3, sheetFG)
	art.DrawText(img, margin, 50, "SAME 640 TAP SHADOW MAP ACROSS VARIANTS", 1, sheetDim)
	x0, x1 := margin, margin+w+gap
	y0, y1 := header, header+h+gap
	drawTile(img, x0, y0, fullSlope, []string{"FULL: NO RAMP ACNE", "BLUE WALL SHADOW STAYS CONNECTED"})
	drawTile(img, x1, y0, noneSlope, []string{"NO BIAS: STRIPED SELF-SHADOW", "SAME RAMPS AND LIGHT"})
	drawTile(img, x0, y1, fullGap, []string{"FULL: 0.13 M AIR GAP", "SHADOW SURVIVES UNDER SLAB"})
	drawTile(img, x1, y1, overGap, []string{"OVER-BIAS: SHADOW ERASED", "VISIBLE GAP EXPOSES THE FAILURE"})
	legendY := sheetH - footer + 12
	DrawLegend(img, margin, legendY, accent, "ACNE PIXEL")
	DrawLegend(img, margin+170, legendY, castBlue, "CAST SHADOW PIXEL")
	art.DrawText(img, margin+390, legendY, "CONTACT + SILHOUETTE MUST BOTH SURVIVE", 1, sheetDim)
	return img
}

func drawTile(dst *image.RGBA, x, y int, frame render.Frame, lines []string) {
	art.Blit(dst, frame.Image, x, y)
	art.Border(dst, image.Rect(x, y, x+frame.Width, y+frame.Height), color.RGBA{52, 62, 76, 255}, 1)
	maxW := 0
	for _, line := range lines {
		maxW = max(maxW, art.TextWidth(line, 1))
	}
	art.BlendRect(dst, image.Rect(x+5, y+5, x+15+maxW, y+35), color.RGBA{3, 6, 10, 255}, .72)
	if len(lines) > 0 {
		art.DrawTextShadow(dst, x+10, y+9, lines[0], 1, sheetFG)
	}
	if len(lines) > 1 {
		art.DrawText(dst, x+10, y+23, lines[1], 1, sheetDim)
	}
}

func DrawLegend(img *image.RGBA, x, y int, c color.RGBA, label string) {
	art.FillRect(img, image.Rect(x, y, x+10, y+10), c)
	art.DrawText(img, x+16, y+1, label, 1, sheetDim)
}
