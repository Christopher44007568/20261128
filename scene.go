package main

import (
	"image"
	"image/color"
	"math"
)

const (
	sceneW = 960
	sceneH = 540
)

// shadowRect is the dark region used for the magnified shadow render.
var shadowRect = image.Rect(40, 380, 320, 500)

// makeScene builds the synthetic test frame. highlightX moves the
// specular blob horizontally so dynamic-highlight sequences can be
// rendered by varying it per frame.
func makeScene(highlightX float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, sceneW, sceneH))

	top := [3]float64{16, 20, 32}
	bot := [3]float64{58, 66, 92}
	for y := 0; y < sceneH; y++ {
		t := float64(y) / float64(sceneH-1)
		r := top[0] + (bot[0]-top[0])*t
		g := top[1] + (bot[1]-top[1])*t
		b := top[2] + (bot[2]-top[2])*t
		for x := 0; x < sceneW; x++ {
			setNorm(img, x, y, r/255, g/255, b/255)
		}
	}

	// Shadow zone: four very dark blocks with slightly different levels.
	for i := 0; i < 4; i++ {
		lum := 0.015 + 0.02*float64(i)
		fillRectNorm(img, 40+i*70, 380, 56, 120, lum, lum*0.9, lum*1.2)
	}

	// Luminance ramp strip, bottom right.
	rx, ry, rw, rh := 360, 400, 560, 60
	for y := ry; y < ry+rh; y++ {
		for x := rx; x < rx+rw; x++ {
			l := float64(x-rx) / float64(rw-1)
			setNorm(img, x, y, l, l, l)
		}
	}

	// Moving warm highlight (additive radial blob).
	cy, rad := 170.0, 150.0
	for y := 0; y < sceneH; y++ {
		for x := 0; x < sceneW; x++ {
			d := math.Hypot(float64(x)-highlightX, float64(y)-cy) / rad
			if d < 1 {
				a := math.Pow(1-d, 2.2)
				addNorm(img, x, y, 0.95*a, 0.85*a, 0.6*a)
			}
		}
	}

	drawText(img, 40, 36, 4, "FILM GRAIN", color.RGBA{235, 238, 245, 255})
	drawText(img, 42, 84, 2, "LUMA MODULATED + TEMPORAL SEED", color.RGBA{170, 180, 200, 255})
	drawText(img, 42, 108, 2, "READABILITY 0123456789", color.RGBA{200, 205, 215, 255})
	drawText(img, 360, 380, 1, "LUMA RAMP", color.RGBA{140, 146, 160, 255})
	drawText(img, 40, 356, 1, "SHADOW ZONE", color.RGBA{90, 96, 112, 255})
	return img
}

func setNorm(img *image.RGBA, x, y int, r, g, b float64) {
	i := img.PixOffset(x, y)
	img.Pix[i+0] = uint8(clamp01(r)*255 + 0.5)
	img.Pix[i+1] = uint8(clamp01(g)*255 + 0.5)
	img.Pix[i+2] = uint8(clamp01(b)*255 + 0.5)
	img.Pix[i+3] = 255
}

func addNorm(img *image.RGBA, x, y int, r, g, b float64) {
	i := img.PixOffset(x, y)
	img.Pix[i+0] = uint8(clamp01(float64(img.Pix[i+0])/255+r)*255 + 0.5)
	img.Pix[i+1] = uint8(clamp01(float64(img.Pix[i+1])/255+g)*255 + 0.5)
	img.Pix[i+2] = uint8(clamp01(float64(img.Pix[i+2])/255+b)*255 + 0.5)
}

func fillRectNorm(img *image.RGBA, x, y, w, h int, r, g, b float64) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			setNorm(img, xx, yy, r, g, b)
		}
	}
}

// cropImg copies a rectangle out of src into a fresh zero-origin image.
func cropImg(src *image.RGBA, r image.Rectangle) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			i := src.PixOffset(r.Min.X+x, r.Min.Y+y)
			j := dst.PixOffset(x, y)
			copy(dst.Pix[j:j+4], src.Pix[i:i+4])
		}
	}
	return dst
}

// scaleNearest magnifies an image by an integer factor (nearest neighbor)
// so per-pixel grain structure stays visible in the zoomed render.
func scaleNearest(src *image.RGBA, factor int) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx()*factor, b.Dy()*factor))
	for y := 0; y < b.Dy()*factor; y++ {
		for x := 0; x < b.Dx()*factor; x++ {
			i := src.PixOffset(b.Min.X+x/factor, b.Min.Y+y/factor)
			j := dst.PixOffset(x, y)
			copy(dst.Pix[j:j+4], src.Pix[i:i+4])
		}
	}
	return dst
}
