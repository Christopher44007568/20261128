package ply

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

const maxListItems = 10_000_000

type number struct {
	typ DataType
	i   int64
	u   uint64
	f   float64
}

func (n number) asFloat() float64 {
	if n.typ.IsInteger() {
		if n.typ.IsSigned() {
			return float64(n.i)
		}
		return float64(n.u)
	}
	return n.f
}

func (n number) asCount() (uint64, error) {
	if !n.typ.IsInteger() {
		return 0, errors.New("list count is not an integer")
	}
	var count uint64
	if n.typ.IsSigned() {
		if n.i < 0 {
			return 0, fmt.Errorf("negative list count %d", n.i)
		}
		count = uint64(n.i)
	} else {
		count = n.u
	}
	if count > maxListItems {
		return 0, fmt.Errorf("list count %d exceeds safety limit %d", count, maxListItems)
	}
	return count, nil
}

type roleSlot struct {
	role Role
}

type decoder struct {
	h             Header
	br            *bufio.Reader
	scanner       *bufio.Scanner
	order         binary.ByteOrder
	roles         []roleSlot
	mapping       Mapping
	hasColor      bool
	hasNormal     bool
	hasConfidence bool
}

// ReadFile parses a complete PLY file. No partial Cloud is returned on error.
func ReadFile(path string) (*Cloud, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open PLY: %w", err)
	}
	defer f.Close()
	return decode(f, path)
}

// Decode parses a complete PLY stream. No partial Cloud is returned on error.
func Decode(r io.Reader) (*Cloud, error) {
	return decode(r, "<reader>")
}

func decode(r io.Reader, source string) (*Cloud, error) {
	br := bufio.NewReaderSize(r, 64*1024)
	h, err := readHeader(br)
	if err != nil {
		return nil, err
	}
	mapping, err := buildMapping(h, source)
	if err != nil {
		return nil, err
	}

	d := &decoder{h: h, br: br, mapping: mapping}
	d.hasColor = hasRole(mapping, RoleRed) && hasRole(mapping, RoleGreen) && hasRole(mapping, RoleBlue)
	d.hasNormal = hasRole(mapping, RoleNormalX) && hasRole(mapping, RoleNormalY) && hasRole(mapping, RoleNormalZ)
	d.hasConfidence = hasRole(mapping, RoleConfidence)
	switch h.Format {
	case FormatASCII:
		d.scanner = bufio.NewScanner(br)
		d.scanner.Split(bufio.ScanWords)
		d.scanner.Buffer(make([]byte, 64*1024), 64<<20)
	case FormatBinaryLittleEndian:
		d.order = binary.LittleEndian
	case FormatBinaryBigEndian:
		d.order = binary.BigEndian
	}

	cloud := &Cloud{Header: h, Mapping: mapping}
	for _, elem := range h.Elements {
		d.roles = nil
		if strings.EqualFold(elem.Name, "vertex") {
			d.roles = make([]roleSlot, len(elem.Properties))
			for roleName, ref := range mapping.Roles {
				d.roles[ref.Index] = roleSlot{role: Role(roleName)}
			}
		}
		if err := d.readElement(elem, cloud); err != nil {
			return nil, err
		}
	}

	if err := d.finish(); err != nil {
		return nil, err
	}
	return cloud, nil
}

func (d *decoder) readElement(elem Element, cloud *Cloud) error {
	isVertex := strings.EqualFold(elem.Name, "vertex")
	if isVertex {
		capacity := elem.Count
		if capacity > 1_000_000 {
			capacity = 1_000_000
		}
		cloud.Vertices = make([]Vertex, 0, capacity)
	}

	for row := 0; row < elem.Count; row++ {
		vertex := Vertex{Confidence: 1}
		for propIndex, prop := range elem.Properties {
			if prop.IsList {
				if err := d.skipList(elem.Name, row, prop); err != nil {
					return err
				}
				continue
			}
			value, err := d.readNumber(prop.Type)
			if err != nil {
				return d.contextError(elem.Name, row, prop.Name, err)
			}
			if isVertex {
				setRoleValue(&vertex, d.roles[propIndex], value)
			}
		}
		if isVertex {
			vertex.HasColor = d.hasColor
			vertex.HasNormal = d.hasNormal
			vertex.HasConfidence = d.hasConfidence
			cloud.Vertices = append(cloud.Vertices, vertex)
		}
	}
	return nil
}

