package pfm

// MarkerGeometry describes the orientation triangle baked into test scenes.
// The canonical marker is an upward-pointing triangle in the visual top band.
// If rows are stored reversed, the same triangle lands in the bottom band
// pointing downward.
type MarkerGeometry struct {
	CenterX    int
	BandHeight int
	HalfBase   int
	ApexRow    int
	// Margin keeps the triangle away from the frame edge and labels.
	Margin int
}

// DefaultMarker sizes the marker from the frame dimensions.
func DefaultMarker(width, height int) MarkerGeometry {
	band := height / 8
	if band < 12 {
		band = 12
	}
	if band > height/2 {
		band = height / 2
	}
	if band < 3 {
		band = height
	}
	halfBase := width / 10
	if halfBase < 8 {
		halfBase = 8
	}
	if halfBase*2 >= width {
		halfBase = width / 3
	}
	if halfBase < 1 {
		halfBase = 1
	}
	return MarkerGeometry{
		CenterX:    width / 2,
		BandHeight: band,
		HalfBase:   halfBase,
		ApexRow:    1,
		Margin:     markerMargin(band),
	}
}

func markerMargin(band int) int {
	if band >= 10 {
		return 2
	}
	return 0
}

// TopContains reports whether the pixel belongs to the canonical upward
// triangle marker in the top band.
func (g MarkerGeometry) TopContains(x, y, width, height int) bool {
	return g.triangleAt(x, y, 0, true)
}

// triangleAt matches the marker inside a band whose first row is bandStart.
// up=true draws an apex-at-top triangle; up=false mirrors it vertically,
// which is how a row-reversed file presents the same marker in the bottom band.
func (g MarkerGeometry) triangleAt(x, y, bandStart int, up bool) bool {
	local := y - bandStart
	apex := g.ApexRow + g.Margin
	baseRow := g.BandHeight - 1 - g.Margin
	if local < apex || local > baseRow {
		return false
	}
	row := local
	if !up {
		row = baseRow - (local - apex)
	}
	span := float64(g.HalfBase) * float64(row-apex) / float64(baseRow-apex)
	dx := x - g.CenterX
	if dx < 0 {
		dx = -dx
	}
	return float64(dx) <= span
}

// BottomContains mirrors the marker geometry into the bottom band.
func (g MarkerGeometry) BottomContains(x, y, width, height int, up bool) bool {
	return g.triangleAt(x, y, height-g.BandHeight, up)
}
