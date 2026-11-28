package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// FloatImage stores raw float32 bit patterns so that NaN payloads and
// every finite value survive a write/read round trip bit-exactly.
// Pixels are row-major, top row first, channels interleaved.
type FloatImage struct {
	Width  int
	Height int
	Color  bool
	Pix    []uint32
}

func NewFloatImage(w, h int, color bool) *FloatImage {
	ch := 1
	if color {
		ch = 3
	}
	return &FloatImage{Width: w, Height: h, Color: color, Pix: make([]uint32, w*h*ch)}
}

func (im *FloatImage) Channels() int {
	if im.Color {
		return 3
	}
	return 1
}

func (im *FloatImage) Bits(x, y, c int) uint32 {
	return im.Pix[(y*im.Width+x)*im.Channels()+c]
}

func (im *FloatImage) SetBits(x, y, c int, b uint32) {
	im.Pix[(y*im.Width+x)*im.Channels()+c] = b
}

func (im *FloatImage) Clone() *FloatImage {
	out := &FloatImage{Width: im.Width, Height: im.Height, Color: im.Color, Pix: make([]uint32, len(im.Pix))}
	copy(out.Pix, im.Pix)
	return out
}

// readToken scans one whitespace-delimited token, skipping '#' comments.
func readToken(r *bufio.Reader) (string, error) {
	var sb strings.Builder
	for {
		c, err := r.ReadByte()
		if err != nil {
			if err == io.EOF && sb.Len() > 0 {
				return sb.String(), nil
			}
			return "", err
		}
		if c == '#' {
			for {
				d, err := r.ReadByte()
				if err != nil || d == '\n' {
					break
				}
			}
			if sb.Len() > 0 {
				return sb.String(), nil
			}
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			if sb.Len() > 0 {
				return sb.String(), nil
			}
			continue
		}
		sb.WriteByte(c)
	}
}

// ReadPFM parses a PFM file. Rows are stored bottom-up in the file and
// are flipped into top-down order here.
func ReadPFM(path string) (*FloatImage, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)

	magic, err := readToken(r)
	if err != nil {
		return nil, fmt.Errorf("pfm: reading magic: %w", err)
	}
	var color bool
	switch magic {
	case "PF":
		color = true
	case "Pf":
		color = false
	default:
		return nil, fmt.Errorf("pfm: bad magic %q", magic)
	}

	tok, err := readToken(r)
	if err != nil {
		return nil, fmt.Errorf("pfm: reading width: %w", err)
	}
	w, err := strconv.Atoi(tok)
	if err != nil || w <= 0 {
		return nil, fmt.Errorf("pfm: bad width %q", tok)
	}
	tok, err = readToken(r)
	if err != nil {
		return nil, fmt.Errorf("pfm: reading height: %w", err)
	}
	h, err := strconv.Atoi(tok)
	if err != nil || h <= 0 {
		return nil, fmt.Errorf("pfm: bad height %q", tok)
	}
	tok, err = readToken(r)
	if err != nil {
		return nil, fmt.Errorf("pfm: reading scale: %w", err)
	}
	scale, err := strconv.ParseFloat(tok, 64)
	if err != nil || scale == 0 {
		return nil, fmt.Errorf("pfm: bad scale %q", tok)
	}
	var order binary.ByteOrder = binary.BigEndian
	if scale < 0 {
		order = binary.LittleEndian
	}

	img := NewFloatImage(w, h, color)
	ch := img.Channels()
	var buf [4]byte
	for y := h - 1; y >= 0; y-- {
		row := img.Pix[y*w*ch : (y+1)*w*ch]
		for i := range row {
			if _, err := io.ReadFull(r, buf[:]); err != nil {
				return nil, fmt.Errorf("pfm: truncated pixel data: %w", err)
			}
			row[i] = order.Uint32(buf[:])
		}
	}
	return img, nil
}

// WritePFM writes little-endian PFM (negative scale). Bit patterns are
// emitted verbatim, so finite pixels round-trip bit-exactly.
func WritePFM(path string, img *FloatImage) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)

	magic := "Pf"
	if img.Color {
		magic = "PF"
	}
	if _, err := fmt.Fprintf(w, "%s\n%d %d\n-1.0\n", magic, img.Width, img.Height); err != nil {
		return err
	}
	ch := img.Channels()
	var buf [4]byte
	for y := img.Height - 1; y >= 0; y-- {
		row := img.Pix[y*img.Width*ch : (y+1)*img.Width*ch]
		for _, bits := range row {
			binary.LittleEndian.PutUint32(buf[:], bits)
			if _, err := w.Write(buf[:]); err != nil {
				return err
			}
		}
	}
	return w.Flush()
}
