package main

// Lamp describes a small emissive disc in normalized coordinates
// (0..1 relative to image height) so scenes are resolution
// independent by construction.
type Lamp struct {
	X, Y      float32 // center, fraction of image height
	Radius    float32 // fraction of image height
	Intensity float32 // HDR emissive power, > 1 drives bloom
	R, G, B   float32 // tint
}

func drawLamp(im *Image, l Lamp) {
	cx, cy := l.X*float32(im.H), l.Y*float32(im.H)
	rad := l.Radius * float32(im.H)
	r2 := rad * rad
	x0 := clampi(int(cx-rad)-1, 0, im.W-1)
	x1 := clampi(int(cx+rad)+1, 0, im.W-1)
	y0 := clampi(int(cy-rad)-1, 0, im.H-1)
	y1 := clampi(int(cy+rad)+1, 0, im.H-1)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx, dy := float32(x)+0.5-cx, float32(y)+0.5-cy
			d2 := dx*dx + dy*dy
			if d2 > r2 {
				continue
			}
			// Soft edge over the outermost 15% of the radius.
			edge := clampf((r2-d2)/(0.3*r2), 0, 1)
			i := (y*im.W + x) * 3
			im.Pix[i] += l.R * l.Intensity * edge
			im.Pix[i+1] += l.G * l.Intensity * edge
			im.Pix[i+2] += l.B * l.Intensity * edge
		}
	}
}

func background(im *Image, v float32) {
	for i := range im.Pix {
		im.Pix[i] = v
	}
}

// SceneSingleLight renders one warm lamp slightly off-center.
func SceneSingleLight(w, h int) *Image {
	im := NewImage(w, h)
	background(im, 0.02)
	drawLamp(im, Lamp{X: 0.28, Y: 0.5, Radius: 0.045, Intensity: 12, R: 1.0, G: 0.85, B: 0.6})
	return im
}

// SceneLightRow renders a row of lamps with alternating tints and
// varying intensity to stress the threshold knee.
func SceneLightRow(w, h int) *Image {
	im := NewImage(w, h)
	background(im, 0.015)
	tints := [][3]float32{
		{1.0, 0.8, 0.55}, {0.6, 0.8, 1.0}, {1.0, 0.65, 0.5},
		{0.7, 1.0, 0.7}, {1.0, 0.85, 0.6},
	}
	aspect := float32(w) / float32(h)
	for i := 0; i < 5; i++ {
		x := (0.15 + 0.175*float32(i)) * aspect
		drawLamp(im, Lamp{
			X: x, Y: 0.5, Radius: 0.035,
			Intensity: 6 + 2*float32(i),
			R:         tints[i][0], G: tints[i][1], B: tints[i][2],
		})
	}
	return im
}
