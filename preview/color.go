package preview

import "image/color"

// Error colors are deliberately vivid and distinct so a preview points at the
// concrete problem source. None of them is black: an error package must never
// collapse into an all-black render that could be mistaken for a pass.
var (
	ColorOK = color.RGBA{R: 46, G: 160, B: 67, A: 255}

	ColorMissingTexture = color.RGBA{R: 216, G: 27, B: 196, A: 255} // magenta
	ColorMissingRef     = color.RGBA{R: 230, G: 140, B: 30, A: 255} // orange
	ColorDuplicateID    = color.RGBA{R: 220, G: 40, B: 40, A: 255}  // red
	ColorCycle          = color.RGBA{R: 120, G: 60, B: 200, A: 255} // violet

	colorBackground = color.RGBA{R: 24, G: 26, B: 30, A: 255}
	colorCellFrame  = color.RGBA{R: 235, G: 235, B: 240, A: 255}
)

// ColorForBadge maps a scan badge to its diagnostic preview color.
func ColorForBadge(badge string) color.RGBA {
	switch badge {
	case "MISSING_TEXTURE":
		return ColorMissingTexture
	case "MISSING_REFERENCE":
		return ColorMissingRef
	case "DUPLICATE_ID":
		return ColorDuplicateID
	case "CYCLIC_DEPENDENCY":
		return ColorCycle
	default:
		return ColorOK
	}
}

// lighter returns a brighter tone of c for checkerboard and stripe patterns.
func lighter(c color.RGBA) color.RGBA {
	scale := func(v uint8) uint8 {
		s := uint16(v) + 70
		if s > 255 {
			s = 255
		}
		return uint8(s)
	}
	return color.RGBA{R: scale(c.R), G: scale(c.G), B: scale(c.B), A: 255}
}
