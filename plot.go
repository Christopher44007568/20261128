package main

// PlotTransferFunction draws the two-layer opacity ramps, extinction curve and
// per-channel emission color against density, including shaded layer bands.
func PlotTransferFunction(path string) error {
	const w, h = 780, 460
	c := NewCanvas(w, h)
	c.Fill(Vec3{0.02, 0.023, 0.03})

	plotX0, plotX1 := 90, w-40
	plotY0, plotY1 := 70, h-70
	axis := Vec3{0.75, 0.78, 0.82}
	grid := Vec3{0.13, 0.15, 0.18}

	// Grid lines and axes.
	for i := 0; i <= 10; i++ {
		x := plotX0 + (plotX1-plotX0)*i/10
		y := plotY1 - (plotY1-plotY0)*i/10
		c.Line(x, plotY0, x, plotY1, grid)
		c.Line(plotX0, y, plotX1, y, grid)
	}
	c.Line(plotX0, plotY0, plotX0, plotY1, axis)
	c.Line(plotX0, plotY1, plotX1, plotY1, axis)

	// Shaded layer bands: smoke [0.04,0.60], core [0.32,1.0].
	bandX := func(d float64) int { return plotX0 + int(d*float64(plotX1-plotX0)) }
	for x := bandX(0.04); x <= bandX(0.60); x++ {
		for y := plotY0; y <= plotY1; y++ {
			c.Blend(x, y, Vec3{0.20, 0.26, 0.34}, 0.55)
		}
	}
	for x := bandX(0.32); x <= bandX(1.0); x++ {
		for y := plotY0; y <= plotY1; y++ {
			c.Blend(x, y, Vec3{0.30, 0.16, 0.10}, 0.45)
		}
	}

	toX := bandX
	toY := func(v, vmax float64) int {
		return plotY1 - int(Clamp(v/vmax, 0, 1)*float64(plotY1-plotY0))
	}

	tf := TwoLayerTF{}
	const samples = 240
	type curve struct {
		name string
		col  Vec3
		y    func(TFSample, float64) float64
		max  float64
	}
	curves := []curve{
		{"smoke weight", smokeColor, func(s TFSample, d float64) float64 {
			return Smoothstep(0.04, 0.30, d) * (1 - Smoothstep(0.40, 0.60, d))
		}, 1},
		{"core weight", coreColor, func(s TFSample, d float64) float64 {
			return Smoothstep(0.32, 0.55, d)
		}, 1},
		{"sigma x0.03", Vec3{0.95, 0.85, 0.3}, func(s TFSample, d float64) float64 {
			return s.Sigma * 0.03
		}, 1},
		{"R", Vec3{1, 0.35, 0.35}, func(s TFSample, d float64) float64 { return s.Color.X }, 1},
		{"G", Vec3{0.35, 1, 0.45}, func(s TFSample, d float64) float64 { return s.Color.Y }, 1},
		{"B", Vec3{0.4, 0.6, 1}, func(s TFSample, d float64) float64 { return s.Color.Z }, 1},
	}
	for _, cv := range curves {
		var prevX, prevY int
		for i := 0; i <= samples; i++ {
			d := float64(i) / samples
			s := tf.Eval(d)
			x, y := toX(d), toY(cv.y(s, d), cv.max)
			if i > 0 {
				c.Line(prevX, prevY, x, y, cv.col)
			}
			prevX, prevY = x, y
		}
	}

	white := Vec3{0.92, 0.94, 0.97}
	c.DrawText(plotX0, 24, 2, "TWO-LAYER TRANSFER FUNCTION", white)
	c.DrawText(plotX0, h-34, 1, "DENSITY 0.0                          0.5                          1.0", white)
	c.DrawText(18, plotY0-6, 1, "1.0", white)
	c.DrawText(18, plotY1-8, 1, "0.0", white)
	c.DrawText(26, 150, 1, "WEIGHT / COLOR", white)

	// Legend.
	lx, ly := plotX1-205, plotY0+10
	for i, cv := range curves {
		yy := ly + i*18
		c.Line(lx, yy+3, lx+22, yy+3, cv.col)
		c.DrawText(lx+28, yy, 1, cv.name, white)
	}
	c.DrawText(plotX0, plotY0-18, 1, "BANDS: SMOKE LAYER (BLUE-GRAY) AND STRUCTURE LAYER (ORANGE)", Vec3{0.7, 0.74, 0.8})
	return c.SavePNG(path)
}

// PanelCompare renders corrected vs naive integration side by side at a coarse
// and a fine step, making the step-size brightness drift visible in one image.
func PanelCompare(vol *Volume, path string) error {
	const cell = 300
	pad, titleH := 24, 64
	w := pad*3 + cell*2
	h := titleH + pad*2 + cell*2
	c := NewCanvas(w, h)
	c.Fill(Vec3{0.02, 0.023, 0.03})
	white := Vec3{0.92, 0.94, 0.97}
	c.DrawText(pad, 18, 2, "STEP CORRECTION: 1-EXP(-SIGMA*DT) VS SIGMA*DT", white)

	tf := TwoLayerTF{}
	coarse, fine := 0.03125, 0.0078125
	cells := []struct {
		col, row int
		title    string
		mode     AlphaMode
		step     float64
	}{
		{0, 0, "CORRECTED DT=1/32", AlphaCorrected, coarse},
		{1, 0, "CORRECTED DT=1/128", AlphaCorrected, fine},
		{0, 1, "NAIVE     DT=1/32", AlphaNaive, coarse},
		{1, 1, "NAIVE     DT=1/128", AlphaNaive, fine},
	}
	for _, spec := range cells {
		img := Render(vol, tf, RenderOptions{Width: cell, Height: cell, Step: spec.step, Mode: spec.mode, Background: true, Jitter: true})
		x0 := pad + spec.col*(cell+pad)
		y0 := titleH + spec.row*(cell+pad)
		blit(c, img, x0, y0)
		c.DrawText(x0, y0-16, 1, spec.title, white)
	}
	return c.SavePNG(path)
}

// blit copies a rendered image into a canvas at (ox, oy).
func blit(dst Canvas, src *imageRGBA, ox, oy int) {
	for y := 0; y < src.H; y++ {
		for x := 0; x < src.W; x++ {
			j := (y*src.W + x) * 4
			dst.SetPixel(ox+x, oy+y, Vec3{src.Pix[j], src.Pix[j+1], src.Pix[j+2]})
		}
	}
}
