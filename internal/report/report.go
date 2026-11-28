package report

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"rocklod/internal/render"
)

const (
	reportW = 1680
	reportH = 1150
)

func Build(data Data) *render.Canvas {
	img := render.NewCanvas(reportW, reportH, colBGTop)
	drawBackdrop(img)
	drawHeader(img, data)
	for i := range data.Set.Levels {
		drawCard(img, data, i)
	}
	drawSilhouetteAudit(img, data)
	drawCameraPath(img, data)
	drawFooter(img, data)
	return img
}

func drawBackdrop(img *render.Canvas) {
	for y := 0; y < img.H; y++ {
		t := float64(y) / float64(img.H)
		base := render.LerpColor(colBGTop, colBGBot, t)
		for x := 0; x < img.W; x++ {
			dx := (float64(x) - float64(img.W)*0.42) / float64(img.W)
			dy := (float64(y) - float64(img.H)*0.2) / float64(img.H)
			glow := math.Max(0, 1-math.Hypot(dx*1.5, dy*2.2)) * 0.08
			col := render.LerpColor(base, color.RGBA{R: 63, G: 88, B: 93, A: 255}, glow)
			if (x+y*7)%193 == 0 {
				col = render.LerpColor(col, colLine, 0.22)
			}
			img.Set(x, y, col)
		}
	}
	for x := 48; x < reportW-48; x += 64 {
		img.Blend(x, reportH-30, colLine, 0.18)
	}
}

func drawHeader(img *render.Canvas, data Data) {
	img.Text(48, 25, "PROCEDURAL SHAPE STUDY // 2026", 2, colMuted, 1)
	img.Text(48, 50, "SAME ROCK. THREE DISTANCES.", 5, colText, 1)
	img.Text(50, 99, "SHARED PROTOTYPE / GROUND-LOCKED LOD / SILHOUETTE AUDIT", 2, colMuted, 1)
	chip := "GO  /  STD LIB  /  SOFTWARE RASTER"
	cw := render.TextWidth(chip, 2) + 28
	img.FillRect(reportW-48-cw, 44, cw, 34, colGold, 0.12)
	img.StrokeRect(reportW-48-cw, 44, cw, 34, colGold, 0.65)
	img.Text(reportW-48-cw+14, 55, chip, 2, colGold, 1)
	img.Line(48, 122, reportW-48, 122, 1, colLine, 0.7)
	img.Circle(1620, 70, 5, true, 0, colCyan, 0.9)
	img.TextRight(reportW-48, 83, fmt.Sprintf("SEED %d  //  %s", data.Set.Prototype.Seed, data.Set.Prototype.Name), 1, colMuted, 1)
}

func drawCard(img *render.Canvas, data Data, index int) {
	x, y := 48+index*(508+24), 140
	w, h := 508, 676
	metric := data.Metrics[index]
	accent := levelColor(index)
	img.FillRect(x, y, w, h, colCard, 0.94)
	img.StrokeRect(x, y, w, h, colLine, 0.7)
	img.FillRect(x, y, w, 3, accent, 0.9)

	level := &data.Set.Levels[index]
	camera := render.SampleCamera(data.Set.Sphere, metric.CameraRatio, 0.62, 0.28)
	camera.FOVY = 36
	scene := render.RenderRock(render.SceneOptions{
		Mesh:          &level.Mesh,
		Bounds:        data.Set.Sphere,
		Camera:        camera,
		Width:         w - 32,
		Height:        392,
		Supersample:   2,
		Light:         data.Light,
		ShowBounds:    true,
		ShowContact:   false,
		ShadowEnabled: true,
	})
	render.Composite(img, scene, x+16, y+16)
	refMask := render.RenderSilhouette(&data.Set.Levels[0].Mesh, camera, scene.W, scene.H)
	render.DrawMaskOutline(img, refMask, colCyan, 0.48)
	img.StrokeRect(x+16, y+16, scene.W, scene.H, colLine, 0.65)

	img.FillRect(x+29, y+29, 176, 29, color.RGBA{R: 9, G: 14, B: 17, A: 255}, 0.78)
	img.Text(x+39, y+39, fmt.Sprintf("%02d / %s", index, metric.Name), 1, accent, 1)
	triText := fmt.Sprintf("%d TRIS", metric.Triangles)
	tw := render.TextWidth(triText, 1) + 24
	img.FillRect(x+w-16-tw-13, y+29, tw, 29, color.RGBA{R: 9, G: 14, B: 17, A: 255}, 0.78)
	img.TextRight(x+w-16-25, y+39, triText, 1, colText, 1)
	img.TextRight(x+w-30, y+392+20, fmt.Sprintf("D / R %.2f", metric.CameraRatio), 1, colMuted, 1)

	drawMetricBody(img, x, y+426, w, metric, accent)
}

