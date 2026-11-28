package ssr

import (
	"image"
	"image/color"
)

// CameraPathDiagram draws a top-down map of the scene plus the camera path.
func CameraPathDiagram(path []CamPoint, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{22, 25, 32, 255}
	fillRect(img, 0, 0, w, h, bg)

	// World window: x in [-8,8], z in [-9,7].
	toX := func(x float64) int { return int((x + 8) / 16 * float64(w)) }
	toY := func(z float64) int { return int((z + 9) / 16 * float64(h)) }

	grid := color.RGBA{38, 43, 53, 255}
	for gx := -8; gx <= 8; gx += 2 {
		drawLine(img, toX(float64(gx)), 0, toX(float64(gx)), h, grid)
	}
	for gz := -9; gz <= 7; gz += 2 {
		drawLine(img, 0, toY(float64(gz)), w, toY(float64(gz)), grid)
	}

	// Floor region.
	floorCol := color.RGBA{52, 66, 84, 255}
	fillRect(img, toX(-7), toY(-7), toX(7), toY(2), floorCol)

	// Objects (top-down markers).
	drawMarker(img, toX(-2.6), toY(-1.6), maskHit, "T")
	drawMarker(img, toX(2.5), toY(-1.9), color.RGBA{239, 71, 111, 255}, "C")
	drawMarker(img, toX(0.1), toY(-3.4), color.RGBA{255, 190, 60, 255}, "A")
	drawMarker(img, toX(-4.4), toY(-2.6), color.RGBA{150, 110, 230, 255}, "V")
	// Thin slab: draw as a narrow bar.
	sx := toX(3.9)
	sy := toY(-0.55)
	fillRect(img, sx-3, sy-12, sx+3, sy+12, color.RGBA{90, 150, 230, 255})

	pathCol := color.RGBA{255, 159, 28, 255}
	for k := 0; k < len(path)-1; k++ {
		a := path[k].Eye
		b := path[k+1].Eye
		drawLine(img, toX(a.X), toY(a.Z), toX(b.X), toY(b.Z), pathCol)
		// Facing line toward the target.
		drawLine(img, toX(a.X), toY(a.Z), toX(path[k].Target.X), toY(path[k].Target.Z), color.RGBA{120, 130, 145, 255})
	}
	last := path[len(path)-1]
	drawLine(img, toX(last.Eye.X), toY(last.Eye.Z), toX(last.Target.X), toY(last.Target.Z), color.RGBA{120, 130, 145, 255})

	for k, p := range path {
		x, y := toX(p.Eye.X), toY(p.Eye.Z)
		col := pathCol
		if k == 0 {
			col = color.RGBA{80, 220, 160, 255}
		}
		if k == len(path)-1 {
			col = color.RGBA{240, 90, 90, 255}
		}
		fillCircle(img, x, y, 7, col)
		DrawText(img, x+9, y-5, 1, p.Label, white)
	}

	DrawText(img, 12, 10, 2, "CAMERA PATH TOP VIEW", white)
	entries := []LegendEntry{
		{"CAMERA POSITION", pathCol},
		{"FACING DIRECTION", color.RGBA{120, 130, 145, 255}},
		{"REFLECTOR OBJECTS", maskHit},
		{"THIN FOREGROUND SLAB", color.RGBA{90, 150, 230, 255}},
	}
	DrawPanel(img, w-262, 10, 250, len(entries), "LEGEND", entries)
	return img
}

func drawMarker(img *image.RGBA, x, y int, c color.RGBA, _ string) {
	fillCircle(img, x, y, 9, c)
}

func fillCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				setPx(img, cx+dx, cy+dy, c)
			}
		}
	}
}
