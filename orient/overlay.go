package orient

import (
	"image"
	"image/color"

	"pfmtool/overlay"
	"pfmtool/pfm"
)

var (
	white = color.RGBA{R: 240, G: 240, B: 240, A: 255}
	black = color.RGBA{R: 10, G: 10, B: 10, A: 255}
	cyan  = color.RGBA{R: 64, G: 220, B: 220, A: 255}
	red   = color.RGBA{R: 255, G: 48, B: 48, A: 255}
)

// Status summarizes the orientation decisions drawn by Annotate.
type Status struct {
	EndiannessFlipped bool
	RowsFlipped       bool
	HeaderLittle      bool
	ChosenLittle      bool
}

// FromDiagnostics maps pfm diagnostics onto the overlay status.
func FromDiagnostics(d pfm.Diagnostics) Status {
	return Status{
		EndiannessFlipped: d.EndiannessFlipped,
		RowsFlipped:       d.FlippedVertically,
		HeaderLittle:      d.HeaderLittleEndian,
		ChosenLittle:      d.ChosenLittleEndian,
	}
}

// Annotate draws top/bottom labels, the orientation triangle, a border and a
// detection legend onto the preview. It mutates and returns the same image.
func Annotate(canvas *image.RGBA, marker pfm.MarkerGeometry, status Status) *image.RGBA {
	w := canvas.Bounds().Dx()
	h := canvas.Bounds().Dy()

	overlay.DrawText(canvas, 8, 6, 1, "TOP", white)
	overlay.DrawText(canvas, 8, h-14, 1, "BOTTOM", white)
	overlay.Arrow(canvas, marker.CenterX, marker.ApexRow+2,
		marker.HalfBase, marker.BandHeight-4, true, cyan)
	overlay.Rect(canvas, canvas.Bounds().Inset(1), white)

	endianState := "OK"
	if status.EndiannessFlipped {
		endianState = "FLIP"
	}
	rowState := "OK"
	if status.RowsFlipped {
		rowState = "FLIP"
	}
	legend := "ENDIAN:" + endianState + " ROWS:" + rowState
	tw := overlay.TextWidth(legend, 1)
	overlay.Tint(canvas, image.Rect(w-tw-10, 4, w-2, 16), black, 0.65)
	overlay.DrawText(canvas, w-tw-6, 6, 1, legend, red)
	return canvas
}