func drawMetricBody(img *render.Canvas, x, y, w int, m LODMetric, accent color.RGBA) {
	img.Text(x+18, y, "SILHOUETTE ERROR // VS LOD 0", 1, colMuted, 1)
	errText := fmt.Sprintf("%.2f%%", m.Silhouette.Error*100)
	img.Text(x+18, y+18, errText, 4, accent, 1)
	img.TextRight(x+w-18, y+17, fmt.Sprintf("IOU %.4f", m.Silhouette.IoU), 2, colText, 0.92)
	img.TextRight(x+w-18, y+42, fmt.Sprintf("MISMATCH %d PX", m.Silhouette.RefOnly+m.Silhouette.LODOnly), 1, colMuted, 1)

	barY := y + 72
	img.FillRect(x+18, barY, w-36, 6, colLine, 0.32)
	barW := int(math.Min(1, m.Silhouette.Error*9) * float64(w-36))
	if m.Level == 0 {
		barW = 4
	}
	img.FillRect(x+18, barY, barW, 6, accent, 0.95)
	img.Text(x+18, barY+15, "0%", 1, colMuted, 1)
	img.TextRight(x+w-18, barY+15, "9%+", 1, colMuted, 1)

	img.Line(float64(x+18), float64(y+108), float64(x+w-18), float64(y+108), 1, colLine, 0.5)
	drawStat(img, x+18, y+123, "VERTS", strconv.Itoa(m.Vertices))
	drawStat(img, x+177, y+123, "TRIS", strconv.Itoa(m.Triangles))
	drawStat(img, x+336, y+123, "BOUND R", fmt.Sprintf("%.3f", m.SphereRadius))

	img.FillRect(x+18, y+162, w-36, 35, color.RGBA{R: 8, G: 13, B: 16, A: 255}, 0.55)
	img.Circle(float64(x+34), float64(y+179), 5, true, 0, colGold, 0.95)
	img.Text(x+48, y+171, fmt.Sprintf("GROUND CONTACT  Y %.4f", m.GroundClearance), 1, colText, 1)
	img.TextRight(x+w-30, y+171, fmt.Sprintf("ANCHOR DELTA %.4f", m.ContactOffset), 1, colMuted, 1)
	img.Text(x+48, y+184, "SAME CONTACT POINT ACROSS ALL THREE LEVELS", 1, colMuted, 0.9)
}

func drawStat(img *render.Canvas, x, y int, label, value string) {
	img.Text(x, y, label, 1, colMuted, 1)
	img.Text(x, y+13, value, 2, colText, 1)
}

func drawFooter(img *render.Canvas, data Data) {
	left := "RENDERED OFFLINE IN GO // NO GPU / NO EXTERNAL DEPENDENCIES"
	right := fmt.Sprintf("PROTOTYPE EXTENT %.3f // SHARED BOUNDING SPHERE R %.3f", data.Set.Prototype.Extent(), data.Set.Sphere.Radius)
	img.Text(48, 1117, left, 1, colMuted, 0.85)
	img.TextRight(reportW-48, 1117, right, 1, colMuted, 0.85)
}
