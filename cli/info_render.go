package cli

import (
	"fmt"
	"image/png"
	"os"

	"pfmtool/hdrcompare"
	"pfmtool/pfm"
	"pfmtool/tonemap"
)

// RunInfo prints header-derived diagnostics and HDR population stats.
func RunInfo(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	im, diag, err := pfm.Decode(f, pfm.DecodeOptions{})
	if err != nil {
		return err
	}
	stats := hdrcompare.Analyze(im)
	mode := "RGB"
	if im.Channels == pfm.Grayscale {
		mode = "grayscale"
	}
	fmt.Printf("file:            %s\n", path)
	fmt.Printf("size:            %dx%d %s\n", im.Width, im.Height, mode)
	fmt.Printf("header scale:    %v (little-endian=%v)\n", diag.HeaderScale, diag.HeaderLittleEndian)
	fmt.Printf("chosen endian:   little=%v flipped=%v (header score %.4f, swapped score %.4f)\n",
		diag.ChosenLittleEndian, diag.EndiannessFlipped, diag.HeaderEndianScore, diag.SwappedEndianScore)
	fmt.Printf("row order:       flipped=%v\n", diag.FlippedVertically)
	fmt.Printf("NaN channels:    %d\n", stats.NaNChannels)
	fmt.Printf("Inf channels:    %d\n", stats.InfChannels)
	fmt.Printf("highlight px:    %d (finite channel > 1, values preserved)\n", stats.HighlightPixels)
	return nil
}

// RunRender decodes a PFM and writes its tone-mapped PNG preview.
func RunRender(in, out string, trustHeader bool) error {
	f, err := os.Open(in)
	if err != nil {
		return err
	}
	defer f.Close()
	im, _, err := pfm.Decode(f, pfm.DecodeOptions{TrustHeader: trustHeader})
	if err != nil {
		return err
	}
	o, err := os.Create(out)
	if err != nil {
		return err
	}
	defer o.Close()
	return png.Encode(o, tonemap.Render(im, tonemap.DefaultOptions()))
}
