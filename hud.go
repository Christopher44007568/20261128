package main

import (
	"fmt"
	"image"
	"image/color"
)

var (
	colText   = color.RGBA{222, 232, 230, 255}
	colMuted  = color.RGBA{116, 139, 146, 255}
	colCyan   = color.RGBA{88, 218, 219, 255}
	colGreen  = color.RGBA{111, 226, 158, 255}
	colAmber  = color.RGBA{235, 170, 79, 255}
	colViolet = color.RGBA{188, 139, 255, 255}
	colPanel  = color.RGBA{9, 16, 23, 255}
)

func drawHeader(dst *image.RGBA, info FrameInfo) {
	drawTextShadow(dst, 38, 24, 3, colText, "VOLUME LOD STREAM")
	drawText(dst, 38, 54, 1, colMuted, "MEDICAL CHUNK CACHE / CPU SLICE RENDERER")
	right := "STANDARD LIBRARY GO  /  128^3  /  16^3 CHUNKS"
	drawText(dst, FrameWidth-40-textWidth(right, 1), 33, 1, colMuted, right)
	drawText(dst, FrameWidth-40-textWidth("4 LEVEL PYRAMID", 1), 51, 1, stateColor(info), "4 LEVEL PYRAMID")
	drawRule(dst, 38, 72, FrameWidth-76, color.RGBA{37, 55, 61, 255})
}

func drawSliceFrame(dst *image.RGBA, info FrameInfo) {
	x0, y0 := SliceX, SliceY
	x1, y1 := SliceX+SliceSize, SliceY+SliceSize
	edge := color.RGBA{61, 91, 98, 255}
	for x := x0; x < x1; x++ {
		dst.SetRGBA(x, y0, edge)
		dst.SetRGBA(x, y1-1, edge)
	}
	for y := y0; y < y1; y++ {
		dst.SetRGBA(x0, y, edge)
		dst.SetRGBA(x1-1, y, edge)
	}
	bracket := 24
	accent := stateColor(info)
	drawCorner(dst, x0, y0, 1, 1, bracket, accent)
	drawCorner(dst, x1-1, y0, -1, 1, bracket, accent)
	drawCorner(dst, x0, y1-1, 1, -1, bracket, accent)
	drawCorner(dst, x1-1, y1-1, -1, -1, bracket, accent)

	drawTextShadow(dst, x0+16, y0+16, 2, colCyan, "AXIAL SLICE")
	drawTextShadow(dst, x0+16, y0+42, 1, colMuted, "TRILINEAR LOD FIELD / HALO STITCHED")
	drawTextShadow(dst, x0+16, y1-26, 1, colMuted, "R")
	drawTextShadow(dst, x1-27, y1-26, 1, colMuted, "L")
	drawTextShadow(dst, x0+16, y0+66, 1, colMuted, "P")
	drawTextShadow(dst, x1-27, y0+66, 1, colMuted, "A")

	barLen := 96
	bx := x1 - barLen - 24
	by := y1 - 34
	fillRect(dst, bx, by, barLen, 2, colMuted)
	fillRect(dst, bx, by-4, 2, 9, colMuted)
	fillRect(dst, bx+barLen-2, by-4, 2, 9, colMuted)
	drawTextShadow(dst, bx, by+8, 1, colMuted, "5 CM")
}

func drawCorner(dst *image.RGBA, x, y, sx, sy, length int, c color.RGBA) {
	for i := 0; i < length; i++ {
		dst.SetRGBA(x+i*sx, y, c)
		dst.SetRGBA(x, y+i*sy, c)
	}
}

