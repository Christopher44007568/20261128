package main

import "fmt"

// Legend returns a canvas explaining the color mapping of a channel.
func Legend(ch Channel, width int) *Canvas {
	switch ch {
	case ChDepth:
		return depthLegend(width)
	case ChNormal:
		return normalLegend(width)
	case ChMaterial:
		return materialLegend(width)
	case ChPass:
		return passLegend(width)
	}
	return NewCanvas(width, 8, Vec3{0.12, 0.12, 0.12})
}

const legendPad = 8

func depthLegend(width int) *Canvas {
	barH, textH := 14, 12
	c := NewCanvas(width, legendPad*2+barH+textH, Vec3{0.12, 0.12, 0.12})
	barW := width - legendPad*2
	for x := 0; x < barW; x++ {
		t := 1 - float64(x)/float64(barW-1) // match depthColor: near bright
		c.FillRect(legendPad+x, legendPad, 1, barH, viridis(t))
	}
	drawText(c, legendPad, legendPad+barH+3, 1, fmt.Sprintf("%.1fM NEAR", DepthNear), Vec3{1, 1, 1})
	far := fmt.Sprintf("FAR %.1fM", DepthFar)
	drawText(c, width-legendPad-textWidth(1, far), legendPad+barH+3, 1, far, Vec3{1, 1, 1})
	return c
}

func normalLegend(width int) *Canvas {
	c := NewCanvas(width, legendPad*2+12, Vec3{0.12, 0.12, 0.12})
	entries := []struct {
		label string
		col   Vec3
	}{
		{"+X", normalColor(Vec3{1, 0, 0})},
		{"+Y", normalColor(Vec3{0, 1, 0})},
		{"+Z", normalColor(Vec3{0, 0, 1})},
		{"-X", normalColor(Vec3{-1, 0, 0})},
		{"-Y", normalColor(Vec3{0, -1, 0})},
		{"-Z", normalColor(Vec3{0, 0, -1})},
	}
	x := legendPad
	for _, e := range entries {
		c.FillRect(x, legendPad, 10, 10, e.col)
		drawText(c, x+13, legendPad+2, 1, e.label, Vec3{1, 1, 1})
		x += 13 + textWidth(1, e.label) + 10
	}
	return c
}

func materialLegend(width int) *Canvas {
	rows := len(materials)
	c := NewCanvas(width, legendPad*2+rows*12, Vec3{0.12, 0.12, 0.12})
	for i, m := range materials {
		y := legendPad + i*12
		c.FillRect(legendPad, y, 10, 10, matColor(uint8(i)))
		label := fmt.Sprintf("%d %s", i, upper(m.Name))
		drawText(c, legendPad+14, y+2, 1, label, Vec3{1, 1, 1})
	}
	return c
}

func passLegend(width int) *Canvas {
	rows := len(passNames) + 1
	c := NewCanvas(width, legendPad*2+rows*12, Vec3{0.12, 0.12, 0.12})
	for i, name := range passNames {
		y := legendPad + i*12
		c.FillRect(legendPad, y, 10, 10, passPalette[i])
		drawText(c, legendPad+14, y+2, 1, fmt.Sprintf("%d %s", i, name), Vec3{1, 1, 1})
	}
	y := legendPad + len(passNames)*12
	c.FillRect(legendPad, y, 10, 10, boundaryColor)
	drawText(c, legendPad+14, y+2, 1, "PASS BOUNDARY", Vec3{1, 1, 1})
	return c
}

func upper(s string) string {
	b := []byte(s)
	for i, ch := range b {
		if ch >= 'a' && ch <= 'z' {
			b[i] = ch - 32
		}
	}
	return string(b)
}
