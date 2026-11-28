package main

import (
	"image"
	"image/color"
)

// continuitySweep renders small frames across a range of sun elevations and
// records the mean luminance of cloud-covered pixels. Sampling jitter is a
// pure function of position, so the curve must be free of jumps.
func continuitySweep(f *field, c *camera, steps int) (angles, lit, shade []float64, maxStep float64) {
	q := quality{
		width: 120, height: 75,
		stepMin: 0.55, stepMax: 1.2,
		lightSteps: 4, lightStep: 0.45,
	}
	const azim = 0.4
	var prevLit, prevShade float64
	for i := 0; i < steps; i++ {
		elev := -0.12 + float64(i)/float64(steps-1)*1.42
		sun := sunDir(elev, azim)
		var litSum, shadeSum float64
		var litN, shadeN int
		for y := 0; y < q.height; y++ {
			for x := 0; x < q.width; x++ {
				o, d := c.ray(x, y, q.width, q.height)
				if _, _, hit := f.rayBox(o, d); hit {
					col := tonemap(march(f, o, d, sun, q, x, y))
					l := 0.2126*col.x + 0.7152*col.y + 0.0722*col.z
					// The cloud's lit hemisphere faces the sun; a view ray
					// traveling opposite the sun looks at that hemisphere.
					if d.dot(sun) < -0.05 {
						litSum += l
						litN++
					} else {
						shadeSum += l
						shadeN++
					}
				}
			}
		}
		vLit := litSum / float64(max(litN, 1))
		vShade := shadeSum / float64(max(shadeN, 1))
		if i > 0 {
			if s := absF(vLit - prevLit); s > maxStep {
				maxStep = s
			}
			if s := absF(vShade - prevShade); s > maxStep {
				maxStep = s
			}
		}
		prevLit, prevShade = vLit, vShade
		angles = append(angles, elev)
		lit = append(lit, vLit)
		shade = append(shade, vShade)
	}
	return angles, lit, shade, maxStep
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// lineChart plots the luminance sweep with axis ticks.
func lineChart(angles, lit, shade []float64, maxStep float64) *image.RGBA {
	W, H := 760, 420
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fill(img, colorRGB(24, 27, 34))
	padL, padR, padT, padB := 70, 30, 60, 60
	plotW := W - padL - padR
	plotH := H - padT - padB

	// Auto-range the y axis around the data band so real directional
	// variation is not compressed against a fixed 0..1 scale.
	lo, hi := lit[0], lit[0]
	for _, v := range append(append([]float64{}, lit...), shade...) {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	pad := (hi - lo) * 0.25
	if pad < 0.01 {
		pad = 0.05
	}
	lo -= pad
	hi += pad
	rangeV := hi - lo
	toY := func(v float64) int {
		return padT + plotH - int((v-lo)/rangeV*float64(plotH))
	}

	drawText(img, padL, 24, 2, "SUN ELEVATION VS CLOUD LUMINANCE (CONTINUITY)", 235, 238, 245)

	grid := colorRGB(48, 54, 64)
	for i := 0; i <= 4; i++ {
		gy := padT + plotH*i/4
		fillRect(img, padL, gy, plotW, 1, grid)
		v := hi - float64(i)/4.0*rangeV
		drawText(img, 12, gy-7, 1, ftoa(v, 3), 170, 178, 190)
	}
	for i := 0; i <= 5; i++ {
		gx := padL + plotW*i/5
		fillRect(img, gx, padT, 1, plotH, grid)
		deg := -7 + i*16
		drawText(img, gx-14, H-padB+12, 1, itoa(deg)+" DEG", 170, 178, 190)
	}

	pts := make([][2]int, len(lit))
	for i := range lit {
		px := padL + plotW*i/(len(lit)-1)
		py := toY(lit[i])
		pts[i] = [2]int{px, py}
	}
	for i := 1; i < len(pts); i++ {
		drawLine(img, pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], colorRGB(110, 190, 255))
	}
	for _, p := range pts {
		fillRect(img, p[0]-1, p[1]-1, 3, 3, colorRGB(180, 225, 255))
	}

	pts2 := make([][2]int, len(shade))
	for i := range shade {
		px := padL + plotW*i/(len(shade)-1)
		py := toY(shade[i])
		pts2[i] = [2]int{px, py}
	}
	for i := 1; i < len(pts2); i++ {
		drawLine(img, pts2[i-1][0], pts2[i-1][1], pts2[i][0], pts2[i][1], colorRGB(255, 170, 110))
	}
	for _, p := range pts2 {
		fillRect(img, p[0]-1, p[1]-1, 3, 3, colorRGB(255, 210, 170))
	}

	drawText(img, padL+10, padT+8, 1, "SUN-FACING", 140, 200, 255)
	drawText(img, padL+130, padT+8, 1, "SHADOWED", 255, 180, 130)

	frameRect(img, padL, padT, plotW, plotH, colorRGB(90, 98, 112))
	txt := "MAX FRAME-TO-FRAME LUMINANCE STEP: " + ftoa(maxStep, 5)
	drawText(img, padL, H-26, 2, txt, 210, 230, 200)
	return img
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	dx := absI(x1 - x0)
	dy := -absI(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		img.Set(x0, y0, c)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func absI(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func itoa(v int) string {
	neg := v < 0
	if neg {
		v = -v
	}
	var b [12]byte
	i := len(b)
	if v == 0 {
		return "0"
	}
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
