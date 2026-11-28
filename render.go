package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

var (
	panelBG   = color.RGBA{31, 31, 35, 255}
	headerFG  = color.RGBA{232, 228, 213, 255}
	headerDim = color.RGBA{162, 159, 148, 255}
)

func textureView() ShadowView {
	return ShadowView{Center: Vec2{128, 128}, Scale: textureScale, Wind: WindState{Squash: 1}}
}

func shadowView() ShadowView {
	return ShadowView{Center: Vec2{160, 158}, Scale: shadowScale, Wind: WindState{Squash: 1}}
}

func viewWithWind(center Vec2, scale float64, frame, frames int) ShadowView {
	v := ShadowView{Center: center, Scale: scale}
	if frames > 0 {
		v.Wind = windAt(frame, frames)
	}
	return v
}

func renderLeafRGBA(w, h int, view ShadowView, samples int) (*image.RGBA, []float64) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	alphaField := make([]float64, w*h)
	pattern := gridPattern(samples)
	invN := 1 / float64(len(pattern))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var sr, sg, sb, sa float64
			for _, p := range pattern {
				q := view.inverse(float64(x)+p.X, float64(y)+p.Y)
				s := sampleLeaf(q.X, q.Y)
				r, g, b := leafColor(s)
				weight := s.Alpha
				sr += r * weight
				sg += g * weight
				sb += b * weight
				sa += weight
			}
			a := sa * invN
			alphaField[y*w+x] = a
			c := color.RGBA{A: uint8(clamp(a*255, 0, 255))}
			if sa > 1e-9 {
				c.R = uint8(clamp(sr/sa*255, 0, 255))
				c.G = uint8(clamp(sg/sa*255, 0, 255))
				c.B = uint8(clamp(sb/sa*255, 0, 255))
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img, alphaField
}

func checkerboard(w, h, cell int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{245, 245, 245, 255}
			if ((x/cell)+(y/cell))%2 == 1 {
				c = color.RGBA{229, 229, 229, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func solidImage(w, h int, bg color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)
	return img
}

func compositeRGB(fg *image.RGBA, bg *image.RGBA) *image.RGBA {
	img := image.NewRGBA(bg.Rect)
	copy(img.Pix, bg.Pix)
	for y := 0; y < bg.Bounds().Dy(); y++ {
		for x := 0; x < bg.Bounds().Dx(); x++ {
			c := fg.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			a := float64(c.A) / 255
			d := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(c.R)*a + float64(d.R)*(1-a)),
				G: uint8(float64(c.G)*a + float64(d.G)*(1-a)),
				B: uint8(float64(c.B)*a + float64(d.B)*(1-a)),
				A: 255,
			})
		}
	}
	return img
}

func alphaImage(alpha []float64, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, a := range alpha {
		v := uint8(clamp(a*255, 0, 255))
		img.SetRGBA(i%w, i/w, color.RGBA{v, v, v, 255})
	}
	return img
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

type Panel struct {
	Title string
	Image *image.RGBA
}

func composePanels(panels []Panel, panelW, panelH, headerH, gap, margin int) *image.RGBA {
	width := margin*2 + len(panels)*panelW + (len(panels)-1)*gap
	height := margin*2 + headerH + panelH
	img := solidImage(width, height, panelBG)
	for i, p := range panels {
		x := margin + i*(panelW+gap)
		draw.Draw(img, image.Rect(x, margin, x+panelW, margin+headerH),
			&image.Uniform{C: color.RGBA{24, 24, 27, 255}}, image.Point{}, draw.Src)
		txt := p.Title
		if textWidth(txt, 1) > panelW-16 {
			txt = txt[:max(1, (panelW-16)/6)]
		}
		drawText(img, x+7, margin+(headerH-7)/2, 1, txt, headerFG)
		if p.Image != nil {
			src := p.Image
			if src.Bounds().Dx() != panelW || src.Bounds().Dy() != panelH {
				src = resizeBilinear(src, panelW, panelH)
			}
			draw.Draw(img, image.Rect(x, margin+headerH, x+panelW, margin+headerH+panelH),
				src, image.Point{}, draw.Src)
		}
	}
	return img
}

func resizeBilinear(src *image.RGBA, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < h; y++ {
		sy := (float64(y)+0.5)*float64(sh)/float64(h) - 0.5
		y0 := int(math.Floor(sy))
		fy := sy - float64(y0)
		y0 = max(0, min(sh-1, y0))
		y1 := min(sh-1, y0+1)
		for x := 0; x < w; x++ {
			sx := (float64(x)+0.5)*float64(sw)/float64(w) - 0.5
			x0 := int(math.Floor(sx))
			fx := sx - float64(x0)
			x0 = max(0, min(sw-1, x0))
			x1 := min(sw-1, x0+1)
			c00 := src.RGBAAt(x0, y0)
			c10 := src.RGBAAt(x1, y0)
			c01 := src.RGBAAt(x0, y1)
			c11 := src.RGBAAt(x1, y1)
			lerp := func(a, b, t float64) float64 {
				return clamp(a*(1-t)+b*t, 0, 255)
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(lerp(lerp(float64(c00.R), float64(c10.R), fx), lerp(float64(c01.R), float64(c11.R), fx), fy)),
				G: uint8(lerp(lerp(float64(c00.G), float64(c10.G), fx), lerp(float64(c01.G), float64(c11.G), fx), fy)),
				B: uint8(lerp(lerp(float64(c00.B), float64(c10.B), fx), lerp(float64(c01.B), float64(c11.B), fx), fy)),
				A: 255,
			})
		}
	}
	return dst
}

func cropImage(src *image.RGBA, r image.Rectangle) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), src, r.Min, draw.Src)
	return out
}
