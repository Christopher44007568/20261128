package report

import (
	"fmt"
	"image/color"
	"math"

	"rocklod/internal/render"
	"rocklod/internal/rock"
)

func drawCameraPath(img *render.Canvas, data Data) {
	x, y, w, h := 1100, 844, 532, 246
	img.FillRect(x, y, w, h, colCard, 0.94)
	img.StrokeRect(x, y, w, h, colLine, 0.7)
	img.Text(x+18, y+17, "CAMERA PATH // TOP-DOWN LOD BANDS", 1, colText, 0.95)
	img.TextRight(x+w-18, y+17, "RING = SWITCH RATIO", 1, colMuted, 0.9)

	cx, cy := float64(x+220), float64(y+142)
	scale := 9.4
	sel := data.Selector
	inner := sel.NearRatio * scale
	outer := sel.FarRatio * scale
	img.Circle(cx, cy, outer, true, 0, colPink, 0.055)
	img.Circle(cx, cy, (inner+outer)*0.5, true, 0, colCyan, 0.045)
	img.Circle(cx, cy, inner, true, 0, colGold, 0.06)
	img.Circle(cx, cy, outer, false, 1, colPink, 0.55)
	img.Circle(cx, cy, (inner+outer)*0.5, false, 1, colCyan, 0.45)
	img.Circle(cx, cy, inner, false, 1, colGold, 0.5)

	drawRockIcon(img, cx, cy, 13)
	img.TextCentered(int(cx), int(cy+19), "ROCK", 1, colMuted, 0.9)

	prevX, prevY := 0.0, 0.0
	for i := 0; i <= 110; i++ {
		t := float64(i) / 110
		ratio := 2.15 + t*5.95
		angle := -2.48 + t*2.92
		px := cx + math.Cos(angle)*ratio*scale
		py := cy + math.Sin(angle)*ratio*scale
		if i > 0 {
			col := levelColor(levelForRatio(sel, ratio))
			img.Line(prevX, prevY, px, py, 1.8, col, 0.9)
		}
		prevX, prevY = px, py
	}

	samples := []struct {
		ratio float64
		angle float64
	}{
		{ratio: 2.55, angle: -2.25},
		{ratio: 4.72, angle: -1.18},
		{ratio: 7.55, angle: 0.22},
	}
	for i, s := range samples {
		px := cx + math.Cos(s.angle)*s.ratio*scale
		py := cy + math.Sin(s.angle)*s.ratio*scale
		drawCameraIcon(img, px, py, cx, cy, levelColor(i))
		label := fmt.Sprintf("L%d", i)
		lx, ly := px+10, py-18
		if i == 1 {
			lx, ly = px+11, py+7
		}
		if i == 2 {
			lx, ly = px+10, py+7
		}
		img.Text(int(lx), int(ly), label, 1, levelColor(i), 1)
	}

	img.Text(x+18, y+206, fmt.Sprintf("NEAR < %.2fR", sel.NearRatio), 1, colGold, 0.95)
	img.Text(x+154, y+206, fmt.Sprintf("MID < %.2fR", sel.FarRatio), 1, colCyan, 0.95)
	img.Text(x+294, y+206, "FAR >= SWITCH", 1, colPink, 0.95)
	img.TextRight(x+w-18, y+206, fmt.Sprintf("HYST %.2fR", sel.Hysteresis), 1, colMuted, 0.9)
	img.Text(x+18, y+224, "GROUND ANCHOR REMAINS FIXED AT THE ORIGIN", 1, colMuted, 0.9)
}

func levelForRatio(sel *rock.Selector, ratio float64) int {
	if ratio < sel.NearRatio {
		return 0
	}
	if ratio < sel.FarRatio {
		return 1
	}
	return 2
}

func drawRockIcon(img *render.Canvas, cx, cy, r float64) {
	img.Circle(cx, cy, r, true, 0, color.RGBA{R: 126, G: 119, B: 101, A: 255}, 1)
	img.Circle(cx-3, cy-2, r*0.55, true, 0, color.RGBA{R: 158, G: 147, B: 121, A: 255}, 0.75)
	img.Circle(cx, cy, r, false, 1.2, colText, 0.3)
}

func drawCameraIcon(img *render.Canvas, px, py, cx, cy float64, col color.RGBA) {
	dx, dy := cx-px, cy-py
	l := math.Hypot(dx, dy)
	if l < 1e-6 {
		return
	}
	ux, uy := dx/l, dy/l
	vx, vy := -uy, ux
	tipX, tipY := px+ux*7, py+uy*7
	leftX, leftY := px-ux*3+vx*5, py-uy*3+vy*5
	rightX, rightY := px-ux*3-vx*5, py-uy*3-vy*5
	img.Line(tipX, tipY, leftX, leftY, 1.2, col, 1)
	img.Line(tipX, tipY, rightX, rightY, 1.2, col, 1)
	img.Line(leftX, leftY, rightX, rightY, 1.2, col, 1)
	img.Circle(px, py, 7, false, 0.8, col, 0.5)
}
