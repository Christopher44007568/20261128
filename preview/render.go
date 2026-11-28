package preview

import (
	"image"
	"image/color"

	"assetpack/scan"
)

// Cell layout constants for the preview image.
const (
	cellSize   = 96
	cellGap    = 12
	gridCols   = 3
	legendH    = 64
	sideMargin = 16
)

// CellInfo records what one colored region in the preview stands for.
type CellInfo struct {
	Index    int           `json:"index"`
	X        int           `json:"x"`
	Y        int           `json:"y"`
	Size     int           `json:"size"`
	Node     scan.NodeView `json:"node"`
	ColorHex string        `json:"colorHex"`
}

// LegendEntry explains one swatch at the bottom of the preview.
type LegendEntry struct {
	Badge    string `json:"badge"`
	ColorHex string `json:"colorHex"`
	Meaning  string `json:"meaning"`
}

// Layout is the machine-readable companion of the preview image.
type Layout struct {
	Width  int           `json:"width"`
	Height int           `json:"height"`
	Cells  []CellInfo    `json:"cells"`
	Legend []LegendEntry `json:"legend"`
}

var legendMeanings = map[string]string{
	scan.BadgeOK:          "healthy asset",
	scan.BadgeMissingTex:  "material references a missing texture",
	scan.BadgeMissingRef:  "asset references a missing mesh/material/scene",
	scan.BadgeDuplicateID: "multiple assets share this id",
	scan.BadgeCycle:       "asset participates in a cyclic dependency",
}

var legendOrder = []string{
	scan.BadgeOK,
	scan.BadgeMissingTex,
	scan.BadgeMissingRef,
	scan.BadgeDuplicateID,
	scan.BadgeCycle,
}

// Render draws the error-colored preview for a scan report.
func Render(report *scan.Report) (*image.RGBA, *Layout) {
	n := len(report.Nodes)
	rows := (n + gridCols - 1) / gridCols
	if rows == 0 {
		rows = 1
	}
	width := sideMargin*2 + gridCols*cellSize + (gridCols-1)*cellGap
	height := sideMargin + rows*cellSize + (rows-1)*cellGap + legendH

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fill(img, img.Bounds(), colorBackground)

	layout := &Layout{Width: width, Height: height}
	for i, node := range report.Nodes {
		col := i % gridCols
		row := i / gridCols
		x0 := sideMargin + col*(cellSize+cellGap)
		y0 := sideMargin + row*(cellSize+cellGap)
		base := ColorForBadge(node.Badge)
		rect := image.Rect(x0, y0, x0+cellSize, y0+cellSize)
		drawCell(img, rect, base, node.Badge)
		layout.Cells = append(layout.Cells, CellInfo{
			Index:    i,
			X:        x0,
			Y:        y0,
			Size:     cellSize,
			Node:     node,
			ColorHex: hexColor(base),
		})
	}

	drawLegend(img, width, height, layout)
	return img, layout
}

func drawCell(img *image.RGBA, rect image.Rectangle, base color.RGBA, badge string) {
	bright := lighter(base)
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			c := base
			switch badge {
			case scan.BadgeMissingTex:
				// Checkerboard marks a missing texture.
				if ((x/12)+(y/12))%2 == 0 {
					c = bright
				}
			case scan.BadgeMissingRef:
				// Horizontal stripes mark a dangling reference.
				if (y/10)%2 == 0 {
					c = bright
				}
			case scan.BadgeDuplicateID:
				// Vertical bars mark a duplicated id.
				if (x/10)%2 == 0 {
					c = bright
				}
			case scan.BadgeCycle:
				// Diagonal stripes mark a dependency cycle.
				if ((x+y)/10)%2 == 0 {
					c = bright
				}
			}
			img.Set(x, y, c)
		}
	}
	frameRect(img, rect, colorCellFrame)
}

func drawLegend(img *image.RGBA, width, height int, layout *Layout) {
	swatch := 24
	gap := 8
	x := sideMargin
	y := height - legendH + 20
	for _, badge := range legendOrder {
		c := ColorForBadge(badge)
		rect := image.Rect(x, y, x+swatch, y+swatch)
		fill(img, rect, c)
		frameRect(img, rect, colorCellFrame)
		layout.Legend = append(layout.Legend, LegendEntry{
			Badge:    badge,
			ColorHex: hexColor(c),
			Meaning:  legendMeanings[badge],
		})
		x += swatch + gap
	}
}

func fill(img *image.RGBA, rect image.Rectangle, c color.Color) {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

func frameRect(img *image.RGBA, rect image.Rectangle, c color.Color) {
	for x := rect.Min.X; x < rect.Max.X; x++ {
		img.Set(x, rect.Min.Y, c)
		img.Set(x, rect.Max.Y-1, c)
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		img.Set(rect.Min.X, y, c)
		img.Set(rect.Max.X-1, y, c)
	}
}

func hexColor(c color.RGBA) string {
	const digits = "0123456789abcdef"
	b := []byte("#000000")
	vals := []uint8{c.R, c.G, c.B}
	for i, v := range vals {
		b[1+i*2] = digits[v>>4]
		b[2+i*2] = digits[v&0x0f]
	}
	return string(b)
}
