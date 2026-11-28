package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
)

type Scene struct {
	Leaf256      *image.RGBA
	Alpha256     *image.RGBA
	Leaf320      *image.RGBA
	Alpha320     *image.RGBA
	Coverage     map[string][]float64
	Shadow       map[string]*image.RGBA
	OriginalStat *image.RGBA
}

func generateStaticScene() (*Scene, error) {
	s := &Scene{
		Coverage: make(map[string][]float64, 4),
		Shadow:   make(map[string]*image.RGBA, 4),
	}

	leaf256, alphaField := renderLeafRGBA(256, 256, textureView(), 4)
	s.Leaf256 = compositeRGB(leaf256, checkerboard(256, 256, 16))
	s.Alpha256 = alphaImage(alphaField, 256, 256)

	sv := shadowView()
	s.Leaf320, _ = renderLeafRGBA(320, 320, sv, 4)
	s.OriginalStat = compositeRGB(s.Leaf320, solidImage(320, 320, groundColor))
	s.Alpha320 = alphaImage(s.alphaImageField(320, 320, sv), 320, 320)

	for _, mode := range []string{"clip", "a2c4", "a2c8", "truth"} {
		cov := renderCoverage(sv, 320, 320, mode)
		s.Coverage[mode] = cov
		s.Shadow[mode] = coverageImage(cov, 320, 320)
	}

	if err := savePNG("artifacts/01_leaf_original.png", s.Leaf256); err != nil {
		return nil, err
	}
	if err := savePNG("artifacts/02_leaf_alpha.png", s.Alpha256); err != nil {
		return nil, err
	}
	for name, file := range map[string]string{
		"clip":  "artifacts/04_shadow_clip.png",
		"a2c4":  "artifacts/05_shadow_a2c4.png",
		"a2c8":  "artifacts/06_shadow_a2c8.png",
		"truth": "artifacts/07_shadow_truth.png",
	} {
		if err := savePNG(file, s.Shadow[name]); err != nil {
			return nil, err
		}
	}

	comparison := composePanels([]Panel{
		{Title: "ORIGINAL LEAF", Image: s.OriginalStat},
		{Title: "ALPHA CLIP SHADOW", Image: s.Shadow["clip"]},
		{Title: "A2C 4X SHADOW", Image: s.Shadow["a2c4"]},
		{Title: "A2C 8X SHADOW", Image: s.Shadow["a2c8"]},
		{Title: "GROUND TRUTH 12X SS", Image: s.Shadow["truth"]},
	}, 320, 320, 30, 12, 6)
	if err := savePNG("artifacts/03_shadow_comparison.png", comparison); err != nil {
		return nil, err
	}
	fmt.Println("static shadows ready")
	return s, nil
}

func (s *Scene) alphaImageField(w, h int, view ShadowView) []float64 {
	field := make([]float64, w*h)
	pattern := gridPattern(4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			field[y*w+x] = view.alphaAt(float64(x), float64(y), pattern)
		}
	}
	return field
}

func renderZoomPanels(s *Scene, roi image.Rectangle) []Panel {
	size := 300
	alpha := cropImage(s.Alpha320, roi)
	clip := cropImage(s.Shadow["clip"], roi)
	a2c := cropImage(s.Shadow["a2c8"], roi)
	truth := cropImage(s.Shadow["truth"], roi)
	return []Panel{
		{Title: "ZOOM ALPHA MASK", Image: resizeBilinear(alpha, size, size)},
		{Title: "ZOOM CLIP", Image: resizeBilinear(clip, size, size)},
		{Title: "ZOOM A2C 8X", Image: resizeBilinear(a2c, size, size)},
		{Title: "ZOOM TRUTH", Image: resizeBilinear(truth, size, size)},
	}
}

func drawSampleFootprint(w, h int, pattern []Vec2, label string) *image.RGBA {
	img := solidImage(w, h, color.RGBA{25, 25, 29, 255})
	margin := 12
	size := h - 2*margin
	x0, y0 := (w-size)/2, margin
	draw.Draw(img, image.Rect(x0, y0, x0+size, y0+size),
		&image.Uniform{C: color.RGBA{226, 214, 188, 255}}, image.Point{}, draw.Src)
	for i := 1; i < 8; i++ {
		gx := x0 + i*size/8
		gy := y0 + i*size/8
		drawThinLine(img, gx, y0, gx, y0+size, color.RGBA{205, 192, 167, 255})
		drawThinLine(img, x0, gy, x0+size, gy, color.RGBA{205, 192, 167, 255})
	}
	for i, p := range pattern {
		cx := x0 + int(math.Round(p.X*float64(size)))
		cy := y0 + int(math.Round(p.Y*float64(size)))
		drawDisc(img, cx, cy, 3, color.RGBA{45, 92, 49, 255})
		drawDisc(img, cx, cy, 1, color.RGBA{120, 210, 105, 255})
		if len(pattern) <= 4 {
			_ = i
		}
	}
	drawText(img, 6, 4, 1, label, headerFG)
	return img
}

func drawThinLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	steps := max(abs(x1-x0), abs(y1-y0))
	if steps == 0 {
		return
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(math.Round(float64(x0) + float64(x1-x0)*t))
		y := int(math.Round(float64(y0) + float64(y1-y0)*t))
		if image.Pt(x, y).In(img.Bounds()) {
			img.SetRGBA(x, y, c)
		}
	}
}

func drawDisc(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r && image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