func (d *decoder) skipList(element string, row int, prop Property) error {
	countValue, err := d.readNumber(prop.CountType)
	if err != nil {
		return d.contextError(element, row, prop.Name, err)
	}
	count, err := countValue.asCount()
	if err != nil {
		return fmt.Errorf("element %s row %d property %s: %w", element, row, prop.Name, err)
	}
	for item := uint64(0); item < count; item++ {
		if _, err := d.readNumber(prop.Type); err != nil {
			return d.contextError(element, row, prop.Name,
				fmt.Errorf("list item %d: %w", item, err))
		}
	}
	return nil
}

func (d *decoder) contextError(element string, row int, property string, err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("truncated PLY data in element %s row %d property %s: %w",
			element, row, property, io.ErrUnexpectedEOF)
	}
	return fmt.Errorf("element %s row %d property %s: %w", element, row, property, err)
}

func (d *decoder) finish() error {
	if d.h.Format == FormatASCII {
		if d.scanner.Scan() {
			return fmt.Errorf("unexpected trailing token %q after declared elements", d.scanner.Text())
		}
		if err := d.scanner.Err(); err != nil {
			return fmt.Errorf("read PLY data: %w", err)
		}
		return nil
	}
	for {
		b, err := d.br.ReadByte()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read PLY trailing data: %w", err)
		}
		switch b {
		case ' ', '\t', '\r', '\n':
			continue
		default:
			return fmt.Errorf("unexpected trailing byte 0x%02x after declared elements", b)
		}
	}
}

func (d *decoder) readNumber(t DataType) (number, error) {
	if d.h.Format == FormatASCII {
		if !d.scanner.Scan() {
			if err := d.scanner.Err(); err != nil {
				return number{}, err
			}
			return number{}, io.EOF
		}
		return parseToken(t, d.scanner.Text())
	}
	return readBinaryNumber(d.br, d.order, t)
}

func parseToken(t DataType, token string) (number, error) {
	n := number{typ: t}
	if t.IsInteger() {
		if t.IsSigned() {
			v, err := strconv.ParseInt(token, 10, t.Size()*8)
			if err != nil {
				return number{}, fmt.Errorf("invalid %s integer %q", t, token)
			}
			n.i = v
			return n, nil
		}
		v, err := strconv.ParseUint(token, 10, t.Size()*8)
		if err != nil {
			return number{}, fmt.Errorf("invalid %s integer %q", t, token)
		}
		n.u = v
		return n, nil
	}
	v, err := strconv.ParseFloat(token, 64)
	if err != nil {
		return number{}, fmt.Errorf("invalid %s number %q", t, token)
	}
	n.f = v
	return n, nil
}

func readBinaryNumber(r io.Reader, order binary.ByteOrder, t DataType) (number, error) {
	var buf [8]byte
	size := t.Size()
	if size == 0 {
		return number{}, fmt.Errorf("unsupported scalar type %q", t)
	}
	if _, err := io.ReadFull(r, buf[:size]); err != nil {
		return number{}, err
	}
	n := number{typ: t}
	switch t {
	case TypeInt8:
		n.i = int64(int8(buf[0]))
	case TypeUint8:
		n.u = uint64(buf[0])
	case TypeInt16:
		n.i = int64(int16(order.Uint16(buf[:2])))
	case TypeUint16:
		n.u = uint64(order.Uint16(buf[:2]))
	case TypeInt32:
		n.i = int64(int32(order.Uint32(buf[:4])))
	case TypeUint32:
		n.u = uint64(order.Uint32(buf[:4]))
	case TypeInt64:
		n.i = int64(order.Uint64(buf[:8]))
	case TypeUint64:
		n.u = order.Uint64(buf[:8])
	case TypeFloat32:
		n.f = float64(math.Float32frombits(order.Uint32(buf[:4])))
	case TypeFloat64:
		n.f = math.Float64frombits(order.Uint64(buf[:8]))
	default:
		return number{}, fmt.Errorf("unsupported scalar type %q", t)
	}
	return n, nil
}
