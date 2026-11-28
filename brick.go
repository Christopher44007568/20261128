package main

import (
	"image/color"
	"math"
)

// brickPoly returns the 8-point outline of a brick with its corners cut
// according to Chips (TL, TR, BR, BL).
func brickPoly(b *Brick) []pt {
	x, y, w, h := b.X, b.Y, b.W, b.H
	c := b.Chips
	return []pt{
		{x + c[0], y}, {x + w - c[1], y},
		{x + w, y + c[1]}, {x + w, y + h - c[2]},
		{x + w - c[2], y + h}, {x + c[3], y + h},
		{x, y + h - c[3]}, {x, y + c[0]},
	}
}

func (c *Canvas) Brick(b *Brick, texSeed int64) {
	poly := brickPoly(b)
	c.FillPolyTex(poly, b.Col, texSeed+int64(b.Course)*7919+int64(b.Idx)*104729)
	c.Outline(poly, scaleCol(b.Col, 0.55), 0.6)
}

// Cracks draws deterministic random-walk cracks across a damaged brick.
func (c *Canvas) Cracks(b *Brick, seed int64) {
	rng := brickRNG(seed+707, b.Course, b.Idx)
	dark := color.RGBA{40, 26, 22, 255}
	for k := 0; k < 1+rng.Intn(2); k++ {
		// Start on a random edge, walk inward with jitter.
		edge := rng.Intn(4)
		var p pt
		switch edge {
		case 0:
			p = pt{b.X + rng.Float64()*b.W, b.Y}
		case 1:
			p = pt{b.X + rng.Float64()*b.W, b.Y + b.H}
		case 2:
			p = pt{b.X, b.Y + rng.Float64()*b.H}
		default:
			p = pt{b.X + b.W, b.Y + rng.Float64()*b.H}
		}
		ang := math.Atan2(b.Y+b.H/2-p.y, b.X+b.W/2-p.x)
		steps := 6 + rng.Intn(8)
		for s := 0; s < steps; s++ {
			ang += (rng.Float64() - 0.5) * 1.1
			ln := 2 + rng.Float64()*4
			q := pt{p.x + math.Cos(ang)*ln, p.y + math.Sin(ang)*ln}
			c.Line(p, q, dark, 0.7)
			p = q
		}
	}
}

func rubblePoly(r Rubble) []pt {
	hw, hh := r.W/2, r.H/2
	ca, sa := math.Cos(r.Angle), math.Sin(r.Angle)
	corners := []pt{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}}
	out := make([]pt, 4)
	for i, p := range corners {
		out[i] = pt{
			r.X + p.x*ca - p.y*sa,
			r.Y + p.x*sa + p.y*ca,
		}
	}
	return out
}

// RenderWall draws mortar, bricks, cracks and rubble into a PNG. scale and
// (centerX, centerY) define the camera, so the zoomed joint view reuses the
// exact same geometry.
func RenderWall(w *Wall, rubble []Rubble, scale, centerX, centerY float64, outW, outH int, path string) error {
	cv := NewCanvas(outW, outH, scale, centerX, centerY)
	cv.Mortar(w.Seed)
	cv.CavityShadow(w)
	for _, b := range w.Bricks {
		if b.Missing {
			continue
		}
		cv.Brick(b, w.Seed)
	}
	for _, r := range rubble {
		poly := rubblePoly(r)
		cv.FillPolyTex(poly, r.Col, w.Seed+31337)
		cv.Outline(poly, scaleCol(r.Col, 0.5), 0.6)
	}
	for _, b := range w.Bricks {
		if !b.Missing && b.Cracked {
			cv.Cracks(b, w.Seed)
		}
	}
	return savePNG(cv.Img, path)
}

// CavityShadow darkens the exact union of missing-brick cells (expanded by
// half a mortar joint) so the collapse opening reads as depth. Drawing the
// same opaque color per cell makes overlaps harmless.
func (c *Canvas) CavityShadow(w *Wall) {
	dark := color.RGBA{54, 46, 40, 255}
	pad := w.Cfg.Mortar * 0.5
	for _, b := range w.Bricks {
		if !b.Missing {
			continue
		}
		poly := []pt{
			{b.X - pad, b.Y - pad}, {b.X + b.W + pad, b.Y - pad},
			{b.X + b.W + pad, b.Y + b.H + pad}, {b.X - pad, b.Y + b.H + pad},
		}
		c.FillPolyTex(poly, dark, w.Seed+412)
	}
}
