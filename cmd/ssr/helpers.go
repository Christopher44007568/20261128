package main

import (
	"image"
	"os"
	"path/filepath"

	"ssrgo/internal/ssr"
)

func annotateComposite(f *ssr.Frame) *image.RGBA {
	img := ssr.CompositeView(f, true)
	ssr.AnnotateComposite(img, f)
	return img
}

func annotateMaskImage(img *image.RGBA) *image.RGBA {
	ssr.AnnotateMask(img)
	return img
}

func annotateConfImage(img *image.RGBA) *image.RGBA {
	ssr.AnnotateConfidence(img)
	return img
}

func annotateReflection(img *image.RGBA) *image.RGBA {
	ssr.DrawText(img, 12, 12, 2, "SSR REFLECTION BUFFER", ssr.White())
	return img
}

func annotateEnvOnly(img *image.RGBA) *image.RGBA {
	ssr.DrawText(img, 12, 12, 2, "ENV REFLECTION ONLY (SSR OFF)", ssr.White())
	return img
}

// compareStack stacks SSR-on over SSR-off with labels and a divider.
func compareStrip(on, off *ssr.Frame) *image.RGBA {
	w, h := on.W, on.H
	gap := 44
	out := image.NewRGBA(image.Rect(0, 0, w, h*2+gap))
	drawAt(out, ssr.CompositeView(on, true), 0, 0)
	drawAt(out, ssr.ImageFromBuffer(off.EnvOnly, w, h), 0, h+gap)
	ssr.FillBand(out, 0, h, w, gap)
	ssr.DrawText(out, 12, 8, 2, "SSR ON: SCREEN SPACE + ENV FALLBACK", ssr.White())
	ssr.DrawText(out, 12, h+12, 2, "SSR OFF: ENVIRONMENT REFLECTION ONLY", ssr.DarkText())
	return out
}

func drawAt(dst *image.RGBA, src image.Image, ox, oy int) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.Set(ox+x, oy+y, src.At(x, y))
		}
	}
}

func fmtFrame(f *ssr.Frame, k int) *image.RGBA {
	img := ssr.CompositeView(f, true)
	ssr.DrawText(img, 12, 10, 2, "FRAME "+pad(k)+"  SSR RANGE OVERLAY", ssr.White())
	return img
}

// downscale halves a frame for the animated GIF to keep it compact.
func downscale(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx()/2, b.Dy()/2
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, src.At(x*2, y*2))
		}
	}
	return dst
}

func writeViewer(out string) {
	html := viewerHTML
	path := filepath.Join(out, "index.html")
	if err := os.WriteFile(path, []byte(html), 0o644); err != nil {
		panic(err)
	}
}

func writeREADME(out string) {
	md := readmeMarkdown
	if err := os.WriteFile(filepath.Join(out, "README.md"), []byte(md), 0o644); err != nil {
		panic(err)
	}
}
