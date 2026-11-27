package pfm

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

// DecodeOptions controls how defensive the decoder is.
type DecodeOptions struct {
	// TrustHeader disables endianness and row-order auto detection and uses
	// the scale sign and PFM bottom-up convention literally.
	TrustHeader bool
	// AssumeTopDown, when true and TrustHeader is true, treats file rows as
	// already top-down. It has no effect during auto detection.
	AssumeTopDown bool
}

// Diagnostics explains what the auto detector decided and why.
type Diagnostics struct {
	HeaderLittleEndian bool
	HeaderScale        float32
	// ChosenLittleEndian is the byte order actually used to decode.
	ChosenLittleEndian bool
	EndiannessFlipped  bool
	// FlippedVertically is true when file rows were stored top-down and had
	// to be reversed to reach the canonical top-row-first layout.
	FlippedVertically  bool
	HeaderEndianScore  float64
	SwappedEndianScore float64
}

type header struct {
	channels ColorOrder
	width    int
	height   int
	scale    float32
	little   bool
}

// Decode reads a PFM stream and returns the canonical HDR image.
func Decode(r io.Reader, opts DecodeOptions) (*Image, Diagnostics, error) {
	br := bufio.NewReader(r)
	h, err := readHeader(br)
	if err != nil {
		return nil, Diagnostics{}, err
	}
	raw, err := io.ReadAll(br)
	if err != nil {
		return nil, Diagnostics{}, err
	}
	need := h.width * h.height * int(h.channels) * 4
	if len(raw) < need {
		return nil, Diagnostics{}, fmt.Errorf("pfm: truncated payload: got %d bytes, need %d", len(raw), need)
	}
	raw = raw[:need]

	diag := Diagnostics{
		HeaderLittleEndian: h.little,
		HeaderScale:        h.scale,
	}
	little := h.little
	if !opts.TrustHeader {
		little, diag.HeaderEndianScore, diag.SwappedEndianScore = detectEndianness(raw, h.little)
	}
	diag.ChosenLittleEndian = little
	diag.EndiannessFlipped = little != h.little

	var order binary.ByteOrder = binary.BigEndian
	if little {
		order = binary.LittleEndian
	}
	pix := make([]float32, h.width*h.height*int(h.channels))
	if err := readFloats(raw, order, pix); err != nil {
		return nil, diag, err
	}
	applyScale(pix, h.scale)

	im := &Image{Width: h.width, Height: h.height, Channels: h.channels, Pix: pix}
	if opts.TrustHeader {
		if !opts.AssumeTopDown {
			flipRows(im) // PFM default stores the bottom row first.
		}
	} else {
		diag.FlippedVertically = detectRowOrder(im)
		if diag.FlippedVertically {
			flipRows(im)
		}
	}
	return im, diag, nil
}

func readHeader(br *bufio.Reader) (header, error) {
	magic, err := readToken(br)
	if err != nil {
		return header{}, err
	}
	var h header
	switch string(magic) {
	case "PF":
		h.channels = RGB
	case "Pf":
		h.channels = Grayscale
	default:
		return header{}, fmt.Errorf("pfm: unsupported magic %q", magic)
	}
	wTok, err := readToken(br)
	if err != nil {
		return header{}, err
	}
	hTok, err := readToken(br)
	if err != nil {
		return header{}, err
	}
	sTok, err := readToken(br)
	if err != nil {
		return header{}, err
	}
	if h.width, err = parsePositiveInt(wTok); err != nil {
		return header{}, fmt.Errorf("pfm: width: %w", err)
	}
	if h.height, err = parsePositiveInt(hTok); err != nil {
		return header{}, fmt.Errorf("pfm: height: %w", err)
	}
	scale, err := parseFloat(sTok)
	if err != nil || scale == 0 {
		return header{}, errors.New("pfm: scale must be a non-zero float")
	}
	h.scale = scale
	h.little = math.Signbit(float64(scale))
	if h.scale < 0 {
		h.scale = -h.scale
	}
	return h, nil
}

// readToken returns the next whitespace-delimited ASCII token, skipping
// '#' comments and consuming exactly one whitespace byte after the scale
// token so the remaining reader is positioned at the binary payload.
func readToken(br *bufio.Reader) ([]byte, error) {
	var tok []byte
	for {
		b, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		switch {
		case b == '#':
			if _, err := br.ReadString('\n'); err != nil && !errors.Is(err, io.EOF) {
				return nil, err
			}
		case isSpace(b):
			if len(tok) > 0 {
				return tok, nil
			}
		default:
			tok = append(tok, b)
		}
	}
}

func isSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	}
	return false
}

func readFloats(raw []byte, order binary.ByteOrder, dst []float32) error {
	bits := make([]uint32, len(dst))
	if err := binary.Read(bytes.NewReader(raw), order, bits); err != nil {
		return fmt.Errorf("pfm: payload decode: %w", err)
	}
	for i, u := range bits {
		dst[i] = math.Float32frombits(u)
	}
	return nil
}

func applyScale(pix []float32, scale float32) {
	for i, v := range pix {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			continue // preserve non-finite markers exactly.
		}
		pix[i] = v * scale
	}
}
