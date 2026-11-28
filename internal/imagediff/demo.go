package imagediff

import "image"

// DemoScene is the synthetic rendering test fixture. Two render paths draw
// the same scene with deliberately different geometry placement, palette,
// checker frequency and edge filtering so every error source is exercised:
// displaced circle/line edges become geometry errors, un-supersampled edge
// coverage becomes anti-aliasing errors, checker frequency becomes texture
// errors, and the panel rebalance becomes color errors.
type DemoScene struct {
	Width, Height int
	// SSAA sets supersampling factor for the reference path; the current
	// path always rasterizes 1x to produce anti-aliasing differences.
	SSAA int
	// Shift offsets primitive positions to produce geometry differences.
	ShiftX, ShiftY int
	// ColorShift rebalances the panel fill to produce color differences.
	ColorShift [3]int
	// CheckerSize changes the pattern frequency for texture differences.
	CheckerSize int
}

// DefaultDemoScene is the shared geometry used by both paths.
func DefaultDemoScene() DemoScene {
	return DemoScene{
		Width: 512, Height: 384, SSAA: 4, ShiftX: 0, ShiftY: 0,
		ColorShift:  [3]int{0, 0, 0},
		CheckerSize: 16,
	}
}

// ReferencePath renders the high-quality golden screenshot.
func (s DemoScene) ReferencePath() *image.NRGBA {
	return s.render(s.SSAA, 0, 0, [3]int{0, 0, 0}, s.CheckerSize)
}

// CurrentPath renders the second pipeline: no supersampling, displaced
// primitives, shifted panel color and a finer checker pattern.
func (s DemoScene) CurrentPath() *image.NRGBA {
	return s.render(1, 4, 3, [3]int{-28, 14, 22},
		maxInt(s.CheckerSize/2, 4))
}

// render rasterizes the scene. ssaa>1 renders at ssaa*x resolution and box
// downsamples back, giving analytic anti-aliased edges.
func (s DemoScene) render(ssaa, shiftX, shiftY int, colorShift [3]int,
	checker int) *image.NRGBA {

	if ssaa < 1 {
		ssaa = 1
	}
	hw, hh := s.Width*ssaa, s.Height*ssaa
	hi := newCanvas(hw, hh)

	for y := 0; y < hh; y++ {
		v := uint8(30 + 70*y/hh)
		hi.fillRect(image.Rect(0, y, hw, y+1), [3]uint8{v, v, uint8(v + 12)})
	}

	panel := image.Rect(40*ssaa, 60*ssaa, 200*ssaa, 220*ssaa).
		Add(image.Pt(shiftX*ssaa, shiftY*ssaa))
	panelCol := [3]uint8{
		clamp8(float64(90 + colorShift[0])),
		clamp8(float64(130 + colorShift[1])),
		clamp8(float64(200 + colorShift[2])),
	}
	hi.fillRect(panel, panelCol)

	cb := image.Rect(240*ssaa, 60*ssaa, 470*ssaa, 220*ssaa)
	step := checker * ssaa
	for yy := cb.Min.Y; yy < cb.Max.Y; yy += step {
		for xx := cb.Min.X; xx < cb.Max.X; xx += step {
			rect := image.Rect(xx, yy,
				minInt(xx+step, cb.Max.X), minInt(yy+step, cb.Max.Y))
			if ((xx-cb.Min.X)/step+(yy-cb.Min.Y)/step)%2 == 0 {
				hi.fillRect(rect, [3]uint8{210, 210, 210})
			} else {
				hi.fillRect(rect, [3]uint8{70, 70, 80})
			}
		}
	}

	cx, cy, rad := (360+shiftX)*ssaa, (300+shiftY)*ssaa, 52*ssaa
	fillCircle(hi, cx, cy, rad, [3]uint8{235, 120, 60})

	line(hi, 60*ssaa, (300+shiftY)*ssaa, (230+shiftX)*ssaa,
		(330+shiftY)*ssaa, 6*ssaa, [3]uint8{240, 230, 120})

	// Fixed-position rounded swatch: identical geometry and color on both
	// paths, so the only difference is supersampled vs hard edge coverage,
	// which must attribute to anti-aliasing rather than geometry.
	swatch := image.Rect(442*ssaa, 16*ssaa, 494*ssaa, 46*ssaa)
	hi.fillRect(swatch, [3]uint8{180, 90, 200})

	if ssaa == 1 {
		return hi.img
	}
	down := hi.img
	for down.Bounds().Dx() > s.Width {
		down = DownsampleArea(down)
	}
	return down
}

func fillCircle(c *nrgbaCanvas, cx, cy, r int, col [3]uint8) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r*r {
				c.set(x, y, col)
			}
		}
	}
}

// line rasterizes a thick segment by stamping circles along its spine.
func line(c *nrgbaCanvas, x0, y0, x1, y1, width int, col [3]uint8) {
	dx, dy := x1-x0, y1-y0
	steps := maxInt(absInt(dx), absInt(dy))
	if steps == 0 {
		fillCircle(c, x0, y0, width/2, col)
		return
	}
	for i := 0; i <= steps; i++ {
		x := x0 + dx*i/steps
		y := y0 + dy*i/steps
		fillCircle(c, x, y, width/2, col)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
