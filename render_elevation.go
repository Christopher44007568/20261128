package main

import "fmt"

const elevScale = 70.0 // 像素/米

// renderElevation 输出一面墙的立面图
func renderElevation(w *Wall, b *Building) string {
	widthM := float64(w.Bays) * bayW
	cw := margin*2 + widthM*elevScale + 190 // 右侧留图例空间
	ch := margin*2 + b.TotalH*elevScale + 90
	c := newCanvas(cw, ch)
	c.titleText(fmt.Sprintf("%s立面图（种子 %d）", w.Label, b.Seed))

	ox := margin + 20.0
	scale := elevScale
	pxX := func(x float64) float64 { return ox + x*scale }
	originY := ch - margin - 30.0 // 底部预留尺寸线空间
	pxY := func(z float64) float64 { return originY - z*scale }

	// 墙底基线
	c.line(ox-10, pxY(0), pxX(widthM)+10, pxY(0), palette.Ink, 1.6)

	// 楼板带（结构层，先画）
	for _, slab := range b.SlabBands {
		c.hatchBand(pxX(0), pxY(slab.Z2), widthM*scale, slabT*scale, palette.Slab, 9)
	}

	// 模块与窗洞
	for _, m := range w.Modules {
		fill := palette.Solid
		switch m.Kind {
		case KindWindow:
			fill = "#ece6d8"
		case KindCorner:
			fill = palette.Corner
		}
		c.rect(pxX(m.Origin), pxY(m.Z+m.H), m.W*scale, m.H*scale, fill, palette.Seam, 1.0)
		for _, win := range m.Windows {
			c.rect(pxX(win.X1), pxY(win.Z2),
				(win.X2-win.X1)*scale, (win.Z2-win.Z1)*scale,
				palette.Window, palette.Ink, 1.0)
			midX := pxX((win.X1 + win.X2) / 2)
			c.line(midX, pxY(win.Z1), midX, pxY(win.Z2), palette.Ink, 0.7)
		}
		if m.Kind == KindCorner {
			cx := pxX(m.Origin) + m.W*scale/2
			cy := pxY(m.Z + m.H/2)
			c.text(cx, cy-2, fontSmall, "转角", "middle")
			c.text(cx, cy+12, fontSmall, "CR", "middle")
		}
	}

	// 楼层线与楼层编号
	for f := 0; f <= b.Floors; f++ {
		z := float64(f) * floorH
		c.line(pxX(0)-6, pxY(z), pxX(widthM)+6, pxY(z), palette.Ink, 1.2)
		c.text(pxX(widthM)+10, pxY(z)+4, fontSmall, fmt.Sprintf("F%d %.1fm", f, z), "start")
	}

	// 半层网格虚线（模块高度对齐参考）
	for f := 0; f < b.Floors; f++ {
		z := float64(f)*floorH + halfH
		c.dashedLine(pxX(0), pxY(z), pxX(widthM), pxY(z), palette.Grid, 0.8)
	}

	// 竖向网格线（开间）
	for bay := 0; bay <= w.Bays; bay++ {
		x := float64(bay) * bayW
		c.dashedLine(pxX(x), pxY(0), pxX(x), pxY(b.TotalH), palette.Grid, 0.7)
	}

	// 过渡件：橙色盖板 + 标注
	for _, tr := range w.Transitions {
		trX := pxX(tr.SeamX)
		trY := pxY(tr.Z)
		c.line(trX-16, trY, trX+16, trY, palette.Transition, 4.0)
		c.circle(trX, trY, 4, palette.Transition)
		c.text(trX+8, trY-7, fontSmall, tr.ID, "start")
	}

	// 底部开间尺寸线
	dimY := pxY(0) + 26
	c.line(pxX(0), dimY, pxX(widthM), dimY, palette.Ink, 0.9)
	for bay := 0; bay <= w.Bays; bay++ {
		x := pxX(float64(bay) * bayW)
		c.line(x, dimY-4, x, dimY+4, palette.Ink, 0.9)
		if bay < w.Bays {
			c.text(x+bayW*scale/2, dimY+16, fontSmall, fmt.Sprintf("%.2fm", bayW), "middle")
		}
	}

	drawLegend(c, pxX(widthM)+14, pxY(b.TotalH)+20)
	return c.string()
}

func drawLegend(c *canvas, x, y float64) {
	items := []struct {
		label, fill string
	}{
		{"实心/窗间墙模块", palette.Solid},
		{"窗模块（含窗洞）", "#ece6d8"},
		{"转角实体模块", palette.Corner},
		{"窗洞", palette.Window},
		{"楼板（%.2fm）", palette.Slab},
		{"高低差过渡件", palette.Transition},
	}
	c.text(x, y, fontLabel, "图例", "start")
	for i, it := range items {
		yy := y + 18 + float64(i)*20
		label := it.label
		if i == 4 {
			label = fmt.Sprintf(it.label, slabT)
		}
		c.rect(x, yy-10, 14, 14, it.fill, palette.Ink, 0.7)
		c.text(x+20, yy+1, fontSmall, label, "start")
	}
}
