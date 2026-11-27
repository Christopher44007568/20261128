package pfm

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// EncodeOptions controls on-disk layout. The zero value writes a conventional
// little-endian, bottom-up PFM. Fault-injection flags let tests emulate the
// two malformed inputs this project must recover from.
type EncodeOptions struct {
	// LittleEndian selects byte order. Standard PFM uses little-endian.
	LittleEndian bool
	// TopDown writes row 0 (visual top) first. Standard PFM stores the
	// bottom row first, so leaving this false reverses rows on write.
	TopDown bool
	// Scale is the PFM scale factor; its sign also encodes byte order.
	// Zero defaults to 1.
	Scale float32
	// HeaderEndianMismatch keeps the little-endian header (negative scale)
	// but writes each float with reversed bytes, emulating a producer that
	// swapped endianness without updating the header.
	HeaderEndianMismatch bool
}

// Encode writes the image as PFM. Non-finite values (NaN/Inf) and highlights
// above 1 are bit-preserved rather than clipped.
func Encode(w io.Writer, im *Image, opts EncodeOptions) error {
	if im == nil || im.Width <= 0 || im.Height <= 0 {
		return fmt.Errorf("pfm: invalid image")
	}
	expected := im.Width * im.Height * int(im.Channels)
	if len(im.Pix) != expected {
		return fmt.Errorf("pfm: pixel buffer length %d, want %d", len(im.Pix), expected)
	}
	scale := opts.Scale
	if scale == 0 {
		scale = 1
	}
	if math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) || scale < 0 {
		return fmt.Errorf("pfm: scale must be positive and finite, got %v", scale)
	}

	magic := "PF"
	if im.Channels == Grayscale {
		magic = "Pf"
	}
	signed := scale
	if opts.LittleEndian || opts.HeaderEndianMismatch {
		signed = -scale
	}
	header := fmt.Sprintf("%s\n%d %d\n%g\n", magic, im.Width, im.Height, signed)
	bw := bufio.NewWriter(w)
	if _, err := io.WriteString(bw, header); err != nil {
		return err
	}

	order := byteOrderForWrite(opts)
	rowLen := im.Width * int(im.Channels)
	buf := new(bytes.Buffer)
	for row := 0; row < im.Height; row++ {
		// Canonical Pix is top-row-first; conventional PFM is bottom-up.
		srcRow := row
		if !opts.TopDown {
			srcRow = im.Height - 1 - row
		}
		base := srcRow * rowLen
		for _, v := range im.Pix[base : base+rowLen] {
			if err := binary.Write(buf, order, math.Float32bits(v)); err != nil {
				return err
			}
		}
	}
	if _, err := bw.Write(buf.Bytes()); err != nil {
		return err
	}
	return bw.Flush()
}

func byteOrderForWrite(opts EncodeOptions) binary.ByteOrder {
	// A header/payload mismatch claims little-endian in the header while the
	// bytes themselves are big-endian.
	if opts.HeaderEndianMismatch {
		return binary.BigEndian
	}
	if opts.LittleEndian {
		return binary.LittleEndian
	}
	return binary.BigEndian
}
