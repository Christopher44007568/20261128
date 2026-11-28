package ply

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const maxHeaderBytes = 32 << 20

func readHeader(br *bufio.Reader) (Header, error) {
	var h Header
	var current *Element
	total := 0
	lineNo := 0
	sawFormat := false
	endHeader := false
	elementNames := make(map[string]bool)
	propertyNames := make(map[string]map[string]bool)

	for !endHeader {
		line, err := br.ReadString('\n')
		total += len(line)
		if total > maxHeaderBytes {
			return Header{}, errors.New("PLY header exceeds 32 MiB")
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return Header{}, fmt.Errorf("read PLY header: %w", err)
		}
		if len(line) == 0 && errors.Is(err, io.EOF) {
			return Header{}, errors.New("truncated PLY header: missing end_header")
		}
		lineNo++
		line = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
		if line == "" {
			if errors.Is(err, io.EOF) {
				return Header{}, errors.New("truncated PLY header: missing end_header")
			}
			continue
		}

		fields := strings.Fields(line)
		switch fields[0] {
		case "ply":
			if lineNo != 1 {
				return Header{}, fmt.Errorf("line %d: unexpected ply magic", lineNo)
			}
			if len(fields) != 1 {
				return Header{}, fmt.Errorf("line %d: malformed ply magic line", lineNo)
			}
		case "format":
			if lineNo != 2 {
				return Header{}, fmt.Errorf("line %d: format must immediately follow ply", lineNo)
			}
			if len(fields) != 3 {
				return Header{}, fmt.Errorf("line %d: malformed format line", lineNo)
			}
			switch fields[1] {
			case "ascii":
				h.Format = FormatASCII
			case "binary_little_endian":
				h.Format = FormatBinaryLittleEndian
			case "binary_big_endian":
				h.Format = FormatBinaryBigEndian
			default:
				return Header{}, fmt.Errorf("line %d: unsupported PLY format %q", lineNo, fields[1])
			}
			if fields[2] != "1.0" {
				return Header{}, fmt.Errorf("line %d: unsupported PLY version %q", lineNo, fields[2])
			}
			h.Version = fields[2]
			sawFormat = true
		case "comment", "obj_info":
			// Free-form metadata does not affect the data layout.
		case "element":
			if !sawFormat {
				return Header{}, fmt.Errorf("line %d: element before format", lineNo)
			}
			if len(fields) != 3 {
				return Header{}, fmt.Errorf("line %d: malformed element line", lineNo)
			}
			count, err := strconv.ParseInt(fields[2], 10, 32)
			if err != nil || count < 0 {
				return Header{}, fmt.Errorf("line %d: invalid element count %q", lineNo, fields[2])
			}
			nameKey := strings.ToLower(fields[1])
			if nameKey == "" {
				return Header{}, fmt.Errorf("line %d: empty element name", lineNo)
			}
			if elementNames[nameKey] {
				return Header{}, fmt.Errorf("line %d: duplicate element %q", lineNo, fields[1])
			}
			elementNames[nameKey] = true
			propertyNames[nameKey] = make(map[string]bool)
			h.Elements = append(h.Elements, Element{Name: fields[1], Count: int(count)})
			current = &h.Elements[len(h.Elements)-1]
		case "property":
			if current == nil {
				return Header{}, fmt.Errorf("line %d: property before element", lineNo)
			}
			prop, err := parseProperty(fields)
			if err != nil {
				return Header{}, fmt.Errorf("line %d: %w", lineNo, err)
			}
			propKey := strings.ToLower(prop.Name)
			if propertyNames[strings.ToLower(current.Name)][propKey] {
				return Header{}, fmt.Errorf("line %d: duplicate property %q in element %q", lineNo, prop.Name, current.Name)
			}
			propertyNames[strings.ToLower(current.Name)][propKey] = true
			current.Properties = append(current.Properties, prop)
		case "end_header":
			if len(fields) != 1 {
				return Header{}, fmt.Errorf("line %d: malformed end_header line", lineNo)
			}
			if !sawFormat {
				return Header{}, fmt.Errorf("line %d: end_header before format", lineNo)
			}
			endHeader = true
		default:
			return Header{}, fmt.Errorf("line %d: unsupported header directive %q", lineNo, fields[0])
		}

		if errors.Is(err, io.EOF) && !endHeader {
			return Header{}, errors.New("truncated PLY header: missing end_header")
		}
	}

	return h, nil
}

func parseProperty(fields []string) (Property, error) {
	if len(fields) < 3 {
		return Property{}, errors.New("malformed property line")
	}
	if fields[1] == "list" {
		if len(fields) != 5 {
			return Property{}, errors.New("malformed list property line")
		}
		countType, err := parseDataType(fields[2])
		if err != nil {
			return Property{}, err
		}
		if !countType.IsInteger() {
			return Property{}, fmt.Errorf("list count type %q is not an integer", fields[2])
		}
		itemType, err := parseDataType(fields[3])
		if err != nil {
			return Property{}, err
		}
		return Property{
			Name:      fields[4],
			IsList:    true,
			Type:      itemType,
			CountType: countType,
		}, nil
	}
	if len(fields) != 3 {
		return Property{}, errors.New("malformed scalar property line")
	}
	typ, err := parseDataType(fields[1])
	if err != nil {
		return Property{}, err
	}
	return Property{Name: fields[2], Type: typ}, nil
}
