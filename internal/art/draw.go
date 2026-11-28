package art

import (
	"image"
	"image/color"
)

func FillRect(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func BlendRect(img *image.RGBA, r image.Rectangle, c color.RGBA, alpha float64) {
	r = r.Intersect(img.Bounds())
	a := alpha
	if a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			d := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(d.R)*(1-a) + float64(c.R)*a),
				G: uint8(float64(d.G)*(1-a) + float64(c.G)*a),
				B: uint8(float64(d.B)*(1-a) + float64(c.B)*a),
				A: 255,
			})
		}
	}
}

func Border(img *image.RGBA, r image.Rectangle, c color.RGBA, thickness int) {
	FillRect(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+thickness), c)
	FillRect(img, image.Rect(r.Min.X, r.Max.Y-thickness, r.Max.X, r.Max.Y), c)
	FillRect(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+thickness, r.Max.Y), c)
	FillRect(img, image.Rect(r.Max.X-thickness, r.Min.Y, r.Max.X, r.Max.Y), c)
}

func Blit(dst *image.RGBA, src *image.RGBA, x, y int) {
	for sy := 0; sy < src.Bounds().Dy(); sy++ {
		for sx := 0; sx < src.Bounds().Dx(); sx++ {
			dst.SetRGBA(x+sx, y+sy, src.RGBAAt(sx, sy))
		}
	}
}

func Caption(img *image.RGBA, x, y int, lines []string, scale int) {
	maxW := 0
	for _, line := range lines {
		maxW = max(maxW, TextWidth(line, scale))
	}
	h := len(lines)*TextHeight(scale) + (len(lines)-1)*scale*2
	BlendRect(img, image.Rect(x-8, y-6, x+maxW+8, y+h+6), color.RGBA{3, 6, 10, 255}, .72)
	for i, line := range lines {
		DrawTextShadow(img, x, y+i*(TextHeight(scale)+2*scale), line, scale, color.RGBA{238, 242, 248, 255})
	}
}
