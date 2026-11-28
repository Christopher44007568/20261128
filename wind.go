package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"os"
	"sort"
)

const (
	windFrames = 32
	windW      = 320
	windH      = 320
	gifPanelW  = 150
	gifPanelH  = 300
	gifGap     = 6
	gifMargin  = 4
	gifHeaderH = 30
	gifWidth   = gifMargin*2 + 3*gifPanelW + 2*gifGap
	gifHeight  = gifMargin*2 + gifHeaderH + gifPanelH
	gifDelayCS = 9
)

type WindResult struct {
	ClipFrames    [][]float64
	A2CFrames     [][]float64
	ClipThreshold float64
	A2CThreshold  float64
}

func generateWindSequence() (*WindResult, error) {
	res := &WindResult{}
	gifFrames := make([]*image.RGBA, 0, windFrames)
	for f := 0; f < windFrames; f++ {
		view := viewWithWind(Vec2{160, 158}, shadowScale, f, windFrames)
		clip := renderCoverage(view, windW, windH, "clip")
		a2c := renderCoverage(view, windW, windH, "a2c8")
		res.ClipFrames = append(res.ClipFrames, clip)
		res.A2CFrames = append(res.A2CFrames, a2c)

		smallView := viewWithWind(Vec2{75, 150}, 126, f, windFrames)
		leaf, _ := renderLeafRGBA(gifPanelW, gifPanelH, smallView, 4)
		leafOnChecker := compositeRGB(leaf, checkerboard(gifPanelW, gifPanelH, 12))
		clipSmall := renderCoverage(smallView, gifPanelW, gifPanelH, "clip")
		a2cSmall := renderCoverage(smallView, gifPanelW, gifPanelH, "a2c8")
		panelClip := coverageImage(clipSmall, gifPanelW, gifPanelH)
		panelA2C := coverageImage(a2cSmall, gifPanelW, gifPanelH)
		gifFrames = append(gifFrames, windGIFCanvas(leafOnChecker, panelClip, panelA2C))
	}
	res.ClipThreshold = thresholdFlipRate(res.ClipFrames, windW, windH, 0.5)
	res.A2CThreshold = thresholdFlipRate(res.A2CFrames, windW, windH, 0.5)
	if err := encodeGIF("artifacts/13_wind.gif", gifFrames); err != nil {
		return nil, err
	}
	fmt.Println("wind sequence ready")
	return res, nil
}

func windGIFCanvas(leaf, clip, a2c *image.RGBA) *image.RGBA {
	img := solidImage(gifWidth, gifHeight, panelBG)
	draw.Draw(img, image.Rect(gifMargin, gifMargin, gifWidth-gifMargin, gifMargin+gifHeaderH),
		&image.Uniform{C: color.RGBA{24, 24, 27, 255}}, image.Point{}, draw.Src)
	drawText(img, 6, 4, 1, "WIND 32 FRAMES / FIXED 8X SAMPLES", headerFG)
	titles := []string{"LEAF", "ALPHA CLIP", "A2C 8X"}
	images := []*image.RGBA{leaf, clip, a2c}
	for i, src := range images {
		x := gifMargin + i*(gifPanelW+gifGap)
		drawText(img, x+5, gifMargin+17, 1, titles[i], headerDim)
		draw.Draw(img, image.Rect(x, gifMargin+gifHeaderH, x+gifPanelW, gifMargin+gifHeaderH+gifPanelH),
			src, image.Point{}, draw.Src)
	}
	return img
}

func thresholdFlipRate(frames [][]float64, w, h int, threshold float64) float64 {
	if len(frames) < 2 {
		return 0
	}
	flips, total := 0, 0
	for f := 1; f < len(frames); f++ {
		for i := 0; i < w*h; i++ {
			a := frames[f-1][i] >= threshold
			b := frames[f][i] >= threshold
			if a != b {
				flips++
			}
			total++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(flips) / float64(total)
}

func encodeGIF(path string, frames []*image.RGBA) error {
	pal := buildGIFPalette(frames)
	paletted := make([]*image.Paletted, len(frames))
	for i, frame := range frames {
		paletted[i] = quantizeFrame(frame, pal)
	}
	anim := &gif.GIF{
		Image:     paletted,
		Delay:     make([]int, len(frames)),
		LoopCount: 0,
	}
	for i := range anim.Delay {
		anim.Delay[i] = gifDelayCS
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := gif.EncodeAll(f, anim); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func buildGIFPalette(frames []*image.RGBA) color.Palette {
	pal := make(color.Palette, 0, 256)
	seen := make(map[color.RGBA]bool, 256)
	add := func(c color.RGBA) {
		c.A = 255
		if !seen[c] && len(pal) < 256 {
			seen[c] = true
			pal = append(pal, c)
		}
	}
	for i := 0; i < 96; i++ {
		add(shadowPixel(float64(i) / 95))
	}
	for _, c := range []color.RGBA{
		{245, 245, 245, 255}, {229, 229, 229, 255},
		{226, 214, 188, 255}, panelBG, headerFG, headerDim,
		{0, 0, 0, 255}, {150, 180, 132, 255}, {52, 166, 58, 255},
	} {
		add(c)
	}
	type hit struct {
		c color.RGBA
		n int
	}
	hits := make(map[color.RGBA]int)
	for _, frame := range frames {
		for y := 0; y < frame.Bounds().Dy(); y += 2 {
			for x := 0; x < frame.Bounds().Dx(); x += 2 {
				hits[frame.RGBAAt(x, y)]++
			}
		}
	}
	top := make([]hit, 0, len(hits))
	for c, n := range hits {
		if !seen[c] {
			top = append(top, hit{c: c, n: n})
		}
	}
	sort.Slice(top, func(i, j int) bool { return top[i].n > top[j].n })
	for _, h := range top {
		add(h.c)
		if len(pal) >= 256 {
			break
		}
	}
	return pal
}

func quantizeFrame(src *image.RGBA, pal color.Palette) *image.Paletted {
	dst := image.NewPaletted(src.Bounds(), pal)
	cache := make(map[uint32]uint8)
	for y := 0; y < src.Bounds().Dy(); y++ {
		for x := 0; x < src.Bounds().Dx(); x++ {
			c := src.RGBAAt(x, y)
			key := uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
			idx, ok := cache[key]
			if !ok {
				idx = uint8(pal.Index(c))
				cache[key] = idx
			}
			dst.SetColorIndex(x, y, idx)
		}
	}
	return dst
}
