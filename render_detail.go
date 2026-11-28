package main

import "fmt"

// renderDetails 输出局部节点详图（转角连接 / 过渡件 / 窗洞楼板剖面）
func renderDetails(b *Building) string {
	c := newCanvas(1280, 720)
	c.titleText("局部节点详图（不按统一比例，节点比例见图注）")

	drawCornerNode(c, 40, 80)
	drawTransitionNode(c, 470, 80, b)
	drawWindowNode(c, 900, 80, b)
	return c.string()
}

// 节点一：L 形转角平面 + 转角柱 + 双侧连接板与螺栓
func drawCornerNode(c *canvas, x0, y0 float64) {
	c.text(x0, y0-18, fontLabel, "节点① 转角连接（平面，1:20）", "start")
	wallD := 36.0
	lenA, lenB := 170.0, 150.0
	col := 52.0

	// 两面墙与转角柱
	c.rect(x0, y0, lenA, wallD, palette.Solid, palette.Ink, 1.2)
	c.rect(x0, y0, wallD, lenB, palette.Solid, palette.Ink, 1.2)
	c.rect(x0-4, y0-4, col, col, palette.Corner, palette.Ink, 1.4)

	// 两侧连接板（埋件夹板）
	c.rect(x0+wallD+6, y0+6, 60, 10, "#b0b7c3", palette.Ink, 1.0)
	c.rect(x0+6, y0+wallD+6, 10, 60, "#b0b7c3", palette.Ink, 1.0)
	for i := 0; i < 3; i++ {
		c.circle(x0+wallD+18+float64(i)*20, y0+11, 3, palette.Ink)
		c.circle(x0+11, y0+wallD+18+float64(i)*20, 3, palette.Ink)
	}

	// 尺寸与引线
	c.line(x0, y0+lenB+26, x0+lenA, y0+lenB+26, palette.Ink, 0.8)
	c.line(x0, y0+lenB+22, x0, y0+lenB+30, palette.Ink, 0.8)
	c.line(x0+lenA, y0+lenB+22, x0+lenA, y0+lenB+30, palette.Ink, 0.8)
	c.text(x0+lenA/2, y0+lenB+42, fontSmall, "正面墙模块（平面宽度方向）", "middle")

	notes := []string{
		"CR 转角实体模块通高设置",
		"转角柱每侧 2 块连接板 + M16 螺栓×3",
		"两侧模块螺栓孔共用同一网格定位",
	}
	for i, n := range notes {
		c.text(x0, y0+lenB+70+float64(i)*18, fontSmall, "· "+n, "start")
	}
}

// 节点二：相邻模块半层高差处的阶梯过渡件
func drawTransitionNode(c *canvas, x0, y0 float64, b *Building) {
	c.text(x0, y0-18, fontLabel, "节点② 高低差过渡件（立面，1:10）", "start")
	s := 55.0 // 节点比例 像素/米
	baseY := y0 + floorH*s
	pxY := func(z float64) float64 { return baseY - z*s }

	leftX := x0
	rightX := x0 + bayW*s
	zMid := halfH

	// 左侧：两个半高模块（接缝在半层）
	c.rect(leftX, pxY(halfH), bayW*s, halfH*s, palette.Solid, palette.Ink, 1.1)
	c.rect(leftX, pxY(floorH), bayW*s, halfH*s, "#ece6d8", palette.Ink, 1.1)
	c.text(leftX+bayW*s/2, pxY(halfH/2)+4, fontSmall, "HS/H", "middle")
	// 右侧：一个整高模块
	c.rect(rightX, pxY(floorH), bayW*s, floorH*s, palette.Solid, palette.Ink, 1.1)
	c.text(rightX+bayW*s/2, pxY(halfH)+4, fontSmall, "FW/FS", "middle")

	// 过渡件：阶梯盖板 + 内部垫块
	seamX := x0 + bayW*s
	midY := pxY(zMid)
	// 阶梯形盖板：左半覆盖半高模块的半层缝，右半抬升搭到整板表面
	c.polyline(fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f",
		seamX-24, midY+6, seamX-24, midY-6, seamX+6, midY-6, seamX+24, midY-22),
		palette.Transition, 2.4, "none")
	c.rect(seamX-10, midY-12, 14, 12, "#f5b041", palette.Ink, 1.0)
	c.text(seamX+30, midY-18, fontSmall, "TR 过渡件", "start")

	// 楼板带（本层顶部，整层标高）
	zc := floorH
	c.hatchBand(leftX-14, pxY(zc+slabT/2), 2*bayW*s+28, slabT*s, palette.Slab, 7)
	// 地面基线
	c.line(leftX-14, pxY(0), rightX+bayW*s+14, pxY(0), palette.Ink, 1.4)

	notes := []string{
		"过渡件 TR 覆盖半层错缝，两侧各搭接 25mm",
		"内部垫块传力，禁止窗洞延伸到该接缝",
		"楼板仅在整层标高处，半层缝不穿结构板",
	}
	writeNotes(c, x0, baseY+28, notes)
}

// 节点三：窗洞与楼板剖面，证明窗口不穿楼板
func drawWindowNode(c *canvas, x0, y0 float64, b *Building) {
	c.text(x0, y0-18, fontLabel, "节点③ 窗洞—楼板剖面（1:10）", "start")
	s := 55.0
	baseY := y0 + floorH*s
	pxY := func(z float64) float64 { return baseY - z*s }
	win := tileFullWindow.Windows[0]

	// 模块外轮廓
	c.rect(x0, pxY(floorH), bayW*s, floorH*s, "#ece6d8", palette.Ink, 1.2)
	c.line(x0-14, pxY(0), x0+bayW*s+14, pxY(0), palette.Ink, 1.4)
	// 楼板
	slabZ := floorH
	c.hatchBand(x0-14, pxY(slabZ+slabT/2), bayW*s+28, slabT*s, palette.Slab, 7)
	// 窗洞
	c.rect(x0+win.X1*s, pxY(win.Z2),
		(win.X2-win.X1)*s, (win.Z2-win.Z1)*s,
		palette.Window, palette.Ink, 1.1)

	// 净距标注：窗顶到楼板底
	gap := slabZ - slabT/2 - win.Z2
	gx := x0 + bayW*s + 18
	c.line(gx, pxY(win.Z2), gx, pxY(slabZ-slabT/2), palette.Ink, 0.8)
	c.line(gx-4, pxY(win.Z2), gx+4, pxY(win.Z2), palette.Ink, 0.8)
	c.line(gx-4, pxY(slabZ-slabT/2), gx+4, pxY(slabZ-slabT/2), palette.Ink, 0.8)
	c.text(gx+6, pxY(win.Z2+gap/2)+4, fontSmall, fmt.Sprintf("净距 %.2fm", gap), "start")

	notes := []string{
		fmt.Sprintf("窗顶 %.2fm，楼板底 %.2fm", win.Z2, slabZ-slabT/2),
		fmt.Sprintf("楼板厚 %.2fm，V2 硬校验拦截穿板窗洞", slabT),
		"半高 HW 模块窗洞同样避开整层楼板带",
	}
	writeNotes(c, x0, baseY+28, notes)
}

func writeNotes(c *canvas, x, y float64, notes []string) {
	for i, n := range notes {
		c.text(x, y+float64(i)*18, fontSmall, "· "+n, "start")
	}
}
