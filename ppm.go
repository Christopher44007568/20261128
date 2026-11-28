package shotpack

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
)

type PPM struct {
	Width    int
	Height   int
	MaxValue int
	Pixels   []uint16
}

func NewPPM(width, height, maxValue int, pixels []uint16) (*PPM, error) {
	img := &PPM{Width: width, Height: height, MaxValue: maxValue, Pixels: pixels}
	if err := img.Validate(); err != nil {
		return nil, err
	}
	return img, nil
}

func (p PPM) Validate() error {
	if p.Width <= 0 || p.Height <= 0 {
		return fmt.Errorf("PPM dimensions must be positive, got %dx%d", p.Width, p.Height)
	}
	if p.MaxValue != 255 && p.MaxValue != 65535 {
		return fmt.Errorf("PPM max value must be 255 or 65535, got %d", p.MaxValue)
	}
	maxInt := int(^uint(0) >> 1)
	if p.Height > maxInt/3 || p.Width > maxInt/(p.Height*3) {
		return errors.New("PPM dimensions overflow address space")
	}
	want := p.Width * p.Height * 3
	if len(p.Pixels) != want {
		return fmt.Errorf("PPM pixel count: got %d, want %d", len(p.Pixels), want)
	}
	for i, v := range p.Pixels {
		if int(v) > p.MaxValue {
			return fmt.Errorf("PPM sample %d exceeds max value %d", i, p.MaxValue)
		}
	}
	return nil
}

func WritePPM(w io.Writer, p PPM) error {
	if err := p.Validate(); err != nil {
		return err
	}
	bw := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(bw, "P6\n%d %d\n%d\n", p.Width, p.Height, p.MaxValue); err != nil {
		return err
	}
	if p.MaxValue < 256 {
		raw := make([]byte, len(p.Pixels))
		for i, v := range p.Pixels {
			raw[i] = byte(v)
		}
		if _, err := bw.Write(raw); err != nil {
			return err
		}
	} else {
		raw := make([]byte, len(p.Pixels)*2)
		for i, v := range p.Pixels {
			raw[i*2] = byte(v >> 8)
			raw[i*2+1] = byte(v)
		}
		if _, err := bw.Write(raw); err != nil {
			return err
		}
	}
	return bw.Flush()
}

func ParsePPM(data []byte) (*PPM, error) {
	pos := 0
	magic, err := readToken(data, &pos)
	if err != nil {
		return nil, fmt.Errorf("PPM magic: %w", err)
	}
	if magic != "P6" {
		return nil, fmt.Errorf("unsupported PPM magic %q (want P6)", magic)
	}
	width, err := readPositiveInt(data, &pos, "width")
	if err != nil {
		return nil, err
	}
	height, err := readPositiveInt(data, &pos, "height")
	if err != nil {
		return nil, err
	}
	maxValue, err := readPositiveInt(data, &pos, "max value")
	if err != nil {
		return nil, err
	}
	if maxValue != 255 && maxValue != 65535 {
		return nil, fmt.Errorf("unsupported PPM max value %d (want 255 or 65535)", maxValue)
	}
	if err := consumeRasterSeparator(data, &pos); err != nil {
		return nil, err
	}

	if width > int(^uint(0)>>1)/3 || height > int(^uint(0)>>1)/(width*3) {
		return nil, errors.New("PPM dimensions overflow address space")
	}
	count := width * height * 3
	bytesPerSample := 1
	if maxValue > 255 {
		bytesPerSample = 2
	}
	if count > int(^uint(0)>>1)/bytesPerSample {
		return nil, errors.New("PPM raster size overflows address space")
	}
	need := count * bytesPerSample
	if len(data)-pos < need {
		return nil, fmt.Errorf("truncated PPM raster: got %d bytes, want %d", len(data)-pos, need)
	}
	if len(data)-pos > need {
		return nil, fmt.Errorf("trailing data after PPM raster: %d extra bytes", len(data)-pos-need)
	}

	pixels := make([]uint16, count)
	if bytesPerSample == 1 {
		for i := range pixels {
			pixels[i] = uint16(data[pos+i])
		}
	} else {
		for i := range pixels {
			pixels[i] = uint16(data[pos+i*2])<<8 | uint16(data[pos+i*2+1])
		}
	}
	return &PPM{Width: width, Height: height, MaxValue: maxValue, Pixels: pixels}, nil
}

func ReadPPM(r io.Reader) (*PPM, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParsePPM(data)
}

func MarshalPPM(p PPM) ([]byte, error) {
	var buf bytes.Buffer
	if err := WritePPM(&buf, p); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readToken(data []byte, pos *int) (string, error) {
	for *pos < len(data) {
		switch data[*pos] {
		case ' ', '\t', '\r', '\n':
			*pos++
		case '#':
			for *pos < len(data) && data[*pos] != '\n' {
				*pos++
			}
		default:
			start := *pos
			for *pos < len(data) && !isSeparator(data[*pos]) {
				*pos++
			}
			return string(data[start:*pos]), nil
		}
	}
	return "", io.ErrUnexpectedEOF
}

func readPositiveInt(data []byte, pos *int, field string) (int, error) {
	token, err := readToken(data, pos)
	if err != nil {
		return 0, fmt.Errorf("PPM %s: %w", field, err)
	}
	value, err := strconv.Atoi(token)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("invalid PPM %s %q", field, token)
	}
	return value, nil
}

func consumeRasterSeparator(data []byte, pos *int) error {
	if *pos >= len(data) || !isSeparator(data[*pos]) {
		return errors.New("PPM header is missing raster separator")
	}
	if data[*pos] == '\r' && *pos+1 < len(data) && data[*pos+1] == '\n' {
		*pos += 2
		return nil
	}
	*pos++
	return nil
}

func isSeparator(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}
