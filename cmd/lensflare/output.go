package main

import (
	"encoding/csv"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"

	"lensflare/internal/render"
)

func writeCSV(path string, metrics []render.LightSample) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()
	if err := w.Write([]string{"frame", "screen_x", "screen_y", "on_screen", "intensity", "visibility"}); err != nil {
		return err
	}
	for i, m := range metrics {
		row := []string{
			strconv.Itoa(i),
			fmt.Sprintf("%.2f", m.X),
			fmt.Sprintf("%.2f", m.Y),
			strconv.FormatBool(m.OnScreen),
			fmt.Sprintf("%.4f", m.Intensity),
			fmt.Sprintf("%.4f", m.Visibility),
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return w.Error()
}

// writeContactSheet arranges all frames into one PNG so the occlusion fade is
// easy to inspect without opening each frame.
func writeContactSheet(frameDir, outPath string, frames, fw, fh int) error {
	cols := 6
	rows := (frames + cols - 1) / cols
	tw, th := fw/2, fh/2
	sheet := image.NewRGBA(image.Rect(0, 0, cols*tw, rows*th))

	for i := 0; i < frames; i++ {
		path := filepath.Join(frameDir, fmt.Sprintf("frame_%03d.png", i))
		in, err := openPNG(path)
		if err != nil {
			return err
		}
		dx := (i % cols) * tw
		dy := (i / cols) * th
		nearestDownscale(sheet, in, dx, dy, tw, th)
	}

	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()
	return png.Encode(out, sheet)
}

func openPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

// nearestDownscale copies in into the sheet at (ox,oy) using nearest-neighbor
// sampling, avoiding any third-party imaging dependency.
func nearestDownscale(dst *image.RGBA, in image.Image, ox, oy, tw, th int) {
	b := in.Bounds()
	for y := 0; y < th; y++ {
		sy := b.Min.Y + y*b.Dy()/th
		for x := 0; x < tw; x++ {
			sx := b.Min.X + x*b.Dx()/tw
			r, g, bl, a := in.At(sx, sy).RGBA()
			o := dst.PixOffset(ox+x, oy+y)
			_ = a
			dst.Pix[o+0] = uint8(r >> 8)
			dst.Pix[o+1] = uint8(g >> 8)
			dst.Pix[o+2] = uint8(bl >> 8)
			dst.Pix[o+3] = 255
		}
	}
}
