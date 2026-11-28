package imagediff

import (
	"image"
	"image/draw"
	"image/png"
	"os"
)

// LoadPNG decodes any image file into a fully opaque NRGBA buffer (screenshots
// are assumed opaque; alpha is ignored after compositing on black).
func LoadPNG(path string) (*image.NRGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return AsNRGBA(img), nil
}

// AsNRGBA copies an arbitrary image into a tightly packed NRGBA image.
func AsNRGBA(img image.Image) *image.NRGBA {
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}

// SavePNG encodes an NRGBA image to path.
func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// pixel returns the RGB triple of an NRGBA image at (x,y).
func pixel(img *image.NRGBA, x, y int) (r, g, b uint8) {
	i := img.PixOffset(x, y)
	return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
}

// luma computes Rec. 601 luminance 0..255.
func luma(r, g, b uint8) float64 {
	return 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
}

// LumaImage renders the luminance plane of an NRGBA image.
func LumaImage(img *image.NRGBA) *image.NRGBA {
	b := img.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl := pixel(img, x, y)
			v := clamp8(luma(r, g, bl))
			j := out.PixOffset(x, y)
			out.Pix[j], out.Pix[j+1], out.Pix[j+2], out.Pix[j+3] = v, v, v, 255
		}
	}
	return out
}

func clamp8(v float64) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 255:
		return 255
	default:
		return uint8(v + 0.5)
	}
}

// DownsampleArea halves resolution with a 2x2 box filter. Odd dimensions use
// a clamped 1-wide/1-tall strip for the last row or column.
func DownsampleArea(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	nw, nh := (b.Dx()+1)/2, (b.Dy()+1)/2
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		sy0, sy1 := y*2, min(y*2+2, b.Dy())
		for x := 0; x < nw; x++ {
			sx0, sx1 := x*2, min(x*2+2, b.Dx())
			var sr, sg, sb, n float64
			for yy := sy0; yy < sy1; yy++ {
				for xx := sx0; xx < sx1; xx++ {
					r, g, bl := pixel(src, b.Min.X+xx, b.Min.Y+yy)
					sr += float64(r)
					sg += float64(g)
					sb += float64(bl)
					n++
				}
			}
			j := dst.PixOffset(x, y)
			dst.Pix[j] = clamp8(sr / n)
			dst.Pix[j+1] = clamp8(sg / n)
			dst.Pix[j+2] = clamp8(sb / n)
			dst.Pix[j+3] = 255
		}
	}
	return dst
}

// Sobel computes gradient magnitude (0..~1442 clamped later) and a boolean
// edge map thresholded by edgeThreshold on the magnitude.
func Sobel(img *image.NRGBA, edgeThreshold float64) (mag []float64, edge []bool) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	lum := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b := pixel(img, x, y)
			lum[y*w+x] = luma(r, g, b)
		}
	}
	mag = make([]float64, w*h)
	edge = make([]bool, w*h)
	at := func(x, y int) float64 {
		if x < 0 {
			x = 0
		} else if x >= w {
			x = w - 1
		}
		if y < 0 {
			y = 0
		} else if y >= h {
			y = h - 1
		}
		return lum[y*w+x]
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			gx := -at(x-1, y-1) + at(x+1, y-1) -
				2*at(x-1, y) + 2*at(x+1, y) -
				at(x-1, y+1) + at(x+1, y+1)
			gy := -at(x-1, y-1) - 2*at(x, y-1) - at(x+1, y-1) +
				at(x-1, y+1) + 2*at(x, y+1) + at(x+1, y+1)
			m := absf(gx)*0.7071 + absf(gy)*0.7071
			idx := y*w + x
			mag[idx] = m
			edge[idx] = m >= edgeThreshold
		}
	}
	return mag, edge
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
