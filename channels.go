package main

import "math"

// Channel identifies a debug view. All views come from the same Frame,
// so switching channels can never move the camera.
type Channel string

const (
	ChBeauty   Channel = "beauty"
	ChDepth    Channel = "depth"
	ChNormal   Channel = "normal"
	ChMaterial Channel = "material"
	ChPass     Channel = "pass"
)

// View renders one channel of the frame into a canvas (no legend).
func View(f *Frame, ch Channel) *Canvas {
	c := NewCanvas(f.W, f.H, Vec3{0, 0, 0})
	for i := 0; i < f.W*f.H; i++ {
		switch ch {
		case ChBeauty:
			c.Pix[i] = f.Color[i]
		case ChDepth:
			if math.IsInf(f.Depth[i], 1) {
				c.Pix[i] = Vec3{0, 0, 0}
			} else {
				c.Pix[i] = depthColor(f.Depth[i])
			}
		case ChNormal:
			if math.IsInf(f.Depth[i], 1) {
				c.Pix[i] = Vec3{0.05, 0.05, 0.05}
			} else {
				c.Pix[i] = normalColor(f.Normal[i])
			}
		case ChMaterial:
			if f.PassID[i] == PassSky {
				c.Pix[i] = matColor(0)
			} else {
				c.Pix[i] = matColor(f.MatID[i])
			}
		case ChPass:
			c.Pix[i] = passPalette[f.PassID[i]]
		}
	}
	if ch == ChPass {
		boundary := passBoundaries(f)
		for i, on := range boundary {
			if on {
				c.Pix[i] = boundaryColor
			}
		}
	}
	return c
}

// passBoundaries marks pixels whose pass ID differs from a neighbor.
func passBoundaries(f *Frame) []bool {
	out := make([]bool, f.W*f.H)
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := y*f.W + x
			if x+1 < f.W && f.PassID[i+1] != f.PassID[i] {
				out[i], out[i+1] = true, true
			}
			if y+1 < f.H && f.PassID[i+f.W] != f.PassID[i] {
				out[i], out[i+f.W] = true, true
			}
		}
	}
	return out
}

// Overlay renders channels as semi-transparent layers stacked over the
// beauty image, in the order given. Pass boundaries stay crisp on top.
func Overlay(f *Frame, channels []Channel) *Canvas {
	base := View(f, ChBeauty)
	for _, ch := range channels {
		if ch == ChBeauty || ch == ChPass {
			continue
		}
		layer := View(f, ch)
		for i := range base.Pix {
			base.Pix[i] = Lerp(base.Pix[i], layer.Pix[i], 0.55)
		}
	}
	for _, ch := range channels {
		if ch != ChPass {
			continue
		}
		b := passBoundaries(f)
		for i, on := range b {
			if on {
				base.Pix[i] = boundaryColor
			}
		}
	}
	return base
}
