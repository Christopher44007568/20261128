package scene

import (
	"fmt"
	"image"
	"image/color"
	"strings"
)

var (
	overlayInk      = color.RGBA{235, 241, 248, 255}
	overlayMuted    = color.RGBA{165, 185, 205, 255}
	overlayPanel    = color.RGBA{7, 12, 21, 226}
	overlayError    = color.RGBA{255, 184, 76, 255}
	overlayMaterial = color.RGBA{255, 93, 163, 255}
	overlayOK       = color.RGBA{94, 225, 168, 255}
)

func drawOverlays(dst *image.RGBA, loaded *LoadedScene, camera viewCamera) {
	drawFailurePanel(dst, loaded)
	for i := range loaded.Objects {
		object := &loaded.Objects[i]
		if object.ModelFailure == nil && object.MaterialFailure == nil {
			continue
		}
		anchor := object.Spec.Position
		anchor[1] += 0.8 * object.Spec.Scale[1]
		point := camera.project(vec3(anchor))
		if point.Visible {
			drawObjectTag(dst, point, object)
		}
	}
}

func drawFailurePanel(dst *image.RGBA, loaded *LoadedScene) {
	var lines []string
	var accent color.RGBA
	if len(loaded.Failures) == 0 {
		accent = overlayOK
		lines = []string{
			"SCENE: " + strings.ToUpper(loaded.Manifest.Name),
			"ALL ASSETS RESOLVED",
			fmt.Sprintf("OBJECTS: %d", len(loaded.Objects)),
		}
	} else {
		accent = overlayError
		lines = []string{
			"SCENE: " + strings.ToUpper(loaded.Manifest.Name),
			fmt.Sprintf("RESOURCE FAILURES: %d", len(loaded.Failures)),
			"NO SAME-NAME FALLBACK WAS ATTEMPTED",
			"",
		}
		for i, failure := range loaded.Failures {
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, failureTitle(failure)))
			lines = append(lines, "SOURCE: "+failure.SourcePath)
			if failure.Override != "" {
				lines = append(lines, "OVERRIDE: "+failure.Override+" (TERMINAL)")
			}
			if len(failure.Attempts) > 0 {
				lines = append(lines, "FIRST EXACT CANDIDATE: "+failure.Attempts[0])
			}
			lines = append(lines, fmt.Sprintf("TRIED: %d EXACT PATH(S) - FULL LIST IN JSON", len(failure.Attempts)))
			if i != len(loaded.Failures)-1 {
				lines = append(lines, "")
			}
		}
	}

	const scale = 2
	maxWidth := minInt(dst.Bounds().Dx()-40, 900)
	maxColumns := maxInt(20, (maxWidth-24)/(6*scale))
	var wrapped []string
	for _, line := range lines {
		if line == "" {
			wrapped = append(wrapped, "")
			continue
		}
		wrapped = append(wrapped, wrapLine(line, maxColumns)...)
	}
	panelWidth := 0
	for _, line := range wrapped {
		panelWidth = maxInt(panelWidth, textWidth(line, scale))
	}
	panelWidth = minInt(maxWidth, panelWidth+24)
	panelHeight := len(wrapped)*10*scale + 20
	x, y := 20, 20
	blendRect(dst, x, y, panelWidth, panelHeight, overlayPanel)
	strokeRect(dst, x, y, panelWidth, panelHeight, accent)

	textY := y + 10
	for index, line := range wrapped {
		ink := overlayInk
		if index == 1 && len(loaded.Failures) > 0 {
			ink = accent
		}
		drawText(dst, x+12, textY, scale, line, ink)
		textY += 10 * scale
	}
}

func drawObjectTag(dst *image.RGBA, point projected, object *LoadedObject) {
	var lines []string
	accent := overlayError
	if object.ModelFailure != nil {
		lines = append(lines, "MISSING MODEL", "SOURCE: "+object.ModelFailure.SourcePath)
	}
	if object.MaterialFailure != nil {
		accent = overlayMaterial
		lines = append(lines, "MISSING MATERIAL", "SOURCE: "+object.MaterialFailure.SourcePath)
	}
	lines = append(lines, "PLACEHOLDER - SEE DIAGNOSTICS")
	const scale = 2
	var wrapped []string
	for _, line := range lines {
		wrapped = append(wrapped, wrapLine(line, 54)...)
	}
	lines = wrapped
	width := 0
	for _, line := range lines {
		width = maxInt(width, textWidth(line, scale))
	}
	width += 20
	height := len(lines)*10*scale + 14
	x := int(point.X) + 14
	y := int(point.Y) - height/2
	x = minInt(maxInt(12, x), dst.Bounds().Dx()-width-12)
	y = minInt(maxInt(12, y), dst.Bounds().Dy()-height-12)
	blendRect(dst, x, y, width, height, overlayPanel)
	strokeRect(dst, x, y, width, height, accent)
	textY := y + 7
	for index, line := range lines {
		ink := overlayInk
		if index == 0 {
			ink = accent
		} else if index > 0 && !strings.HasPrefix(line, "SOURCE:") {
			ink = overlayMuted
		}
		drawText(dst, x+10, textY, scale, line, ink)
		textY += 10 * scale
	}
}

func failureTitle(failure ResourceFailure) string {
	switch failure.Kind {
	case "model":
		return "MISSING OR INVALID MODEL"
	case "material":
		return "MISSING OR INVALID MATERIAL"
	case "camera":
		return "MISSING OR INVALID CAMERA"
	default:
		return "MISSING OR INVALID " + strings.ToUpper(failure.Kind)
	}
}

func wrapLine(line string, maxColumns int) []string {
	runes := []rune(line)
	if len(runes) <= maxColumns {
		return []string{line}
	}
	var result []string
	for len(runes) > maxColumns {
		result = append(result, string(runes[:maxColumns]))
		runes = runes[maxColumns:]
	}
	if len(runes) > 0 {
		result = append(result, string(runes))
	}
	return result
}

func strokeRect(dst *image.RGBA, x, y, width, height int, ink color.RGBA) {
	fillRect(dst, x, y, width, 1, ink)
	fillRect(dst, x, y+height-1, width, 1, ink)
	fillRect(dst, x, y, 1, height, ink)
	fillRect(dst, x+width-1, y, 1, height, ink)
}
