package report

import (
	"fmt"
	"image/color"

	"rocklod/internal/render"
)

func drawSilhouetteAudit(img *render.Canvas, data Data) {
	x, y, w, h := 48, 844, 1028, 246
	img.FillRect(x, y, w, h, colCard, 0.94)
	img.StrokeRect(x, y, w, h, colLine, 0.7)
	img.Text(x+22, y+17, "SILHOUETTE DIFF // ALIGNED CAMERA // PIXEL OVERLAP", 1, colText, 0.95)
	img.Text(x+22, y+31, "CYAN = SOURCE ONLY   GRAY = MATCH   PINK = PROXY ONLY", 1, colMuted, 1)

	if len(data.Silhouettes) == 0 {
		return
	}
	ref := data.Silhouettes[0]
	for i := 0; i < len(data.Silhouettes) && i < 3; i++ {
		tileX := x + 22 + i*(310+16)
		tileY := y + 51
		diff := render.DiffImage(ref, data.Silhouettes[i], 1)
		render.Composite(img, diff, tileX, tileY)
		img.StrokeRect(tileX, tileY, diff.W, diff.H, colLine, 0.7)
		metric := data.Metrics[i]
		img.FillRect(tileX, tileY+diff.H-24, diff.W, 24, color.RGBA{R: 7, G: 11, B: 14, A: 255}, 0.8)
		img.Text(tileX+9, tileY+diff.H-16, fmt.Sprintf("LOD %d / %s", i, shortName(metric.Name)), 1, levelColor(i), 1)
		img.TextRight(tileX+diff.W-9, tileY+diff.H-16, fmt.Sprintf("IOU %.4f", metric.Silhouette.IoU), 1, colText, 0.9)
	}
	img.TextRight(x+w-22, y+17, "REFERENCE POSE FIXED", 1, colMuted, 0.9)
	img.Line(float64(x+22), float64(y+221), float64(x+w-22), float64(y+221), 1, colLine, 0.5)
	img.Text(x+22, y+229, fmt.Sprintf("UNION PIXELS %d // INTERSECTION %d", data.Metrics[1].Silhouette.UnionPixels, data.Metrics[1].Silhouette.Intersection), 1, colMuted, 0.9)
}

func shortName(name string) string {
	switch name {
	case "NEAR / SOURCE":
		return "SOURCE"
	case "MID / PROXY":
		return "PROXY A"
	case "FAR / PROXY":
		return "PROXY B"
	default:
		return name
	}
}
