package road

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
)

// RenderOptions controls how the signed distance field is shaded.
type RenderOptions struct {
	ContourMeters float64 // draw a dark iso-line at this spacing; 0 disables
	EdgeWidth     int     // pixels used to mark the road boundary
	CenterLine    bool
}

// WriteDistancePNG renders the top-down field. Inside the road runs from dark
// gray (edge) to light gray (center); outside fades to black. Iso-contours, the
// road boundary and the centerline are overlaid so the map reads as a texture.
func WriteDistancePNG(w io.Writer, df *DistanceField, opt RenderOptions) error {
	img := image.NewGray(image.Rect(0, 0, df.Cols, df.Rows))
	maxInside := 1.0
	for r := 0; r < df.Rows; r++ {
		for c := 0; c < df.Cols; c++ {
			if df.Inside[r][c] && df.Grid[r][c] > maxInside {
				maxInside = df.Grid[r][c]
			}
		}
	}

	for r := 0; r < df.Rows; r++ {
		for c := 0; c < df.Cols; c++ {
			d := df.Grid[r][c]
			var g uint8
			if d >= 0 {
				// 90 at the edge up to 235 at the deepest interior point.
				t := math.Pow(math.Min(1, d/maxInside), 0.7)
				g = uint8(90 + 145*t)
			} else {
				t := math.Min(1, -d/(4*maxInside))
				g = uint8(70 * (1 - t))
			}
			img.SetGray(c, r, color.Gray{Y: g})
		}
	}

	overlay := image.NewGray(img.Bounds())
	copy(overlay.Pix, img.Pix)
	if opt.ContourMeters > 0 {
		drawContours(overlay, df, opt)
	}
	if opt.CenterLine {
		drawCenterLine(overlay, df)
	}
	return png.Encode(w, overlay)
}

func drawContours(img *image.Gray, df *DistanceField, opt RenderOptions) {
	set := func(c, r int, y uint8) {
		if c >= 0 && c < df.Cols && r >= 0 && r < df.Rows {
			img.SetGray(c, r, color.Gray{Y: y})
		}
	}
	for r := 1; r < df.Rows-1; r++ {
		for c := 1; c < df.Cols-1; c++ {
			d := df.Grid[r][c]
			if !df.Inside[r][c] {
				continue
			}
			// Boundary band: the strongest marker.
			if df.Grid[r][c] <= float64(opt.EdgeWidth)*df.Pixel {
				set(c, r, 20)
				continue
			}
			// Iso-contour via level crossing against a neighbor.
			level := math.Round(d/opt.ContourMeters) * opt.ContourMeters
			if (df.Grid[r-1][c] < level && d >= level) ||
				(df.Grid[r][c-1] < level && d >= level) {
				set(c, r, 35)
			}
		}
	}
}

// drawCenterLine marks the pixel column/row nearest the centerline projection
// by detecting the local distance maximum across each row of the field.
func drawCenterLine(img *image.Gray, df *DistanceField) {
	for r := 0; r < df.Rows; r++ {
		bestC, bestD := -1, 0.0
		for c := 0; c < df.Cols; c++ {
			if df.Inside[r][c] && df.Grid[r][c] > bestD {
				bestD = df.Grid[r][c]
				bestC = c
			}
		}
		if bestC >= 0 {
			img.SetGray(bestC, r, color.Gray{Y: 250})
			if bestC+1 < df.Cols {
				img.SetGray(bestC+1, r, color.Gray{Y: 250})
			}
		}
	}
}

// WriteUVDistancePNG builds a texture in road UV space (u across the section,
// v along arc length). Each texel stores the lateral distance to the nearest
// profile edge as grayscale, giving a tileable strip texture for the material.
func WriteUVDistancePNG(w io.Writer, mesh *RoadMesh, width, height int) error {
	img := image.NewGray(image.Rect(0, 0, width, height))
	m := len(mesh.Profile)
	half := mesh.Profile[m-1].Offset
	for py := 0; py < height; py++ {
		for px := 0; px < width; px++ {
			u := float64(px) / float64(width-1)
			offset := (u - 0.5) * 2 * half
			dist := half - math.Abs(offset) // distance to the outer shoulder edge
			t := clamp01(dist / half)
			img.SetGray(px, py, color.Gray{Y: uint8(40 + 215*t)})
		}
	}
	// Mark lane edges and crown as darker stripes so the texture is readable.
	laneHalf := mesh.Profile[1].Offset
	for _, off := range []float64{-laneHalf, 0, laneHalf} {
		px := int((off/half + 1) * 0.5 * float64(width))
		for py := 0; py < height; py++ {
			img.SetGray(clampInt(px, 0, width-1), py, color.Gray{Y: 25})
		}
	}
	return png.Encode(w, img)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