func drawPanel(dst *image.RGBA, stream *ChunkStream, info FrameInfo, stats RenderStats) {
	fillRect(dst, PanelX-18, SliceY-12, PanelWidth+36, SliceSize+12, colPanel)
	fillRect(dst, PanelX-18, SliceY-12, 3, SliceSize+12, stateColor(info))
	x := PanelX + 10

	drawText(dst, x, SliceY+2, 2, colMuted, fmt.Sprintf("FRAME %02d / %02d", info.Number, info.Total))
	state := info.State
	if info.Moved {
		state = "MOVED"
	}
	drawTextShadow(dst, x, SliceY+26, 4, stateColor(info), state)

	captionLines := wrapCaption(info.Caption, 42, 3)
	for i, line := range captionLines {
		drawText(dst, x, SliceY+68+i*14, 1, colText, line)
	}

	hit := info.Report.HitRate()
	hitColor := colGreen
	if hit < 0.995 {
		hitColor = colAmber
	}
	drawText(dst, x, SliceY+108, 2, colMuted, "CACHE HIT / FRAME")
	drawTextShadow(dst, x, SliceY+128, 5, hitColor, fmt.Sprintf("%05.1f%%", hit*100))
	drawBar(dst, x, SliceY+170, PanelWidth-58, 8, hit, hitColor, color.RGBA{29, 38, 43, 255})
	drawText(dst, x, SliceY+188, 2, colText,
		fmt.Sprintf("%d / %d REQUESTS", info.Report.Hits, info.Report.Visible))
	drawText(dst, x, SliceY+210, 1, colMuted,
		fmt.Sprintf("SESSION HIT %05.1f%%   FALLBACK %05.1f%%", info.Session*100, stats.FallbackRate()*100))

	drawRule(dst, x, SliceY+228, PanelWidth-54, colMuted)
	drawText(dst, x, SliceY+240, 2, colText, "LOD RESIDENCY")
	y := SliceY + 266
	for level := 0; level <= MaxLevel; level++ {
		total := stream.pyramid.ChunkCount(level)
		resident := stream.Resident(level)
		frac := float64(resident) / float64(total)
		lc := []color.RGBA{
			color.RGBA{71, 202, 162, 255},
			color.RGBA{88, 190, 219, 255},
			color.RGBA{118, 148, 219, 255},
			color.RGBA{188, 139, 255, 255},
		}[level]
		drawText(dst, x, y-5, 1, colMuted, fmt.Sprintf("L%d", level))
		drawBar(dst, x+30, y-2, 146, 8, frac, lc, color.RGBA{27, 35, 41, 255})
		drawText(dst, x+184, y-5, 1, colText, fmt.Sprintf("%03d/%03d", resident, total))
		y += 26
	}

	drawRule(dst, x, SliceY+380, PanelWidth-54, colMuted)
	drawText(dst, x, SliceY+392, 2, colText, "L0 CHUNK MAP")
	zSlab := chunkIndexForAxis(info.Camera.Center[2], BaseDim)
	drawText(dst, x+152, SliceY+395, 1, colMuted, fmt.Sprintf("Z SLAB %d", zSlab))
	drawChunkMap(dst, stream, info, x, SliceY+416, 13)

	drawText(dst, x, SliceY+542, 1, colText, "MISS -> PARENT LOD / NOT BLACK")
	drawText(dst, x, SliceY+558, 1, colText, "SEAM BLEND 3 VOX / HALO 1")
	drawText(dst, x, SliceY+574, 1, colMuted, fmt.Sprintf("CAM %.3f %.3f %.3f / %.2fX",
		info.Camera.Center[0], info.Camera.Center[1], info.Camera.Center[2], info.Camera.Zoom))
}

func drawChunkMap(dst *image.RGBA, stream *ChunkStream, info FrameInfo, x, y, cell int) {
	n := stream.pyramid.ChunksPerAxis(0)
	z := chunkIndexForAxis(info.Camera.Center[2], BaseDim)
	view := info.Camera.VisibleKeys(stream.pyramid, 0)
	inView := make(map[ChunkKey]bool, len(view))
	for _, key := range view {
		inView[key] = true
	}
	for cy := 0; cy < n[1]; cy++ {
		for cx := 0; cx < n[0]; cx++ {
			key := ChunkKey{Level: 0, X: cx, Y: cy, Z: z}
			c := color.RGBA{29, 34, 40, 255}
			if stream.Has(key) && inView[key] {
				c = color.RGBA{71, 202, 162, 255}
			} else if stream.Has(key) {
				c = color.RGBA{42, 101, 96, 255}
			} else if inView[key] {
				c = color.RGBA{112, 51, 58, 255}
			}
			fillRect(dst, x+cx*cell, y+cy*cell, cell-2, cell-2, c)
		}
	}

	drawText(dst, x+8*cell+14, y+2, 1, colGreen, "FINE")
	drawText(dst, x+8*cell+14, y+17, 1, colMuted, "COARSE")
	drawText(dst, x+8*cell+14, y+32, 1, color.RGBA{154, 80, 86, 255}, "MISS")
	drawText(dst, x+8*cell+14, y+53, 1, colMuted, "GRID")
	drawText(dst, x+8*cell+14, y+66, 1, colMuted, "16^3")
}

func drawBar(dst *image.RGBA, x, y, w, h int, frac float64, fg, bg color.RGBA) {
	fillRect(dst, x, y, w, h, bg)
	fw := int(clamp01(frac) * float64(w))
	fillRect(dst, x, y, fw, h, fg)
}

func drawRule(dst *image.RGBA, x, y, w int, c color.RGBA) {
	fillRect(dst, x, y, w, 1, c)
}

func wrapCaption(s string, maxChars, maxLines int) []string {
	words := []string{}
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ' ' {
			if i > start {
				words = append(words, s[start:i])
			}
			start = i + 1
		}
	}
	lines := []string{}
	line := ""
	for _, word := range words {
		if line == "" {
			line = word
			continue
		}
		if len(line)+1+len(word) <= maxChars {
			line += " " + word
			continue
		}
		lines = append(lines, line)
		line = word
		if len(lines) == maxLines-1 {
			break
		}
	}
	if line != "" && len(lines) < maxLines {
		lines = append(lines, line)
	}
	return lines
}

func stateColor(info FrameInfo) color.RGBA {
	if info.Moved {
		return colViolet
	}
	switch info.State {
	case "UNLOADED":
		return colAmber
	case "PARTIAL":
		return colCyan
	case "COMPLETE":
		return colGreen
	default:
		return colCyan
	}
}
