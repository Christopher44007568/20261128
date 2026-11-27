package scene

import (
	"math"

	"pfmtool/pfm"
)

// Size of the synthetic HDR frame.
const (
	Width  = 320
	Height = 240
)

// Build synthesizes an RGB HDR scene with:
//   - a smooth low-dynamic gradient background,
//   - a warm highlight disk whose radiance exceeds 1,
//   - a dark cool patch,
//   - a rectangular NaN region,
//   - an upward golden triangle marker in the visual top band,
//   - TOP / BOTTOM labels so orientation is obvious in previews.
func Build() *pfm.Image {
	im := pfm.NewRGB(Width, Height)
	marker := pfm.DefaultMarker(Width, Height)

	highlightX, highlightY := Width*3/4, Height/3
	nanRect := [4]int{24, Height * 2 / 5, 64, Height*2/5 + 34}

	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			base := (y*Width + x) * 3
			fx := float32(x) / Width
			fy := float32(y) / Height

			r := 0.18 + 0.22*fx
			g := 0.16 + 0.20*fy
			b := 0.22 + 0.18*(1-fx)

			// Cool dark patch.
			if x > Width/6 && x < Width/3 && y > Height/2 && y < Height*2/3 {
				r, g, b = 0.02, 0.03, 0.08
			}

			// Warm highlight: radiance intentionally above 1 and must be
			// preserved numerically through parse and write-back.
			dx := float32(x-highlightX) / 26
			dy := float32(y-highlightY) / 26
			d2 := dx*dx + dy*dy
			if d2 < 1 {
				glow := 1 + 6.5*(1-d2)
				r = glow
				g = glow * 0.62
				b = glow * 0.18
			}

			// Golden orientation marker.
			if marker.TopContains(x, y, Width, Height) {
				r, g, b = 1.4, 1.1, 0.25
			}

			im.Pix[base] = r
			im.Pix[base+1] = g
			im.Pix[base+2] = b

			// Explicit NaN region, applied last so it cannot be overwritten.
			if x >= nanRect[0] && x < nanRect[2] && y >= nanRect[1] && y < nanRect[3] {
				nan := float32(math.NaN())
				im.Pix[base], im.Pix[base+1], im.Pix[base+2] = nan, nan, nan
			}
		}
	}
	return im
}

// NaNRect returns the synthesized NaN region as minX, minY, maxX, maxY.
func NaNRect() [4]int {
	return [4]int{24, Height * 2 / 5, 64, Height*2/5 + 34}
}

// HighlightCenter returns the disk center used by Build.
func HighlightCenter() (int, int) {
	return Width * 3 / 4, Height / 3
}
